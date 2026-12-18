package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mycams/mycams/internal/db"
	"github.com/mycams/mycams/internal/drivers/dvrip"
	"github.com/mycams/mycams/internal/drivers/onvif"
	"github.com/mycams/mycams/internal/media"
)

type cameraPayload struct {
	LocationID      *int64           `json:"locationId"`
	Name            string           `json:"name"`
	Slug            string           `json:"slug"`
	Brand           string           `json:"brand"`
	StreamProtocol  string           `json:"streamProtocol"`
	ControlProtocol string           `json:"controlProtocol"`
	Host            string           `json:"host"`
	Port            int              `json:"port"`
	ControlPort     int              `json:"controlPort"`
	Username        string           `json:"username"`
	Password        *string          `json:"password"`
	MainStreamURI   string           `json:"mainStreamUri"`
	SubStreamURI    string           `json:"subStreamUri"`
	Channel         int              `json:"channel"`
	CloudAccountID  *int64           `json:"cloudAccountId"`
	CloudDeviceID   string           `json:"cloudDeviceId"`
	Capabilities    *db.Capabilities `json:"capabilities"`
	Enabled         *bool            `json:"enabled"`
	SortOrder       int              `json:"sortOrder"`
}

func (s *Server) handleListCameras(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	cams, err := s.store.ListCameras(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar câmeras")
		return
	}
	if claims.Role != "admin" {
		filtered := make([]db.Camera, 0, len(cams))
		for _, c := range cams {
			canView, _, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, c.ID)
			if err == nil && canView {
				filtered = append(filtered, c)
			}
		}
		cams = filtered
	}
	writeJSON(w, http.StatusOK, map[string]any{"cameras": cams})
}

func (s *Server) handleGetCamera(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, _, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, id)
	if err != nil || !canView {
		writeError(w, http.StatusForbidden, "Sem permissão para esta câmera")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Câmera não encontrada")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar câmera")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"camera": cam})
}

func (s *Server) handleCreateCamera(w http.ResponseWriter, r *http.Request) {
	var req cameraPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Nome da câmera é obrigatório")
		return
	}
	if err := media.ValidateStreamURI(req.MainStreamURI); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("MainStreamURI inválida: %v", err))
		return
	}
	if err := media.ValidateStreamURI(req.SubStreamURI); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("SubStreamURI inválida: %v", err))
		return
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = slugify(req.Name) + "-" + strconv.FormatInt(time.Now().Unix()%10000, 10)
	} else {
		slug = slugify(slug)
	}

	plainPass := ""
	if req.Password != nil {
		plainPass = *req.Password
	}
	passEnc, err := s.cipher.Encrypt(plainPass)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao criptografar senha da câmera")
		return
	}

	camInput := buildCameraModel(req, slug, passEnc, true)
	cam, err := s.store.CreateCamera(r.Context(), camInput)
	if err != nil {
		log.Printf("create camera error: %v", err)
		writeError(w, http.StatusBadRequest, "Erro ao criar câmera")
		return
	}

	s.syncCameraToMedia(r.Context(), *cam, plainPass)

	claims := getClaims(r.Context())
	s.store.InsertAuditLog(r.Context(), &claims.UserID, &cam.ID, "camera.create", map[string]any{"name": cam.Name, "protocol": cam.StreamProtocol}, clientIP(r))
	writeJSON(w, http.StatusCreated, map[string]any{"camera": cam})
}

