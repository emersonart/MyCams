package media

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mycams/mycams/internal/crypto"
	"github.com/mycams/mycams/internal/db"
)

// CloudCredentials holds decrypted credentials for external cloud providers (Tuya, XMCloud).
type CloudCredentials struct {
	Mode         string `json:"mode,omitempty"` // "cloud" (OpenAPI) or "smart" (Tuya Smart App)
	UID          string `json:"uid,omitempty"`
	ClientID     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	Email        string `json:"email,omitempty"`
	Password     string `json:"password,omitempty"`
}

// Go2RTCClient manages stream registrations inside the internal go2rtc container.
type Go2RTCClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewGo2RTCClient constructs a go2rtc API client.
func NewGo2RTCClient(baseURL string) *Go2RTCClient {
	return &Go2RTCClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 6 * time.Second,
		},
	}
}

// BaseURL returns the configured HTTP base URL of go2rtc.
func (g *Go2RTCClient) BaseURL() string {
	return g.baseURL
}

// WSBaseURL returns the WebSocket base URL of go2rtc.
func (g *Go2RTCClient) WSBaseURL() string {
	if strings.HasPrefix(g.baseURL, "https://") {
		return "wss://" + strings.TrimPrefix(g.baseURL, "https://")
	}
	return "ws://" + strings.TrimPrefix(g.baseURL, "http://")
}

// HealthCheck verifies go2rtc HTTP API availability.
func (g *Go2RTCClient) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.baseURL+"/api", nil)
	if err != nil {
		return err
	}
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("go2rtc health status %d", resp.StatusCode)
	}
	return nil
}

var allowedStreamSchemes = map[string]bool{
	"rtsp":   true,
	"rtsps":  true,
	"dvrip":  true,
	"onvif":  true,
	"http":   true,
	"https":  true,
	"rtmp":   true,
	"rtmps":  true,
	"tuya":   true,
	"bubble": true,
	"isapi":  true,
	"tapo":   true,
}

// ValidateStreamURI rejects dangerous go2rtc schemes (such as exec: or ffmpeg:) and modifier injection (#).
func ValidateStreamURI(rawURI string) error {
	trimmed := strings.TrimSpace(rawURI)
	if trimmed == "" {
		return nil
	}
	if strings.ContainsAny(trimmed, "\r\n\t #") {
		return fmt.Errorf("URI de stream contém caracteres inválidos")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return fmt.Errorf("URI de stream inválida")
	}
	scheme := strings.ToLower(u.Scheme)
	if !allowedStreamSchemes[scheme] || u.Host == "" {
		return fmt.Errorf("esquema de URI não permitido (%q)", u.Scheme)
	}
	return nil
}

