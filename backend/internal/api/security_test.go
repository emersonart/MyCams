package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateHLSTarget(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"hls/playlist.m3u8?id=cam_main-1", "/api/hls/playlist.m3u8?id=cam_main-1"},
		{"/api/hls/seg_001.ts", "/api/hls/seg_001.ts"},
		{"hls/init.mp4?id=abc123", "/api/hls/init.mp4?id=abc123"},
		{"/hls/seg.m4s", "/api/hls/seg.m4s"},
	}
	for _, tc := range valid {
		got, err := validateHLSTarget(tc.in)
		if err != nil {
			t.Fatalf("expected %q to pass, got error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("expected %q -> %q, got %q", tc.in, tc.want, got)
		}
	}

	invalid := []string{
		"",
		"streams",
		"/api/streams",
		"streams?src=other_cam_main",
		"hls/playlist.m3u8?src=other_cam",
		"hls/playlist.m3u8?id=abc&src=hijack",
		"../streams",
		"hls/../streams.m3u8",
		"http://127.0.0.1:1984/api/streams",
		"hls/file.m3u8\\bad",
		"hls/bad file.ts",
	}
	for _, bad := range invalid {
		if got, err := validateHLSTarget(bad); err == nil {
			t.Fatalf("expected %q to be rejected, but got %q", bad, got)
		}
	}
}

func TestClientIPTrustsHeadersOnlyFromPrivatePeers(t *testing.T) {
	reqPublic := httptest.NewRequest(http.MethodGet, "/api/auth/login", nil)
	reqPublic.RemoteAddr = "198.51.100.10:54321"
	reqPublic.Header.Set("CF-Connecting-IP", "203.0.113.99")
	reqPublic.Header.Set("X-Forwarded-For", "203.0.113.77")
	if got := clientIP(reqPublic); got != "198.51.100.10" {
		t.Fatalf("expected public peer IP 198.51.100.10, got %q", got)
	}

	reqProxy := httptest.NewRequest(http.MethodGet, "/api/auth/login", nil)
	reqProxy.RemoteAddr = "172.18.0.5:41234"
	reqProxy.Header.Set("CF-Connecting-IP", "203.0.113.99")
	if got := clientIP(reqProxy); got != "203.0.113.99" {
		t.Fatalf("expected CF-Connecting-IP from private proxy peer, got %q", got)
	}

	reqSpoofedVal := httptest.NewRequest(http.MethodGet, "/api/auth/login", nil)
	reqSpoofedVal.RemoteAddr = "127.0.0.1:12345"
	reqSpoofedVal.Header.Set("CF-Connecting-IP", "not-an-ip")
	reqSpoofedVal.Header.Set("X-Forwarded-For", "198.51.100.55, 10.0.0.1")
	if got := clientIP(reqSpoofedVal); got != "198.51.100.55" {
		t.Fatalf("expected valid XFF fallback 198.51.100.55, got %q", got)
	}
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	h := securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	h.ServeHTTP(rec, req)

	for _, hdr := range []string{
		"X-Content-Type-Options",
		"X-Frame-Options",
		"Referrer-Policy",
		"Permissions-Policy",
		"Content-Security-Policy",
	} {
		if rec.Header().Get(hdr) == "" {
			t.Fatalf("missing security header %s", hdr)
		}
	}
}