func (s *Server) handleUpdateCamera(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	existing, err := s.store.GetCameraByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Câmera não encontrada")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar câmera")
		return
	}

	var req cameraPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Nome da câmera é obrigatório")
		return
	}
	if err := media.ValidateStreamURI(req.MainStreamURI); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("MainStreamURI inválida: %v", err))
		return
	}
	if err := media.ValidateStreamURI(req.SubStreamURI); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("SubStreamURI inválida: %v", err))
		return
	}

	slug := existing.Slug
	if strings.TrimSpace(req.Slug) != "" {
		slug = slugify(req.Slug)
	}

	passEnc := existing.PasswordEnc
	plainPass, _ := s.cipher.Decrypt(existing.PasswordEnc)
	if req.Password != nil {
		plainPass = *req.Password
		passEnc, err = s.cipher.Encrypt(plainPass)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Erro ao criptografar senha")
			return
		}
	}

	camInput := buildCameraModel(req, slug, passEnc, existing.Enabled)
	updated, err := s.store.UpdateCamera(r.Context(), id, camInput)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Erro ao atualizar câmera")
		return
	}

	if existing.Slug != updated.Slug {
		_ = s.go2rtc.RemoveCamera(r.Context(), existing.Slug)
	}
	s.syncCameraToMedia(r.Context(), *updated, plainPass)

	claims := getClaims(r.Context())
	s.store.InsertAuditLog(r.Context(), &claims.UserID, &updated.ID, "camera.update", map[string]any{"name": updated.Name}, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"camera": updated})
}

func (s *Server) handleDeleteCamera(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	existing, err := s.store.GetCameraByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Câmera não encontrada")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar câmera")
		return
	}

	if err := s.store.DeleteCamera(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao remover câmera")
		return
	}
	_ = s.go2rtc.RemoveCamera(r.Context(), existing.Slug)

	claims := getClaims(r.Context())
	s.store.InsertAuditLog(r.Context(), &claims.UserID, nil, "camera.delete", map[string]any{"name": existing.Name}, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleTestCamera(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Câmera não encontrada")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar câmera")
		return
	}
	plainPass, _ := s.cipher.Decrypt(cam.PasswordEnc)

	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()

	result := map[string]any{
		"ok":      false,
		"details": "",
	}

	switch {
	case cam.StreamProtocol == "tuya":
		if cam.CloudAccountID == nil || cam.CloudDeviceID == "" {
			result["details"] = "Conta Cloud ou Device ID não configurado"
		} else {
			result["ok"] = true
			result["details"] = "Configuração Tuya registrada no go2rtc; abra o stream ao vivo para validar pela nuvem."
		}
	case cam.StreamProtocol == "dvrip" || cam.ControlProtocol == "dvrip":
		port := cam.ControlPort
		if port <= 0 {
			port = cam.Port
		}
		if port <= 0 {
			port = 34567
		}
		client, cerr := dvrip.Connect(ctx, cam.Host, port, cam.Username, plainPass)
		if cerr != nil {
			result["details"] = fmt.Sprintf("Falha DVRIP (%s:%d): %v", cam.Host, port, cerr)
		} else {
			defer client.Close()
			info, _ := client.GetSystemInfo(ctx)
			result["ok"] = true
			result["details"] = "Conectado e autenticado via DVRIP (porta " + strconv.Itoa(port) + ")"
			if info != nil {
				result["deviceInfo"] = info
			}
		}
	case cam.ControlProtocol == "onvif" || cam.StreamProtocol == "onvif":
		ctrlPort := cam.ControlPort
		if ctrlPort <= 0 {
			ctrlPort = 80
		}
		oc := onvif.NewClient(cam.Host, ctrlPort, cam.Username, plainPass)
		profiles, perr := oc.GetProfiles(ctx)
		if perr != nil {
			result["details"] = fmt.Sprintf("Falha ONVIF (%s:%d): %v", cam.Host, ctrlPort, perr)
		} else {
			var streamURI string
			if len(profiles) > 0 {
				streamURI, _ = oc.GetStreamUri(ctx, profiles[0].Token)
			}
			result["ok"] = true
			result["details"] = fmt.Sprintf("ONVIF OK (%d perfil(is) encontrado(s))", len(profiles))
			if streamURI != "" {
				result["discoveredStreamUri"] = streamURI
			}
		}
	default:
		port := cam.Port
		if port <= 0 {
			port = 554
		}
		conn, derr := net.DialTimeout("tcp", net.JoinHostPort(cam.Host, strconv.Itoa(port)), 3*time.Second)
		if derr != nil {
			result["details"] = fmt.Sprintf("Porta %d inacessível em %s: %v", port, cam.Host, derr)
		} else {
			_ = conn.Close()
			result["ok"] = true
			result["details"] = fmt.Sprintf("Porta RTSP %d acessível em %s", port, cam.Host)
		}
	}

	now := time.Now()
	if ok, _ := result["ok"].(bool); ok {
		_ = s.store.UpdateCameraStatus(r.Context(), cam.ID, "online", &now)
	} else {
		_ = s.store.UpdateCameraStatus(r.Context(), cam.ID, "offline", nil)
	}

	writeJSON(w, http.StatusOK, result)
}

