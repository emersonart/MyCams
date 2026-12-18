package onvif

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Client is a lightweight SOAP/WS-Security ONVIF client resilient to Chinese camera firmwares.
type Client struct {
	host       string
	baseURL    string
	mediaURL   string
	ptzURL     string
	username   string
	password   string
	httpClient *http.Client
}

// DeviceInfo holds basic ONVIF device metadata.
type DeviceInfo struct {
	Manufacturer    string `json:"manufacturer"`
	Model           string `json:"model"`
	FirmwareVersion string `json:"firmwareVersion"`
	SerialNumber    string `json:"serialNumber"`
}

// Profile represents a media profile token returned by GetProfiles.
type Profile struct {
	Token string
	Name  string
}

// DiscoveredDevice represents an ONVIF device found via WS-Discovery.
type DiscoveredDevice struct {
	IP     string `json:"ip"`
	Port   int    `json:"port"`
	XAddr  string `json:"xaddr"`
	Scopes string `json:"scopes"`
	Brand  string `json:"brand"`
}

// NewClient creates a new ONVIF client pointing to host:port.
func NewClient(host string, port int, username, password string) *Client {
	if port <= 0 {
		port = 80
	}
	base := fmt.Sprintf("http://%s", net.JoinHostPort(host, strconv.Itoa(port)))
	return &Client{
		host:     host,
		baseURL:  base,
		mediaURL: base + "/onvif/media_service",
		ptzURL:   base + "/onvif/ptz_service",
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// ComputePasswordDigest computes the ONVIF WS-Security PasswordDigest:
// base64(sha1(rawNonce + created + password)).
func ComputePasswordDigest(nonce []byte, created, password string) string {
	h := sha1.New()
	h.Write(nonce)
	h.Write([]byte(created))
	h.Write([]byte(password))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// BuildSecurityHeader builds a WS-Security UsernameToken SOAP header.
func BuildSecurityHeader(username, password string) string {
	if username == "" {
		return ""
	}
	nonce := make([]byte, 16)
	_, _ = rand.Read(nonce)
	created := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	digest := ComputePasswordDigest(nonce, created, password)
	nonceB64 := base64.StdEncoding.EncodeToString(nonce)

	return fmt.Sprintf(`<s:Header>
  <Security s:mustUnderstand="1" xmlns="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd">
    <UsernameToken>
      <Username>%s</Username>
      <Password Type="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-username-token-profile-1.0#PasswordDigest">%s</Password>
      <Nonce EncodingType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-soap-message-security-1.0#Base64Binary">%s</Nonce>
      <Created xmlns="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">%s</Created>
    </UsernameToken>
  </Security>
</s:Header>`, xmlEscape(username), digest, nonceB64, created)
}

func (c *Client) wrapEnvelope(bodyXML string) string {
	hdr := BuildSecurityHeader(c.username, c.password)
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope"
  xmlns:tds="http://www.onvif.org/ver10/device/wsdl"
  xmlns:trt="http://www.onvif.org/ver10/media/wsdl"
  xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl"
  xmlns:tt="http://www.onvif.org/ver10/schema">
  %s
  <s:Body>%s</s:Body>
</s:Envelope>`, hdr, bodyXML)
}

func (c *Client) postSOAP(ctx context.Context, endpoint, bodyXML string) ([]byte, error) {
	reqBody := c.wrapEnvelope(bodyXML)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return data, fmt.Errorf("onvif http %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return data, nil
}

// isSameHostHTTPURL restricts ONVIF-returned XAddrs to http/https URLs pointing to the camera's own host.
func isSameHostHTTPURL(rawURL, expectedHost string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	return strings.EqualFold(u.Hostname(), strings.TrimSpace(expectedHost))
}

// ResolveServices discovers media and PTZ service endpoints via GetCapabilities.
func (c *Client) ResolveServices(ctx context.Context) {
	data, err := c.postSOAP(ctx, c.baseURL+"/onvif/device_service", `<tds:GetCapabilities><tds:Category>All</tds:Category></tds:GetCapabilities>`)
	if err != nil {
		return
	}
	if m := extractTagValue(data, "Media", "XAddr"); m != "" && isSameHostHTTPURL(m, c.host) {
		c.mediaURL = m
	}
	if p := extractTagValue(data, "PTZ", "XAddr"); p != "" && isSameHostHTTPURL(p, c.host) {
		c.ptzURL = p
	}
}

// GetDeviceInformation fetches manufacturer, model, firmware, and serial.
func (c *Client) GetDeviceInformation(ctx context.Context) (*DeviceInfo, error) {
	data, err := c.postSOAP(ctx, c.baseURL+"/onvif/device_service", `<tds:GetDeviceInformation/>`)
	if err != nil {
		return nil, err
	}
	return &DeviceInfo{
		Manufacturer:    extractFirstTag(data, "Manufacturer"),
		Model:           extractFirstTag(data, "Model"),
		FirmwareVersion: extractFirstTag(data, "FirmwareVersion"),
		SerialNumber:    extractFirstTag(data, "SerialNumber"),
	}, nil
}

// GetProfiles retrieves available media profiles.
func (c *Client) GetProfiles(ctx context.Context) ([]Profile, error) {
	c.ResolveServices(ctx)
	data, err := c.postSOAP(ctx, c.mediaURL, `<trt:GetProfiles/>`)
	if err != nil {
		return nil, err
	}
	return ParseProfilesXML(data), nil
}

// GetStreamUri retrieves the RTSP stream URI for a profile token.
func (c *Client) GetStreamUri(ctx context.Context, profileToken string) (string, error) {
	body := fmt.Sprintf(`<trt:GetStreamUri>
  <trt:StreamSetup>
    <tt:Stream>RTP-Unicast</tt:Stream>
    <tt:Transport><tt:Protocol>RTSP</tt:Protocol></tt:Transport>
  </trt:StreamSetup>
  <trt:ProfileToken>%s</trt:ProfileToken>
</trt:GetStreamUri>`, xmlEscape(profileToken))

	data, err := c.postSOAP(ctx, c.mediaURL, body)
	if err != nil {
		return "", err
	}
	uri := extractFirstTag(data, "Uri")
	if uri == "" {
		return "", fmt.Errorf("empty StreamUri in ONVIF response")
	}
	return uri, nil
}

// ContinuousMove moves PTZ along pan/tilt/zoom velocities in [-1.0, 1.0].
func (c *Client) ContinuousMove(ctx context.Context, profileToken string, pan, tilt, zoom float64) error {
	c.ResolveServices(ctx)
	body := fmt.Sprintf(`<tptz:ContinuousMove>
  <tptz:ProfileToken>%s</tptz:ProfileToken>
  <tptz:Velocity>
    <tt:PanTilt x="%.2f" y="%.2f"/>
    <tt:Zoom x="%.2f"/>
  </tptz:Velocity>
</tptz:ContinuousMove>`, xmlEscape(profileToken), pan, tilt, zoom)
	_, err := c.postSOAP(ctx, c.ptzURL, body)
	return err
}

// Stop halts ongoing PTZ movement.
func (c *Client) Stop(ctx context.Context, profileToken string) error {
	c.ResolveServices(ctx)
	body := fmt.Sprintf(`<tptz:Stop>
  <tptz:ProfileToken>%s</tptz:ProfileToken>
  <tptz:PanTilt>true</tptz:PanTilt>
  <tptz:Zoom>true</tptz:Zoom>
</tptz:Stop>`, xmlEscape(profileToken))
	_, err := c.postSOAP(ctx, c.ptzURL, body)
	return err
}

// GotoPreset moves PTZ to a saved preset token.
func (c *Client) GotoPreset(ctx context.Context, profileToken, presetToken string) error {
	c.ResolveServices(ctx)
	body := fmt.Sprintf(`<tptz:GotoPreset>
  <tptz:ProfileToken>%s</tptz:ProfileToken>
  <tptz:PresetToken>%s</tptz:PresetToken>
</tptz:GotoPreset>`, xmlEscape(profileToken), xmlEscape(presetToken))
	_, err := c.postSOAP(ctx, c.ptzURL, body)
	return err
}

// SetPreset saves the current PTZ position as a preset and returns its token.
func (c *Client) SetPreset(ctx context.Context, profileToken, presetName string) (string, error) {
	c.ResolveServices(ctx)
	body := fmt.Sprintf(`<tptz:SetPreset>
  <tptz:ProfileToken>%s</tptz:ProfileToken>
  <tptz:PresetName>%s</tptz:PresetName>
</tptz:SetPreset>`, xmlEscape(profileToken), xmlEscape(presetName))
	data, err := c.postSOAP(ctx, c.ptzURL, body)
	if err != nil {
		return "", err
	}
	return extractFirstTag(data, "PresetToken"), nil
}

// DiscoverWSDiscovery sends a WS-Discovery UDP multicast probe to 239.255.255.250:3702.
func DiscoverWSDiscovery(ctx context.Context, timeout time.Duration) ([]DiscoveredDevice, error) {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	addr, err := net.ResolveUDPAddr("udp4", "239.255.255.250:3702")
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	msgID := randomUUID()
	probe := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<e:Envelope xmlns:e="http://www.w3.org/2003/05/soap-envelope"
  xmlns:w="http://schemas.xmlsoap.org/ws/2004/08/addressing"
  xmlns:d="http://schemas.xmlsoap.org/ws/2005/04/discovery"
  xmlns:dn="http://www.onvif.org/ver10/network/wsdl">
  <e:Header>
    <w:MessageID>uuid:%s</w:MessageID>
    <w:To e:mustUnderstand="true">urn:schemas-xmlsoap-org:ws:2005:04:discovery</w:To>
    <w:Action e:mustUnderstand="true">http://schemas.xmlsoap.org/ws/2005/04/discovery/Probe</w:Action>
  </e:Header>
  <e:Body>
    <d:Probe><d:Types>dn:NetworkVideoTransmitter</d:Types></d:Probe>
  </e:Body>
</e:Envelope>`, msgID)

	if _, err := conn.WriteToUDP([]byte(probe), addr); err != nil {
		return nil, err
	}

	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	seen := make(map[string]DiscoveredDevice)
	buf := make([]byte, 16384)

	for {
		select {
		case <-ctx.Done():
			return mapToSlice(seen), nil
		default:
		}
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			break
		}
		raw := buf[:n]
		xaddr := extractFirstTag(raw, "XAddrs")
		scopes := extractFirstTag(raw, "Scopes")
		ip := ""
		if remoteAddr != nil {
			ip = remoteAddr.IP.String()
		}
		port := 80
		if xaddr != "" {
			firstAddr := strings.Fields(xaddr)[0]
			if u, perr := url.Parse(firstAddr); perr == nil {
				if u.Hostname() != "" {
					ip = u.Hostname()
				}
				if p, serr := strconv.Atoi(u.Port()); serr == nil && p > 0 {
					port = p
				}
			}
			xaddr = firstAddr
		}
		if ip == "" {
			continue
		}
		if _, exists := seen[ip]; !exists {
			seen[ip] = DiscoveredDevice{
				IP:     ip,
				Port:   port,
				XAddr:  xaddr,
				Scopes: scopes,
				Brand:  inferBrandFromScopes(scopes),
			}
		}
	}

	return mapToSlice(seen), nil
}

func mapToSlice(m map[string]DiscoveredDevice) []DiscoveredDevice {
	out := make([]DiscoveredDevice, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func inferBrandFromScopes(scopes string) string {
	low := strings.ToLower(scopes)
	switch {
	case strings.Contains(low, "intelbras"):
		return "intelbras"
	case strings.Contains(low, "yoosee"), strings.Contains(low, "gwell"):
		return "yoosee"
	case strings.Contains(low, "xm"), strings.Contains(low, "icsee"), strings.Contains(low, "xiongmai"):
		return "icsee"
	default:
		return "generic"
	}
}

// ParseProfilesXML extracts ONVIF Profile tokens and names from GetProfiles XML.
func ParseProfilesXML(data []byte) []Profile {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var profiles []Profile
	var current *Profile
	var inName bool

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "Profiles" {
				p := Profile{}
				for _, attr := range t.Attr {
					if attr.Name.Local == "token" {
						p.Token = attr.Value
					}
				}
				current = &p
			} else if current != nil && t.Name.Local == "Name" {
				inName = true
			}
		case xml.CharData:
			if current != nil && inName {
				current.Name = strings.TrimSpace(string(t))
			}
		case xml.EndElement:
			if t.Name.Local == "Name" {
				inName = false
			} else if t.Name.Local == "Profiles" && current != nil {
				if current.Token != "" {
					profiles = append(profiles, *current)
				}
				current = nil
			}
		}
	}
	return profiles
}

func extractFirstTag(data []byte, localName string) string {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var capture bool
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == localName {
				capture = true
			}
		case xml.CharData:
			if capture {
				return strings.TrimSpace(string(t))
			}
		case xml.EndElement:
			if t.Name.Local == localName {
				capture = false
			}
		}
	}
	return ""
}

func extractTagValue(data []byte, parentLocal, childLocal string) string {
	re := regexp.MustCompile(fmt.Sprintf(`(?s)<(?:[a-zA-Z0-9_-]+:)?%s[^>]*>.*?<(?:[a-zA-Z0-9_-]+:)?%s[^>]*>([^<]+)</`,
		regexp.QuoteMeta(parentLocal), regexp.QuoteMeta(childLocal)))
	matches := re.FindSubmatch(data)
	if len(matches) >= 2 {
		return strings.TrimSpace(string(matches[1]))
	}
	return ""
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func randomUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