// BuildStreamSources generates the main and sub stream URLs expected by go2rtc.
func BuildStreamSources(cam db.Camera, plainPass string, cloud *db.CloudAccount, creds *CloudCredentials) (mainSrc, subSrc string) {
	mainURI := cam.MainStreamURI
	if ValidateStreamURI(mainURI) != nil {
		mainURI = ""
	}
	subURI := cam.SubStreamURI
	if ValidateStreamURI(subURI) != nil {
		subURI = ""
	}
	switch cam.StreamProtocol {
	case "dvrip":
		port := cam.Port
		if port <= 0 {
			port = 34567
		}
		auth := formatUserInfo(cam.Username, plainPass)
		hostPort := net.JoinHostPort(cam.Host, strconv.Itoa(port))
		if mainURI != "" {
			mainSrc = injectCredentials(mainURI, cam.Username, plainPass)
		} else if cam.Host != "" {
			mainSrc = fmt.Sprintf("dvrip://%s%s?channel=%d&subtype=0", auth, hostPort, cam.Channel)
		}
		if subURI != "" {
			subSrc = injectCredentials(subURI, cam.Username, plainPass)
		} else if cam.Host != "" {
			subSrc = fmt.Sprintf("dvrip://%s%s?channel=%d&subtype=1", auth, hostPort, cam.Channel)
		}

	case "onvif":
		port := cam.Port
		if port <= 0 {
			port = cam.ControlPort
		}
		if port <= 0 {
			port = 80
		}
		auth := formatUserInfo(cam.Username, plainPass)
		hostPort := net.JoinHostPort(cam.Host, strconv.Itoa(port))
		if mainURI != "" {
			mainSrc = injectCredentials(mainURI, cam.Username, plainPass)
		} else if cam.Host != "" {
			mainSrc = fmt.Sprintf("onvif://%s%s?subtype=0", auth, hostPort)
		}
		if subURI != "" {
			subSrc = injectCredentials(subURI, cam.Username, plainPass)
		} else if cam.Host != "" {
			subSrc = fmt.Sprintf("onvif://%s%s?subtype=1", auth, hostPort)
		}

	case "tuya":
		if cloud != nil && creds != nil && cam.CloudDeviceID != "" {
			mainSrc, subSrc = buildTuyaSources(cam.CloudDeviceID, cloud.Region, creds)
		}

	default: // rtsp or xmcloud custom URI
		if mainURI != "" {
			mainSrc = injectCredentials(mainURI, cam.Username, plainPass)
		} else if cam.Host != "" {
			port := cam.Port
			if port <= 0 {
				port = 554
			}
			auth := formatUserInfo(cam.Username, plainPass)
			mainSrc = fmt.Sprintf("rtsp://%s%s/", auth, net.JoinHostPort(cam.Host, strconv.Itoa(port)))
		}
		if subURI != "" {
			subSrc = injectCredentials(subURI, cam.Username, plainPass)
		}
	}

	if subSrc == "" {
		subSrc = mainSrc
	}
	if mainSrc == "" {
		mainSrc = subSrc
	}
	return mainSrc, subSrc
}

func buildTuyaSources(deviceID, region string, creds *CloudCredentials) (string, string) {
	if creds.Mode == "smart" || (creds.Email != "" && creds.ClientID == "") {
		host := tuyaSmartHost(region)
		q := url.Values{}
		q.Set("device_id", deviceID)
		q.Set("email", creds.Email)
		q.Set("password", creds.Password)
		base := fmt.Sprintf("tuya://%s?%s", host, q.Encode())
		return base, base + "&resolution=sd"
	}

	host := tuyaOpenAPIHost(region)
	q := url.Values{}
	q.Set("device_id", deviceID)
	q.Set("uid", creds.UID)
	q.Set("client_id", creds.ClientID)
	q.Set("client_secret", creds.ClientSecret)
	base := fmt.Sprintf("tuya://%s?%s", host, q.Encode())
	return base, base
}

func tuyaOpenAPIHost(region string) string {
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "eu":
		return "openapi.tuyaeu.com"
	case "cn":
		return "openapi.tuyacn.com"
	case "in":
		return "openapi.tuyain.com"
	default:
		return "openapi.tuyaus.com"
	}
}

func tuyaSmartHost(region string) string {
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "eu":
		return "protect-eu.ismartlife.me"
	case "cn":
		return "protect-cn.ismartlife.me"
	case "in":
		return "protect-in.ismartlife.me"
	default:
		return "protect-us.ismartlife.me"
	}
}

func formatUserInfo(username, password string) string {
	if username == "" && password == "" {
		return ""
	}
	if password == "" {
		return url.PathEscape(username) + "@"
	}
	return url.QueryEscape(username) + ":" + url.QueryEscape(password) + "@"
}

func injectCredentials(rawURI, username, password string) string {
	if username == "" && password == "" {
		return rawURI
	}
	u, err := url.Parse(rawURI)
	if err != nil {
		return rawURI
	}
	if u.User != nil {
		return rawURI
	}
	u.User = url.UserPassword(username, password)
	return u.String()
}

// BuildXiongmaiRTSPFallbacks returns standard Xiongmai H264DVR RTSP main/sub URLs for DVRIP devices.
func BuildXiongmaiRTSPFallbacks(cam db.Camera, plainPass string) (rtspMain, rtspSub string) {
	if cam.StreamProtocol != "dvrip" || cam.Host == "" {
		return "", ""
	}
	chOne := cam.Channel + 1
	if chOne < 1 {
		chOne = 1
	}
	u := url.QueryEscape(cam.Username)
	p := url.QueryEscape(plainPass)
	if cam.MainStreamURI == "" {
		rtspMain = fmt.Sprintf("rtsp://%s:554/user=%s&password=%s&channel=%d&stream=0.sdp?real_stream", cam.Host, u, p, chOne)
	}
	if cam.SubStreamURI == "" {
		rtspSub = fmt.Sprintf("rtsp://%s:554/user=%s&password=%s&channel=%d&stream=1.sdp?real_stream", cam.Host, u, p, chOne)
	}
	return rtspMain, rtspSub
}