type ptzRequest struct {
	Action     string `json:"action"`     // up, down, left, right, zoom_in, zoom_out, stop
	LastAction string `json:"lastAction"` // optional direction to stop
	Speed      int    `json:"speed"`      // 1..8
}

func (s *Server) handleCameraPTZ(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, canPTZ, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, id)
	if err != nil || !canView || !canPTZ {
		writeError(w, http.StatusForbidden, "Sem permissão de controle PTZ nesta câmera")
		return
	}

	cam, err := s.store.GetCameraByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Câmera não encontrada")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar câmera")
		return
	}

	var req ptzRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if req.Speed <= 0 {
		req.Speed = 5
	}
	plainPass, _ := s.cipher.Decrypt(cam.PasswordEnc)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	isStop := strings.EqualFold(req.Action, "stop")
	mappedAction := applyPTZInversion(req.Action, cam.Capabilities)
	mappedLast := applyPTZInversion(req.LastAction, cam.Capabilities)

	switch cam.ControlProtocol {
	case "dvrip":
		port := cam.ControlPort
		if port <= 0 {
			port = 34567
		}
		client, cerr := dvrip.Connect(ctx, cam.Host, port, cam.Username, plainPass)
		if cerr != nil {
			writeError(w, http.StatusBadGateway, fmt.Sprintf("Erro DVRIP PTZ: %v", cerr))
			return
		}
		defer client.Close()
		cmdAction := mappedAction
		s.ptzMu.Lock()
		if !isStop {
			s.lastPTZAction[cam.ID] = mappedAction
		} else {
			if strings.TrimSpace(mappedLast) != "" {
				cmdAction = mappedLast
			} else if prev := s.lastPTZAction[cam.ID]; prev != "" {
				cmdAction = prev
			}
			delete(s.lastPTZAction, cam.ID)
		}
		s.ptzMu.Unlock()
		if perr := client.PTZMove(ctx, cam.Channel, cmdAction, req.Speed, 0, isStop); perr != nil {
			writeError(w, http.StatusBadGateway, fmt.Sprintf("Falha comando PTZ DVRIP: %v", perr))
			return
		}

	case "onvif":
		port := cam.ControlPort
		if port <= 0 {
			port = 80
		}
		oc := onvif.NewClient(cam.Host, port, cam.Username, plainPass)
		profiles, perr := oc.GetProfiles(ctx)
		if perr != nil || len(profiles) == 0 {
			writeError(w, http.StatusBadGateway, "Não foi possível obter perfil ONVIF para PTZ")
			return
		}
		token := profiles[0].Token
		if isStop {
			if serr := oc.Stop(ctx, token); serr != nil {
				writeError(w, http.StatusBadGateway, fmt.Sprintf("Falha ONVIF Stop: %v", serr))
				return
			}
		} else {
			pan, tilt, zoom := ptzActionToVector(mappedAction, req.Speed)
			if merr := oc.ContinuousMove(ctx, token, pan, tilt, zoom); merr != nil {
				writeError(w, http.StatusBadGateway, fmt.Sprintf("Falha ONVIF ContinuousMove: %v", merr))
				return
			}
		}

	default:
		writeError(w, http.StatusBadRequest, "Esta câmera não possui protocolo PTZ configurado")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleUpdateCameraCapabilities(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	var caps db.Capabilities
	if err := decodeJSON(r, &caps); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	updated, err := s.store.UpdateCameraCapabilities(r.Context(), id, caps)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Câmera não encontrada")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao atualizar preferências da câmera")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"camera": updated})
}

