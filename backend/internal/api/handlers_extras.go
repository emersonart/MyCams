package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mycams/mycams/internal/db"
	"github.com/mycams/mycams/internal/drivers/discovery"
	"github.com/mycams/mycams/internal/media"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "ok"
	if err := s.store.Ping(ctx); err != nil {
		dbStatus = "error"
	}
	mediaStatus := "ok"
	if err := s.go2rtc.HealthCheck(ctx); err != nil {
		mediaStatus = "error"
	}

	overall := "ok"
	httpCode := http.StatusOK
	if dbStatus != "ok" {
		overall = "degraded"
		httpCode = http.StatusServiceUnavailable
	} else if mediaStatus != "ok" {
		overall = "degraded"
	}

	writeJSON(w, httpCode, map[string]string{
		"status": overall,
		"db":     dbStatus,
		"go2rtc": mediaStatus,
	})
}

func (s *Server) handleDiscoverySubnets(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	subnets, method := discovery.DetectLocalSubnets(ctx, s.lanSubnet)
	if subnets == nil {
		subnets = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"subnets":         subnets,
		"detectionMethod": method,
	})
}

func (s *Server) handleDiscoveryScan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CIDR string `json:"cidr"`
	}
	if r.ContentLength > 0 {
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	res, err := discovery.Scan(ctx, strings.TrimSpace(req.CIDR), s.lanSubnet)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Mark devices that match an already registered camera host
	cams, listErr := s.store.ListCameras(r.Context())
	if listErr == nil {
		hostToID := make(map[string]int64, len(cams))
		for _, c := range cams {
			if c.Host != "" {
				hostToID[c.Host] = c.ID
			}
		}
		for i := range res.Devices {
			if id, ok := hostToID[res.Devices[i].IP]; ok {
				camID := id
				res.Devices[i].AlreadyAdded = true
				res.Devices[i].ExistingCameraID = &camID
			}
		}
	}

	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListCloudAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := s.store.ListCloudAccounts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar integrações cloud")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"accounts": accounts})
}

func (s *Server) handleCreateCloudAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider     string `json:"provider"`
		Label        string `json:"label"`
		Region       string `json:"region"`
		Mode         string `json:"mode"` // "cloud" | "smart"
		UID          string `json:"uid"`
		ClientID     string `json:"clientId"`
		ClientSecret string `json:"clientSecret"`
		Email        string `json:"email"`
		Password     string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Provider = strings.ToLower(strings.TrimSpace(req.Provider))
	if req.Provider == "" {
		req.Provider = "tuya"
	}
	req.Label = strings.TrimSpace(req.Label)
	if req.Label == "" {
		writeError(w, http.StatusBadRequest, "Nome/rótulo da conta é obrigatório")
		return
	}
	if req.Region == "" {
		req.Region = "us"
	}

	creds := media.CloudCredentials{
		Mode:         strings.TrimSpace(req.Mode),
		UID:          strings.TrimSpace(req.UID),
		ClientID:     strings.TrimSpace(req.ClientID),
		ClientSecret: strings.TrimSpace(req.ClientSecret),
		Email:        strings.TrimSpace(req.Email),
		Password:     req.Password,
	}
	rawCreds, _ := json.Marshal(creds)
	encCreds, err := s.cipher.Encrypt(string(rawCreds))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao criptografar credenciais cloud")
		return
	}

	acc, err := s.store.CreateCloudAccount(r.Context(), db.CloudAccount{
		Provider:       req.Provider,
		Label:          req.Label,
		Region:         strings.ToLower(strings.TrimSpace(req.Region)),
		CredentialsEnc: encCreds,
		Status:         "active",
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "Erro ao salvar conta cloud")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"account": acc})
}

func (s *Server) handleDeleteCloudAccount(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	if err := s.store.DeleteCloudAccount(r.Context(), id); errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Conta não encontrada")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao remover conta cloud")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := s.store.ListAuditLogs(r.Context(), 100)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar logs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"logs": logs})
}
