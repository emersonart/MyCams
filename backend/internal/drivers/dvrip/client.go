package dvrip

import (
	"context"
	"crypto/md5"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	HeaderSize           = 20
	HeadMagic            = 0xFF
	MsgLoginReq          = 1000
	MsgLoginResp         = 1001
	MsgSysInfoReq        = 1020
	MsgConfigGetReq      = 1042
	MsgChannelTitleGetReq = 1048
	MsgPTZReq            = 1400
)

const sofiaAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// SofiaHash computes Xiongmai's 8-character MD5-folded password digest.
func SofiaHash(password string) string {
	sum := md5.Sum([]byte(password))
	out := make([]byte, 8)
	for i := 0; i < 8; i++ {
		val := int(sum[2*i]) + int(sum[2*i+1])
		out[i] = sofiaAlphabet[val%len(sofiaAlphabet)]
	}
	return string(out)
}

// Packet represents a framed DVRIP / NetIP message.
type Packet struct {
	SessionID uint32
	Seq       uint32
	MsgID     uint16
	Payload   []byte
}

// EncodePacket serializes a DVRIP packet with its 20-byte little-endian header.
// Payloads are terminated with "\n\x00" per Xiongmai wire format.
func EncodePacket(sessionID, seq uint32, msgID uint16, payload []byte) []byte {
	body := make([]byte, len(payload)+2)
	copy(body, payload)
	body[len(payload)] = '\n'
	body[len(payload)+1] = 0x00

	buf := make([]byte, HeaderSize+len(body))
	buf[0] = HeadMagic
	binary.LittleEndian.PutUint32(buf[4:8], sessionID)
	binary.LittleEndian.PutUint32(buf[8:12], seq)
	binary.LittleEndian.PutUint16(buf[14:16], msgID)
	binary.LittleEndian.PutUint32(buf[16:20], uint32(len(body)))
	copy(buf[HeaderSize:], body)
	return buf
}

// DecodeHeader parses a 20-byte DVRIP header and returns sessionID, seq, msgID, and dataLen.
func DecodeHeader(hdr []byte) (sessionID, seq uint32, msgID uint16, dataLen uint32, err error) {
	if len(hdr) < HeaderSize {
		return 0, 0, 0, 0, fmt.Errorf("short dvrip header: %d", len(hdr))
	}
	if hdr[0] != HeadMagic {
		return 0, 0, 0, 0, fmt.Errorf("invalid dvrip magic: 0x%02x", hdr[0])
	}
	sessionID = binary.LittleEndian.Uint32(hdr[4:8])
	seq = binary.LittleEndian.Uint32(hdr[8:12])
	msgID = binary.LittleEndian.Uint16(hdr[14:16])
	dataLen = binary.LittleEndian.Uint32(hdr[16:20])
	if dataLen > 4*1024*1024 {
		return 0, 0, 0, 0, fmt.Errorf("dvrip payload too large: %d", dataLen)
	}
	return sessionID, seq, msgID, dataLen, nil
}

// Client manages a DVRIP TCP session on port 34567.
type Client struct {
	conn       net.Conn
	sessionID  uint32
	sessionHex string
	channelNum int
	deviceType string
	seq        atomic.Uint32
}

// Connect opens a TCP connection to a DVRIP camera and performs Sofia authentication.
func Connect(ctx context.Context, host string, port int, username, password string) (*Client, error) {
	if port <= 0 {
		port = 34567
	}
	if username == "" {
		username = "admin"
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	dialer := net.Dialer{Timeout: 4 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("dial dvrip %s: %w", addr, err)
	}

	c := &Client{conn: conn}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	}

	loginBody := map[string]string{
		"EncryptType": "MD5",
		"LoginType":   "DVRIP-Web",
		"PassWord":    SofiaHash(password),
		"UserName":    username,
	}
	resp, err := c.exchange(MsgLoginReq, loginBody)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("dvrip login exchange: %w", err)
	}

	var parsed struct {
		Ret        int    `json:"Ret"`
		SessionID  string `json:"SessionID"`
		ChannelNum int    `json:"ChannelNum"`
		DeviceType string `json:"DeviceType"`
	}
	if err := json.Unmarshal(bytesTrimPayload(resp.Payload), &parsed); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("parse dvrip login response: %w", err)
	}
	if parsed.Ret != 100 && parsed.Ret != 0 {
		_ = conn.Close()
		return nil, fmt.Errorf("dvrip login rejected (Ret=%d)", parsed.Ret)
	}

	c.sessionID = resp.SessionID
	c.channelNum = parsed.ChannelNum
	c.deviceType = strings.TrimSpace(parsed.DeviceType)
	if parsed.SessionID != "" {
		c.sessionHex = parsed.SessionID
	} else {
		c.sessionHex = fmt.Sprintf("0x%08X", resp.SessionID)
	}
	return c, nil
}

// ChannelNum returns the number of channels reported during login.
func (c *Client) ChannelNum() int {
	return c.channelNum
}

// DeviceType returns the device type string reported during login.
func (c *Client) DeviceType() string {
	return c.deviceType
}