func applyPTZInversion(action string, caps db.Capabilities) string {
	norm := strings.ToLower(strings.TrimSpace(action))
	switch norm {
	case "left":
		if caps.InvertPTZHorizontal {
			return "right"
		}
	case "right":
		if caps.InvertPTZHorizontal {
			return "left"
		}
	case "up":
		if caps.InvertPTZVertical {
			return "down"
		}
	case "down":
		if caps.InvertPTZVertical {
			return "up"
		}
	}
	return norm
}

func ptzActionToVector(action string, speed int) (pan, tilt, zoom float64) {
	v := float64(speed) / 8.0
	if v < 0.2 {
		v = 0.2
	}
	if v > 1.0 {
		v = 1.0
	}
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "up":
		return 0, v, 0
	case "down":
		return 0, -v, 0
	case "left":
		return -v, 0, 0
	case "right":
		return v, 0, 0
	case "zoom_in":
		return 0, 0, v
	case "zoom_out":
		return 0, 0, -v
	default:
		return 0, 0, 0
	}
}

func (s *Server) handleListPresets(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, _, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, id)
	if err != nil || !canView {
		writeError(w, http.StatusForbidden, "Sem permissão para esta câmera")
		return
	}
	presets, err := s.store.ListCameraPresets(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar presets")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"presets": presets})
}

