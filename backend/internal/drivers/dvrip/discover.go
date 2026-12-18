package dvrip

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

const (
	DiscoveryPort  = 34569
	MsgIPSearchReq = 1530 // 0x05FA
)

// DiscoveredDVRIP represents an iCSee / XMEye / Xiongmai camera found via UDP broadcast.
type DiscoveredDVRIP struct {
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	HTTPPort int    `json:"httpPort"`
	HostName string `json:"hostName"`
	MAC      string `json:"mac"`
}

// BuildDiscoveryPacket returns the exact 20-byte Xiongmai UDP search header (MsgID 1530 / 0x05FA).
func BuildDiscoveryPacket() []byte {
	pkt := make([]byte, HeaderSize)
	pkt[0] = HeadMagic
	binary.LittleEndian.PutUint16(pkt[14:16], MsgIPSearchReq)
	return pkt
}

// ParseHexIP converts Xiongmai's little-endian hex IP string (e.g. "0x7801A8C0") into dotted IPv4 ("192.168.1.120").
func ParseHexIP(hexIP string) string {
	cleaned := strings.TrimSpace(hexIP)
	cleaned = strings.TrimPrefix(strings.ToLower(cleaned), "0x")
	if cleaned == "" {
		return ""
	}
	v, err := strconv.ParseUint(cleaned, 16, 32)
	if err != nil {
		return ""
	}
	ip := net.IPv4(
		byte(v&0xFF),
		byte((v>>8)&0xFF),
		byte((v>>16)&0xFF),
		byte((v>>24)&0xFF),
	)
	return ip.String()
}

// ParseDiscoveryResponse parses a UDP broadcast response packet from a Xiongmai device.
func ParseDiscoveryResponse(raw []byte, fallbackIP string) (*DiscoveredDVRIP, error) {
	if len(raw) < HeaderSize {
		return nil, fmt.Errorf("short dvrip discovery packet: %d", len(raw))
	}
	_, _, _, dataLen, err := DecodeHeader(raw[:HeaderSize])
	if err != nil {
		return nil, err
	}
	payloadBytes := raw[HeaderSize:]
	if int(dataLen) > 0 && int(dataLen) <= len(payloadBytes) {
		payloadBytes = payloadBytes[:dataLen]
	}

	var msg struct {
		NetCommon struct {
			HostIP   string `json:"HostIP"`
			HostName string `json:"HostName"`
			MAC      string `json:"MAC"`
			TCPPort  int    `json:"TCPPort"`
			HttpPort int    `json:"HttpPort"`
		} `json:"NetWork.NetCommon"`
	}
	if err := json.Unmarshal(bytesTrimPayload(payloadBytes), &msg); err != nil {
		return nil, fmt.Errorf("unmarshal dvrip discovery json: %w", err)
	}

	ip := ParseHexIP(msg.NetCommon.HostIP)
	if ip == "" || ip == "0.0.0.0" {
		ip = fallbackIP
	}
	if ip == "" {
		return nil, fmt.Errorf("missing device IP in discovery response")
	}

	port := msg.NetCommon.TCPPort
	if port <= 0 {
		port = 34567
	}
	return &DiscoveredDVRIP{
		IP:       ip,
		Port:     port,
		HTTPPort: msg.NetCommon.HttpPort,
		HostName: strings.TrimSpace(msg.NetCommon.HostName),
		MAC:      strings.TrimSpace(msg.NetCommon.MAC),
	}, nil
}

// DiscoverBroadcast sends a UDP broadcast probe on port 34569 and collects Xiongmai/iCSee replies.
func DiscoverBroadcast(ctx context.Context, timeout time.Duration) ([]DiscoveredDVRIP, error) {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	probe := BuildDiscoveryPacket()
	targets := broadcastTargets()
	for _, bcastIP := range targets {
		_, _ = conn.WriteToUDP(probe, &net.UDPAddr{IP: bcastIP, Port: DiscoveryPort})
	}

	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	seen := make(map[string]DiscoveredDVRIP)
	buf := make([]byte, 8192)

	for {
		select {
		case <-ctx.Done():
			return sliceFromMap(seen), nil
		default:
		}
		n, remoteAddr, rerr := conn.ReadFromUDP(buf)
		if rerr != nil {
			break
		}
		fallbackIP := ""
		if remoteAddr != nil {
			fallbackIP = remoteAddr.IP.String()
		}
		dev, perr := ParseDiscoveryResponse(buf[:n], fallbackIP)
		if perr != nil {
			if fallbackIP != "" && n >= HeaderSize && buf[0] == HeadMagic {
				dev = &DiscoveredDVRIP{IP: fallbackIP, Port: 34567}
			} else {
				continue
			}
		}
		if _, ok := seen[dev.IP]; !ok {
			seen[dev.IP] = *dev
		}
	}
	return sliceFromMap(seen), nil
}

func broadcastTargets() []net.IP {
	targets := []net.IP{net.IPv4bcast}
	seen := map[string]struct{}{net.IPv4bcast.String(): {}}

	ifaces, err := net.Interfaces()
	if err != nil {
		return targets
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || len(ipNet.Mask) != 4 {
				continue
			}
			bcast := net.IPv4(
				ip4[0]|^ipNet.Mask[0],
				ip4[1]|^ipNet.Mask[1],
				ip4[2]|^ipNet.Mask[2],
				ip4[3]|^ipNet.Mask[3],
			)
			if _, exists := seen[bcast.String()]; !exists {
				seen[bcast.String()] = struct{}{}
				targets = append(targets, bcast)
			}
		}
	}
	return targets
}

func sliceFromMap(m map[string]DiscoveredDVRIP) []DiscoveredDVRIP {
	out := make([]DiscoveredDVRIP, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}
