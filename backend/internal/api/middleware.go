package api

import (
	"net/http"
	"strings"

	"github.com/mycams/mycams/internal/auth"
)

func extractAuthToken(r *http.Request) string {
	if authHdr := strings.TrimSpace(r.Header.Get("Authorization")); authHdr != "" {
		if len(authHdr) > 7 && strings.EqualFold(authHdr[:7], "Bearer ") {
			if tok := strings.TrimSpace(authHdr[7:]); tok != "" {
				return tok
			}
		}
	}
	if cookie, err := r.Cookie(auth.SessionCookieName); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	if r.Method == http.MethodGet && isMediaStreamRoute(r.URL.Path) {
		if tok := strings.TrimSpace(r.URL.Query().Get("token")); tok != "" {
			return tok
		}
	}
	return ""
}

func isMediaStreamRoute(path string) bool {
	for _, suffix := range []string{"/ws", "/hls", "/hls-segment", "/mp4", "/snapshot"} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

func (s *Server) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawToken := extractAuthToken(r)
		if rawToken == "" {
			writeError(w, http.StatusUnauthorized, "Sessão não autenticada")
			return
		}
		claims, err := s.sessions.VerifyToken(rawToken)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Sessão inválida ou expirada")
			return
		}
		user, uerr := s.store.GetUserByID(r.Context(), claims.UserID)
		if uerr != nil {
			writeError(w, http.StatusUnauthorized, "Sessão inválida ou usuário removido")
			return
		}
		// Refresh identity from DB so role changes or deletions take effect immediately.
		refreshed := *claims
		refreshed.Role = user.Role
		refreshed.Username = user.Username
		next.ServeHTTP(w, r.WithContext(withClaims(r.Context(), &refreshed)))
	})
}

func (s *Server) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := getClaims(r.Context())
		if claims == nil || claims.Role != "admin" {
			writeError(w, http.StatusForbidden, "Acesso restrito a administradores")
			return
		}
		next.ServeHTTP(w, r)
	})
}