func (s *Server) handleCreatePreset(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Câmera não encontrada")
		return
	}
	var req struct {
		Name        string `json:"name"`
		PresetToken string `json:"presetToken"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Nome do preset é obrigatório")
		return
	}

	existing, _ := s.store.ListCameraPresets(r.Context(), id)
	token := strings.TrimSpace(req.PresetToken)
	if token == "" {
		token = strconv.Itoa(len(existing) + 1)
	}

	plainPass, _ := s.cipher.Decrypt(cam.PasswordEnc)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	switch cam.ControlProtocol {
	case "dvrip":
		idx, _ := strconv.Atoi(token)
		if idx <= 0 {
			idx = len(existing) + 1
			token = strconv.Itoa(idx)
		}
		if client, cerr := dvrip.Connect(ctx, cam.Host, cam.ControlPort, cam.Username, plainPass); cerr == nil {
			_ = client.PTZMove(ctx, cam.Channel, "set_preset", 5, idx, false)
			_ = client.Close()
		}
	case "onvif":
		oc := onvif.NewClient(cam.Host, cam.ControlPort, cam.Username, plainPass)
		if profiles, perr := oc.GetProfiles(ctx); perr == nil && len(profiles) > 0 {
			if returnedToken, serr := oc.SetPreset(ctx, profiles[0].Token, req.Name); serr == nil && returnedToken != "" {
				token = returnedToken
			}
		}
	}

	preset, err := s.store.CreateCameraPreset(r.Context(), db.CameraPreset{
		CameraID:    id,
		Name:        req.Name,
		PresetToken: token,
		SortOrder:   len(existing),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao salvar preset")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"preset": preset})
}

func (s *Server) handleGotoPreset(w http.ResponseWriter, r *http.Request) {
	camID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	presetID, err := strconv.ParseInt(chi.URLParam(r, "presetId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Preset ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, canPTZ, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, camID)
	if err != nil || !canView || !canPTZ {
		writeError(w, http.StatusForbidden, "Sem permissão PTZ")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), camID)
	if err != nil {
		writeError(w, http.StatusNotFound, "Câmera não encontrada")
		return
	}
	preset, err := s.store.GetCameraPreset(r.Context(), camID, presetID)
	if err != nil {
		writeError(w, http.StatusNotFound, "Preset não encontrado")
		return
	}

	plainPass, _ := s.cipher.Decrypt(cam.PasswordEnc)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	switch cam.ControlProtocol {
	case "dvrip":
		idx, _ := strconv.Atoi(preset.PresetToken)
		client, cerr := dvrip.Connect(ctx, cam.Host, cam.ControlPort, cam.Username, plainPass)
		if cerr != nil {
			writeError(w, http.StatusBadGateway, fmt.Sprintf("Erro DVRIP: %v", cerr))
			return
		}
		defer client.Close()
		if perr := client.PTZMove(ctx, cam.Channel, "goto_preset", 5, idx, false); perr != nil {
			writeError(w, http.StatusBadGateway, fmt.Sprintf("Falha preset DVRIP: %v", perr))
			return
		}
	case "onvif":
		oc := onvif.NewClient(cam.Host, cam.ControlPort, cam.Username, plainPass)
		profiles, perr := oc.GetProfiles(ctx)
		if perr != nil || len(profiles) == 0 {
			writeError(w, http.StatusBadGateway, "Perfil ONVIF indisponível")
			return
		}
		if gerr := oc.GotoPreset(ctx, profiles[0].Token, preset.PresetToken); gerr != nil {
			writeError(w, http.StatusBadGateway, fmt.Sprintf("Falha preset ONVIF: %v", gerr))
			return
		}
	default:
		writeError(w, http.StatusBadRequest, "Protocolo sem suporte a preset")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleDeletePreset(w http.ResponseWriter, r *http.Request) {
	camID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	presetID, err := strconv.ParseInt(chi.URLParam(r, "presetId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Preset ID inválido")
		return
	}
	if err := s.store.DeleteCameraPreset(r.Context(), camID, presetID); errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Preset não encontrado")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao remover preset")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) syncCameraToMedia(ctx context.Context, cam db.Camera, plainPass string) {
	var cloud *db.CloudAccount
	var creds *media.CloudCredentials
	if cam.CloudAccountID != nil {
		acc, err := s.store.GetCloudAccountByID(ctx, *cam.CloudAccountID)
		if err == nil {
			cloud = acc
			if dec, derr := s.cipher.Decrypt(acc.CredentialsEnc); derr == nil && dec != "" {
				var parsed media.CloudCredentials
				if jerr := json.Unmarshal([]byte(dec), &parsed); jerr == nil {
					creds = &parsed
				}
			}
		}
	}
	if err := s.go2rtc.SyncCamera(ctx, cam, plainPass, cloud, creds); err != nil {
		log.Printf("go2rtc sync error for %s: %v", cam.Slug, err)
	}
}

func buildCameraModel(req cameraPayload, slug, passEnc string, defaultEnabled bool) db.Camera {
	brand := strings.TrimSpace(strings.ToLower(req.Brand))
	if brand == "" {
		brand = "generic"
	}
	streamProto := strings.TrimSpace(strings.ToLower(req.StreamProtocol))
	if streamProto == "" {
		streamProto = "rtsp"
	}
	ctrlProto := strings.TrimSpace(strings.ToLower(req.ControlProtocol))
	if ctrlProto == "" {
		ctrlProto = "none"
	}
	port := req.Port
	if port <= 0 {
		if streamProto == "dvrip" {
			port = 34567
		} else {
			port = 554
		}
	}
	ctrlPort := req.ControlPort
	if ctrlPort <= 0 {
		switch ctrlProto {
		case "dvrip":
			ctrlPort = 34567
		case "onvif":
			ctrlPort = 80
		}
	}
	caps := db.Capabilities{
		PTZ:     ctrlProto == "dvrip" || ctrlProto == "onvif",
		Presets: ctrlProto == "dvrip" || ctrlProto == "onvif",
		HDSD:    streamProto != "tuya",
	}
	if req.Capabilities != nil {
		caps = *req.Capabilities
	}
	enabled := defaultEnabled
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	return db.Camera{
		LocationID:      req.LocationID,
		Name:            req.Name,
		Slug:            slug,
		Brand:           brand,
		StreamProtocol:  streamProto,
		ControlProtocol: ctrlProto,
		Host:            strings.TrimSpace(req.Host),
		Port:            port,
		ControlPort:     ctrlPort,
		Username:        strings.TrimSpace(req.Username),
		PasswordEnc:     passEnc,
		MainStreamURI:   strings.TrimSpace(req.MainStreamURI),
		SubStreamURI:    strings.TrimSpace(req.SubStreamURI),
		Channel:         req.Channel,
		CloudAccountID:  req.CloudAccountID,
		CloudDeviceID:   strings.TrimSpace(req.CloudDeviceID),
		Capabilities:    caps,
		Status:          "unknown",
		Enabled:         enabled,
		SortOrder:       req.SortOrder,
	}
}
