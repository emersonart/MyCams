package dvrip

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// NVRChannelInfo describes a single video channel exposed by an NVR/DVR.
type NVRChannelInfo struct {
	Index     int    `json:"index"`
	Number    int    `json:"number"`
	Name      string `json:"name"`
	Connected *bool  `json:"connected,omitempty"`
}

// NVRProbeInfo holds hardware metadata and detected channels for a DVRIP NVR.
type NVRProbeInfo struct {
	ChannelCount int              `json:"channelCount"`
	DeviceType   string           `json:"deviceType"`
	Hardware     string           `json:"hardware"`
	Firmware     string           `json:"firmware"`
	SerialNo     string           `json:"serialNo"`
	Channels     []NVRChannelInfo `json:"channels"`
}

// ParseChannelTitles extracts clean UTF-8 channel titles from a DVRIP ChannelTitle JSON payload.
func ParseChannelTitles(payload []byte) []string {
	var parsed struct {
		ChannelTitle []string `json:"ChannelTitle"`
	}
	if err := json.Unmarshal(bytesTrimPayload(payload), &parsed); err != nil {
		return nil
	}
	out := make([]string, len(parsed.ChannelTitle))
	for i, raw := range parsed.ChannelTitle {
		cleaned := strings.TrimSpace(strings.ReplaceAll(raw, "\x00", ""))
		if !utf8.ValidString(cleaned) {
			cleaned = ""
		}
		out[i] = cleaned
	}
	return out
}

// ParseDigitChannelStatus inspects NetWork.NetDigitChnStatus to detect which NVR IP channels are connected.
func ParseDigitChannelStatus(cfg map[string]any) map[int]bool {
	out := make(map[int]bool)
	if cfg == nil {
		return out
	}
	rawList, ok := cfg["NetWork.NetDigitChnStatus"]
	if !ok {
		return out
	}
	items, ok := rawList.([]any)
	if !ok {
		return out
	}
	for i, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		statusStr, _ := m["Status"].(string)
		low := strings.ToLower(strings.TrimSpace(statusStr))
		if low != "" {
			out[i] = low == "connected" || low == "online"
		}
	}
	return out
}

// BuildNVRChannels normalizes channel count (clamped to [1, 64]) and pairs titles with connection status.
func BuildNVRChannels(count int, titles []string, connected map[int]bool) []NVRChannelInfo {
	if count < 1 {
		count = 1
	}
	if count > 64 {
		count = 64
	}
	channels := make([]NVRChannelInfo, 0, count)
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("Canal %d", i+1)
		if i < len(titles) && titles[i] != "" {
			name = titles[i]
		}
		var connPtr *bool
		if connected != nil {
			if c, ok := connected[i]; ok {
				val := c
				connPtr = &val
			}
		}
		channels = append(channels, NVRChannelInfo{
			Index:     i,
			Number:    i + 1,
			Name:      name,
			Connected: connPtr,
		})
	}
	return channels
}

// ProbeNVR connects to a DVRIP NVR/DVR and inspects system info, channel count, titles, and channel status.
func ProbeNVR(ctx context.Context, host string, port int, username, password string) (*NVRProbeInfo, error) {
	client, err := Connect(ctx, host, port, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	info := &NVRProbeInfo{
		ChannelCount: client.ChannelNum(),
		DeviceType:   client.DeviceType(),
	}

	if sysResp, serr := client.GetSystemInfo(ctx); serr == nil {
		if sysMap, ok := sysResp["SystemInfo"].(map[string]any); ok {
			info.Hardware = asString(sysMap["HardWare"])
			info.Firmware = asString(sysMap["SoftWareVersion"])
			info.SerialNo = asString(sysMap["SerialNo"])

			videoIn := asInt(sysMap["VideoInChannel"])
			extraCh := asInt(sysMap["ExtraChannel"])
			digCh := asInt(sysMap["DigChannel"])
			total := videoIn + extraCh
			if digCh > total {
				total = digCh
			}
			if total > info.ChannelCount {
				info.ChannelCount = total
			}
		}
	}

	titles, _ := client.GetChannelTitles(ctx)
	if len(titles) > info.ChannelCount {
		info.ChannelCount = len(titles)
	}

	digitCfg, _ := client.GetConfig(ctx, "NetWork.NetDigitChnStatus")
	connected := ParseDigitChannelStatus(digitCfg)
	if len(connected) > info.ChannelCount {
		info.ChannelCount = len(connected)
	}

	if info.ChannelCount < 1 {
		info.ChannelCount = 1
	}
	if info.ChannelCount > 64 {
		info.ChannelCount = 64
	}
	info.Channels = BuildNVRChannels(info.ChannelCount, titles, connected)
	return info, nil
}

func asString(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func asInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return 0
	}
}