// SyncCamera registers or updates main and sub streams for a camera in go2rtc.
func (g *Go2RTCClient) SyncCamera(ctx context.Context, cam db.Camera, plainPass string, cloud *db.CloudAccount, creds *CloudCredentials) error {
	if !cam.Enabled {
		return g.RemoveCamera(ctx, cam.Slug)
	}
	mainSrc, subSrc := BuildStreamSources(cam, plainPass, cloud, creds)
	if mainSrc == "" {
		return nil
	}
	rtspMain, rtspSub := BuildXiongmaiRTSPFallbacks(cam, plainPass)
	if err := g.putStream(ctx, cam.Slug+"_main", mainSrc, rtspMain); err != nil {
		return err
	}
	if subSrc != "" {
		if err := g.putStream(ctx, cam.Slug+"_sub", subSrc, rtspSub); err != nil {
			return err
		}
	}
	return nil
}

// RemoveCamera removes both main and sub stream entries from go2rtc.
func (g *Go2RTCClient) RemoveCamera(ctx context.Context, slug string) error {
	_ = g.deleteStream(ctx, slug+"_main")
	_ = g.deleteStream(ctx, slug+"_sub")
	return nil
}

func (g *Go2RTCClient) putStream(ctx context.Context, name string, sources ...string) error {
	q := url.Values{}
	q.Set("name", name)
	hasFFmpeg := false
	added := 0
	for _, src := range sources {
		if src == "" {
			continue
		}
		if strings.HasPrefix(src, "ffmpeg:") {
			hasFFmpeg = true
		}
		q.Add("src", src)
		added++
	}
	if added == 0 {
		return nil
	}
	if !hasFFmpeg {
		// On-demand H.264 fallback for browsers without HEVC/H.265 MSE support (0% CPU when native H.264 or HEVC is used).
		q.Add("src", "ffmpeg:"+name+"#video=h264")
	}
	endpoint := g.baseURL + "/api/streams?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("go2rtc PUT stream %s failed (%d): %s", name, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func (g *Go2RTCClient) deleteStream(ctx context.Context, name string) error {
	endpoint := fmt.Sprintf("%s/api/streams?src=%s", g.baseURL, url.QueryEscape(name))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// SyncAllCameras loads all enabled cameras from PostgreSQL and pushes them into go2rtc.
func (g *Go2RTCClient) SyncAllCameras(ctx context.Context, store *db.Store, ciph *crypto.Cipher) {
	for attempt := 1; attempt <= 10; attempt++ {
		if err := g.HealthCheck(ctx); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(1 * time.Second):
		}
	}

	cams, err := store.ListEnabledCameras(ctx)
	if err != nil {
		log.Printf("go2rtc sync: failed to list cameras: %v", err)
		return
	}
	for _, cam := range cams {
		plainPass, err := ciph.Decrypt(cam.PasswordEnc)
		if err != nil {
			log.Printf("go2rtc sync: failed to decrypt password for %s: %v", cam.Slug, err)
			continue
		}
		var cloud *db.CloudAccount
		var creds *CloudCredentials
		if cam.CloudAccountID != nil {
			acc, err := store.GetCloudAccountByID(ctx, *cam.CloudAccountID)
			if err == nil {
				cloud = acc
				if decCreds, derr := ciph.Decrypt(acc.CredentialsEnc); derr == nil && decCreds != "" {
					var parsed CloudCredentials
					if jerr := json.Unmarshal([]byte(decCreds), &parsed); jerr == nil {
						creds = &parsed
					}
				}
			}
		}
		if err := g.SyncCamera(ctx, cam, plainPass, cloud, creds); err != nil {
			log.Printf("go2rtc sync: failed to sync camera %s: %v", cam.Slug, err)
		}
	}
	log.Printf("go2rtc sync: synchronized %d enabled camera(s)", len(cams))
}
