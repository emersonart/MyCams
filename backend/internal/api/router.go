package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mycams/mycams/internal/auth"
	"github.com/mycams/mycams/internal/crypto"
	"github.com/mycams/mycams/internal/db"
	"github.com/mycams/mycams/internal/media"
)

// Server wires HTTP handlers, persistence, encryption, and go2rtc gateway.
type Server struct {
	store        *db.Store
	cipher       *crypto.Cipher
	sessions     *auth.SessionManager
	loginLimiter *auth.RateLimiter
	go2rtc       *media.Go2RTCClient
	proxyHTTP    *http.Client
	staticDir     string
	lanSubnet     string
	setupMu       sync.Mutex
	ptzMu         sync.Mutex
	lastPTZAction map[int64]string
}

// NewServer constructs the application HTTP server.
func NewServer(store *db.Store, cipher *crypto.Cipher, sessions *auth.SessionManager, go2rtc *media.Go2RTCClient, staticDir, lanSubnet string) *Server {
	return &Server{
		store:         store,
		cipher:        cipher,
		sessions:      sessions,
		loginLimiter:  auth.NewRateLimiter(10, 5*time.Minute),
		go2rtc:        go2rtc,
		proxyHTTP:     &http.Client{Timeout: 12 * time.Second},
		staticDir:     staticDir,
		lanSubnet:     lanSubnet,
		lastPTZAction: make(map[int64]string),
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self' ws: wss:; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

// Router configures all /api routes and static SPA fallback.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(securityHeaders)

	r.Route("/api", func(api chi.Router) {
		// Public routes
		api.Get("/health", s.handleHealth)
		api.Get("/auth/setup-status", s.handleSetupStatus)
		api.Post("/auth/setup", s.handleSetup)
		api.Post("/auth/login", s.handleLogin)

		// Authenticated routes
		api.Group(func(authR chi.Router) {
			authR.Use(s.RequireAuth)

			authR.Post("/auth/logout", s.handleLogout)
			authR.Get("/auth/me", s.handleMe)
			authR.Post("/auth/change-password", s.handleChangePassword)
			authR.Post("/auth/2fa/setup", s.handleTOTPSetup)
			authR.Post("/auth/2fa/enable", s.handleTOTPEnable)
			authR.Post("/auth/2fa/disable", s.handleTOTPDisable)

			authR.Get("/layouts", s.handleListLayouts)
			authR.Post("/layouts", s.handleCreateLayout)
			authR.Delete("/layouts/{id}", s.handleDeleteLayout)

			authR.Get("/locations", s.handleListLocations)
			authR.Get("/nvrs", s.handleListNVRs)
			authR.Get("/nvrs/{id}", s.handleGetNVR)
			authR.Get("/cameras", s.handleListCameras)
			authR.Get("/cameras/{id}", s.handleGetCamera)

			authR.Get("/cameras/{id}/ws", s.handleStreamWS)
			authR.Get("/cameras/{id}/hls", s.handleStreamHLS)
			authR.Get("/cameras/{id}/hls-segment", s.handleStreamHLSSegment)
			authR.Get("/cameras/{id}/mp4", s.handleStreamMP4)
			authR.Get("/cameras/{id}/snapshot", s.handleSnapshot)

			authR.Post("/cameras/{id}/ptz", s.handleCameraPTZ)
			authR.Get("/cameras/{id}/presets", s.handleListPresets)
			authR.Post("/cameras/{id}/presets/{presetId}/goto", s.handleGotoPreset)

			// Admin-only routes
			authR.Group(func(adminR chi.Router) {
				adminR.Use(s.RequireAdmin)

				adminR.Post("/locations", s.handleCreateLocation)
				adminR.Put("/locations/{id}", s.handleUpdateLocation)
				adminR.Delete("/locations/{id}", s.handleDeleteLocation)

				adminR.Post("/nvrs", s.handleCreateNVR)
				adminR.Put("/nvrs/{id}", s.handleUpdateNVR)
				adminR.Delete("/nvrs/{id}", s.handleDeleteNVR)
				adminR.Post("/nvrs/{id}/probe", s.handleProbeNVR)
				adminR.Post("/nvrs/{id}/sync-channels", s.handleSyncNVRChannels)

				adminR.Post("/cameras", s.handleCreateCamera)
				adminR.Put("/cameras/{id}", s.handleUpdateCamera)
				adminR.Patch("/cameras/{id}/capabilities", s.handleUpdateCameraCapabilities)
				adminR.Delete("/cameras/{id}", s.handleDeleteCamera)
				adminR.Post("/cameras/{id}/test", s.handleTestCamera)
				adminR.Post("/cameras/{id}/presets", s.handleCreatePreset)
				adminR.Delete("/cameras/{id}/presets/{presetId}", s.handleDeletePreset)

				adminR.Get("/discovery/subnets", s.handleDiscoverySubnets)
				adminR.Post("/discovery/scan", s.handleDiscoveryScan)

				adminR.Get("/cloud-accounts", s.handleListCloudAccounts)
				adminR.Post("/cloud-accounts", s.handleCreateCloudAccount)
				adminR.Delete("/cloud-accounts/{id}", s.handleDeleteCloudAccount)

				adminR.Get("/users", s.handleListUsers)
				adminR.Post("/users", s.handleCreateUser)
				adminR.Delete("/users/{id}", s.handleDeleteUser)
				adminR.Get("/users/{id}/permissions", s.handleGetUserPermissions)
				adminR.Put("/users/{id}/permissions", s.handleSetUserPermissions)

				adminR.Get("/audit-logs", s.handleListAuditLogs)
			})
		})
	})

	r.Get("/*", s.handleStaticSPA)
	return r
}

func (s *Server) handleStaticSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
		writeError(w, http.StatusNotFound, "Rota não encontrada")
		return
	}
	if s.staticDir == "" {
		http.NotFound(w, r)
		return
	}

	cleaned := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
	if cleaned == "." || cleaned == "" {
		cleaned = "index.html"
	}
	baseDir := filepath.Clean(s.staticDir)
	candidate := filepath.Join(baseDir, cleaned)
	rel, relErr := filepath.Rel(baseDir, candidate)
	if relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		http.NotFound(w, r)
		return
	}

	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		http.ServeFile(w, r, candidate)
		return
	}

	indexFile := filepath.Join(s.staticDir, "index.html")
	if _, err := os.Stat(indexFile); err == nil {
		http.ServeFile(w, r, indexFile)
		return
	}
	http.NotFound(w, r)
}
