package media

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/mycams/mycams/internal/db"
)

func TestBuildStreamSources(t *testing.T) {
	t.Run("DVRIP iCSee with special characters in password", func(t *testing.T) {
		cam := db.Camera{
			StreamProtocol: "dvrip",
			Host:           "192.168.1.55",
			Port:           34567,
			Username:       "admin",
			Channel:        0,
		}
		mainSrc, subSrc := BuildStreamSources(cam, "p@ss:123", nil, nil)
		if !strings.HasPrefix(mainSrc, "dvrip://admin:p%40ss%3A123@192.168.1.55:34567") {
			t.Fatalf("unexpected dvrip mainSrc: %q", mainSrc)
		}
		if !strings.Contains(mainSrc, "subtype=0") || !strings.Contains(subSrc, "subtype=1") {
			t.Fatalf("expected subtype=0/1, got main=%q sub=%q", mainSrc, subSrc)
		}
	})

	t.Run("RTSP injects credentials only when missing", func(t *testing.T) {
		cam := db.Camera{
			StreamProtocol: "rtsp",
			Username:       "admin",
			MainStreamURI:  "rtsp://192.168.1.80:554/cam/realmonitor?channel=1&subtype=0",
			SubStreamURI:   "rtsp://other:pass@192.168.1.80:554/cam/realmonitor?channel=1&subtype=1",
		}
		mainSrc, subSrc := BuildStreamSources(cam, "secret", nil, nil)
		if mainSrc != "rtsp://admin:secret@192.168.1.80:554/cam/realmonitor?channel=1&subtype=0" {
			t.Fatalf("unexpected rtsp mainSrc: %q", mainSrc)
		}
		if subSrc != "rtsp://other:pass@192.168.1.80:554/cam/realmonitor?channel=1&subtype=1" {
			t.Fatalf("should preserve existing credentials in subSrc, got %q", subSrc)
		}
	})

	t.Run("Tuya OpenAPI cloud camera", func(t *testing.T) {
		cam := db.Camera{
			StreamProtocol: "tuya",
			CloudDeviceID:  "eb1234567890",
		}
		acc := &db.CloudAccount{
			Provider: "tuya",
			Region:   "us",
		}
		creds := &CloudCredentials{
			Mode:         "cloud",
			UID:          "u123",
			ClientID:     "cid123",
			ClientSecret: "csec123",
		}
		mainSrc, subSrc := BuildStreamSources(cam, "", acc, creds)
		if !strings.HasPrefix(mainSrc, "tuya://openapi.tuyaus.com?") || !strings.Contains(mainSrc, "device_id=eb1234567890") {
			t.Fatalf("unexpected tuya source: %q", mainSrc)
		}
		if subSrc != mainSrc {
			t.Fatalf("expected fallback subSrc=mainSrc for tuya cloud, got %q", subSrc)
		}
	})
}

func TestSyncCameraRegistersFFmpegH264Fallback(t *testing.T) {
	recorded := make(map[string][]string)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/streams" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		q, _ := url.ParseQuery(r.URL.RawQuery)
		recorded[q.Get("name")] = q["src"]
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewGo2RTCClient(srv.URL)
	cam := db.Camera{
		Slug:           "frente-esquerda",
		StreamProtocol: "dvrip",
		Host:           "192.168.1.100",
		Port:           34567,
		Username:       "admin",
		Channel:        0,
		Enabled:        true,
	}

	if err := client.SyncCamera(context.Background(), cam, "pass", nil, nil); err != nil {
		t.Fatalf("SyncCamera failed: %v", err)
	}

	for _, suffix := range []string{"_main", "_sub"} {
		name := "frente-esquerda" + suffix
		srcs := recorded[name]
		if len(srcs) != 3 {
			t.Fatalf("expected 3 sources for %s, got %+v", name, srcs)
		}
		if !strings.HasPrefix(srcs[0], "dvrip://") {
			t.Fatalf("expected dvrip primary source, got %q", srcs[0])
		}
		if !strings.HasPrefix(srcs[1], "rtsp://192.168.1.100:554/user=admin&password=pass&channel=1&stream=") {
			t.Fatalf("expected Xiongmai RTSP fallback, got %q", srcs[1])
		}
		if srcs[2] != "ffmpeg:"+name+"#video=h264" {
			t.Fatalf("expected ffmpeg h264 fallback, got %q", srcs[2])
		}
	}
}

func TestValidateStreamURI(t *testing.T) {
	valid := []string{
		"",
		"rtsp://admin:pass@192.168.1.10:554/cam/realmonitor?channel=1&subtype=0",
		"dvrip://admin:pass@192.168.1.20:34567?channel=0&subtype=0",
		"onvif://admin:pass@192.168.1.30:80",
	}
	for _, uri := range valid {
		if err := ValidateStreamURI(uri); err != nil {
			t.Fatalf("expected valid URI %q, got error: %v", uri, err)
		}
	}

	invalid := []string{
		"exec:touch /tmp/pwn",
		"ffmpeg:rtsp://192.168.1.10:554/stream#video=h264",
		"file:///etc/passwd",
		"rtsp://192.168.1.10:554/stream#exec=whoami",
		"rtsp://192.168.1.10:554/stream\nexec:id",
	}
	for _, uri := range invalid {
		if err := ValidateStreamURI(uri); err == nil {
			t.Fatalf("expected dangerous URI %q to be rejected", uri)
		}
	}
}