// Close closes the underlying TCP connection.
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// GetSystemInfo queries basic device info via MsgSysInfoReq.
func (c *Client) GetSystemInfo(ctx context.Context) (map[string]any, error) {
	if deadline, ok := ctx.Deadline(); ok {
		_ = c.conn.SetDeadline(deadline)
	} else {
		_ = c.conn.SetDeadline(time.Now().Add(4 * time.Second))
	}

	resp, err := c.exchange(MsgSysInfoReq, map[string]any{
		"Name":      "SystemInfo",
		"SessionID": c.sessionHex,
	})
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(bytesTrimPayload(resp.Payload), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetConfig fetches a named configuration object via MsgConfigGetReq (1042).
func (c *Client) GetConfig(ctx context.Context, name string) (map[string]any, error) {
	if deadline, ok := ctx.Deadline(); ok {
		_ = c.conn.SetDeadline(deadline)
	} else {
		_ = c.conn.SetDeadline(time.Now().Add(4 * time.Second))
	}

	resp, err := c.exchange(MsgConfigGetReq, map[string]any{
		"Name":      name,
		"SessionID": c.sessionHex,
	})
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(bytesTrimPayload(resp.Payload), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetChannelTitles queries configured channel titles via MsgChannelTitleGetReq (1048).
func (c *Client) GetChannelTitles(ctx context.Context) ([]string, error) {
	if deadline, ok := ctx.Deadline(); ok {
		_ = c.conn.SetDeadline(deadline)
	} else {
		_ = c.conn.SetDeadline(time.Now().Add(4 * time.Second))
	}

	resp, err := c.exchange(MsgChannelTitleGetReq, map[string]any{
		"Name":      "ChannelTitle",
		"SessionID": c.sessionHex,
	})
	if err != nil {
		return nil, err
	}
	return ParseChannelTitles(resp.Payload), nil
}

// BuildPTZPayload constructs the Xiongmai OPPTZControl JSON payload.
// Continuous moves use Preset=65535; stopping continuous motion requires Preset=-1.
func BuildPTZPayload(sessionHex string, channel int, action string, speed int, preset int, stop bool) (map[string]any, error) {
	if speed <= 0 {
		speed = 5
	}
	if speed > 8 {
		speed = 8
	}

	cmdName, err := mapPTZCommand(action)
	if err != nil {
		return nil, err
	}

	auxStatus := "On"
	step := speed
	presetVal := 65535
	if stop {
		auxStatus = "Off"
		presetVal = -1
	} else if action == "goto_preset" || action == "set_preset" {
		if preset < 0 {
			preset = 1
		}
		presetVal = preset
		auxStatus = "On"
	}

	return map[string]any{
		"Name":      "OPPTZControl",
		"SessionID": sessionHex,
		"OPPTZControl": map[string]any{
			"Command": cmdName,
			"Parameter": map[string]any{
				"AUX": map[string]any{
					"Number": 0,
					"Status": auxStatus,
				},
				"Channel":  channel,
				"MenuOpts": "Enter",
				"POINT": map[string]int{
					"bottom": 0,
					"left":   0,
					"right":  0,
					"top":    0,
				},
				"Pattern": "SetBegin",
				"Preset":  presetVal,
				"Step":    step,
				"Tour":    0,
			},
		},
	}, nil
}

// PTZMove sends an OPPTZControl command (movement, zoom, stop, or preset).
func (c *Client) PTZMove(ctx context.Context, channel int, action string, speed int, preset int, stop bool) error {
	if deadline, ok := ctx.Deadline(); ok {
		_ = c.conn.SetDeadline(deadline)
	} else {
		_ = c.conn.SetDeadline(time.Now().Add(4 * time.Second))
	}

	body, err := BuildPTZPayload(c.sessionHex, channel, action, speed, preset, stop)
	if err != nil {
		return err
	}

	_, err = c.exchange(MsgPTZReq, body)
	return err
}

func mapPTZCommand(action string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "up":
		return "DirectionUp", nil
	case "down":
		return "DirectionDown", nil
	case "left":
		return "DirectionLeft", nil
	case "right":
		return "DirectionRight", nil
	case "zoom_in":
		return "ZoomTile", nil
	case "zoom_out":
		return "ZoomWide", nil
	case "goto_preset":
		return "GotoPreset", nil
	case "set_preset":
		return "SetPreset", nil
	case "stop":
		return "DirectionLeft", nil
	default:
		return "", fmt.Errorf("unsupported dvrip ptz action: %s", action)
	}
}

func (c *Client) exchange(msgID uint16, payloadObj any) (*Packet, error) {
	rawJSON, err := json.Marshal(payloadObj)
	if err != nil {
		return nil, err
	}
	seq := c.seq.Add(1) - 1
	frame := EncodePacket(c.sessionID, seq, msgID, rawJSON)
	if _, err := c.conn.Write(frame); err != nil {
		return nil, err
	}

	hdr := make([]byte, HeaderSize)
	if _, err := io.ReadFull(c.conn, hdr); err != nil {
		return nil, err
	}
	sessID, respSeq, respMsgID, dataLen, err := DecodeHeader(hdr)
	if err != nil {
		return nil, err
	}
	data := make([]byte, dataLen)
	if dataLen > 0 {
		if _, err := io.ReadFull(c.conn, data); err != nil {
			return nil, err
		}
	}
	return &Packet{
		SessionID: sessID,
		Seq:       respSeq,
		MsgID:     respMsgID,
		Payload:   data,
	}, nil
}

func bytesTrimPayload(b []byte) []byte {
	s := strings.TrimRight(string(b), "\x00\r\n ")
	return []byte(s)
}

// Probe performs a fast TCP reachability check on a DVRIP port.
func Probe(ctx context.Context, host string, port int) error {
	if port <= 0 {
		port = 34567
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	dialer := net.Dialer{Timeout: 1500 * time.Millisecond}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}
