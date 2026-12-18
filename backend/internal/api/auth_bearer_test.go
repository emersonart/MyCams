package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mycams/mycams/internal/auth"
)

func TestExtractAuthToken(t *testing.T) {
	t.Run("extracts bearer token case-insensitively", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/cameras", nil)
		req.Header.Set("Authorization", "bearer my-jwt-token")
		if got := extractAuthToken(req); got != "my-jwt-token" {
			t.Fatalf("expected my-jwt-token, got %q", got)
		}
	})

	t.Run("extracts session cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/cameras", nil)
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "cookie-tok"})
		if got := extractAuthToken(req); got != "cookie-tok" {
			t.Fatalf("expected cookie-tok, got %q", got)
		}
	})

	t.Run("extracts query token only on media routes", func(t *testing.T) {
		mediaReq := httptest.NewRequest(http.MethodGet, "/api/cameras/1/hls?token=hls-tok", nil)
		if got := extractAuthToken(mediaReq); got != "hls-tok" {
			t.Fatalf("expected hls-tok, got %q", got)
		}

		mp4Req := httptest.NewRequest(http.MethodGet, "/api/cameras/1/mp4?token=mp4-tok", nil)
		if got := extractAuthToken(mp4Req); got != "mp4-tok" {
			t.Fatalf("expected mp4-tok, got %q", got)
		}

		restReq := httptest.NewRequest(http.MethodGet, "/api/cameras?token=should-ignore", nil)
		if got := extractAuthToken(restReq); got != "" {
			t.Fatalf("expected empty token on non-media route, got %q", got)
		}
	})
}
