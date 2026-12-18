package api

import (
	"context"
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
)

type nvrPayload struct {
	LocationID       *int64  `json:"locationId"`
	Name             string  `json:"name"`
	Slug             string  `json:"slug"`
	Brand            string  `json:"brand"`
	Protocol         string  `json:"protocol"`
	Host             string  `json:"host"`
	Port             int     `json:"port"`
	ControlPort      int     `json:"controlPort"`
	Username         string  `json:"username"`
	Password         *string `json:"password"`
	ChannelCount     int     `json:"channelCount"`
	Enabled          *bool   `json:"enabled"`
	AutoSyncChannels bool    `json:"autoSyncChannels"`
}

type nvrChannelProbeDTO struct {
	Index           int    `json:"index"`
	Number          int    `json:"number"`
	Name            string `json:"name"`
	Connected       *bool  `json:"connected,omitempty"`
	AlreadyImported bool   `json:"alreadyImported"`
	CameraID        *int64 `json:"cameraId,omitempty"`
}

type nvrSyncChannelInput struct {
	Index   int    `json:"index"`
	Name    string `json:"name"`
	PTZ     *bool  `json:"ptz"`
	Enabled *bool  `json:"enabled"`
}

func (s *Server) handleListNVRs(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListNVRs(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar NVRs")
		return
	}
	claims := getClaims(r.Context())
	if claims.Role != "admin" {
		allCams, cerr := s.store.ListCameras(r.Context())
		if cerr != nil {
			writeError(w, http.StatusInternalServerError, "Erro ao verificar permissões de NVR")
			return
		}
		allowedNVRs := make(map[int64]bool)
		for _, c := range allCams {
			if c.NVRID == nil {
				continue
			}
			canView, _, permErr := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, c.ID)
			if permErr == nil && canView {
				allowedNVRs[*c.NVRID] = true
			}
		}
		filtered := make([]db.NVR, 0, len(items))
		for _, n := range items {
			if allowedNVRs[n.ID] {
				filtered = append(filtered, n)
			}
		}
		items = filtered
	}
	writeJSON(w, http.StatusOK, map[string]any{"nvrs": items})
}

func (s *Server) handleGetNVR(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	nvr, err := s.store.GetNVRByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NVR não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar NVR")
		return
	}

	cams, err := s.store.ListCamerasByNVR(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar canais do NVR")
		return
	}

	claims := getClaims(r.Context())
	if claims.Role != "admin" {
		filtered := make([]db.Camera, 0, len(cams))
		for _, c := range cams {
			canView, _, permErr := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, c.ID)
			if permErr == nil && canView {
				filtered = append(filtered, c)
			}
		}
		if len(filtered) == 0 {
			writeError(w, http.StatusForbidden, "Sem permissão para este NVR")
			return
		}
		cams = filtered
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"nvr":     nvr,
		"cameras": cams,
	})
}

func (s *Server) handleCreateNVR(w http.ResponseWriter, r *http.Request) {
	var req nvrPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Host = strings.TrimSpace(req.Host)
	if req.Name == "" || req.Host == "" {
		writeError(w, http.StatusBadRequest, "Nome e IP/Host do NVR são obrigatórios")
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
		writeError(w, http.StatusInternalServerError, "Erro ao criptografar senha do NVR")
		return
	}

	nvrInput := buildNVRModel(req, slug, passEnc, true)
	created, err := s.store.CreateNVR(r.Context(), nvrInput)
	if err != nil {
		log.Printf("create nvr error: %v", err)
		writeError(w, http.StatusBadRequest, "Erro ao cadastrar NVR")
		return
	}

	claims := getClaims(r.Context())
	s.store.InsertAuditLog(r.Context(), &claims.UserID, nil, "nvr.create", map[string]any{"name": created.Name, "host": created.Host}, clientIP(r))

	var imported []db.Camera
	syncErrMsg := ""
	if req.AutoSyncChannels {
		probeCtx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()

		probeInfo, channels, perr := s.probeNVRInternal(probeCtx, *created, plainPass)
		if perr != nil {
			syncErrMsg = perr.Error()
		} else {
			if probeInfo != nil {
				_ = s.store.UpdateNVRStatusAndInfo(r.Context(), created.ID, "online", probeInfo.ChannelCount, deviceInfoFromProbe(probeInfo), timePtr(time.Now()))
				if refreshed, rerr := s.store.GetNVRByID(r.Context(), created.ID); rerr == nil {
					created = refreshed
				}
			}

			// If the NVR reports per-channel connection status, import connected channels first;
			// if none report explicit status, import all detected channels.
			hasAnyConnectedFlag := false
			hasConnected := false
			for _, ch := range channels {
				if ch.Connected != nil {
					hasAnyConnectedFlag = true
					if *ch.Connected {
						hasConnected = true
					}
				}
			}

			inputs := make([]nvrSyncChannelInput, 0, len(channels))
			for _, ch := range channels {
				if hasAnyConnectedFlag && hasConnected && (ch.Connected == nil || !*ch.Connected) {
					continue
				}
				inputs = append(inputs, nvrSyncChannelInput{
					Index: ch.Index,
					Name:  ch.Name,
				})
			}

			if len(inputs) > 0 {
				cams, serr := s.syncNVRChannelsInternal(r.Context(), *created, plainPass, inputs)
				if serr != nil {
					syncErrMsg = serr.Error()
				} else {
					imported = cams
					if refreshed, rerr := s.store.GetNVRByID(r.Context(), created.ID); rerr == nil {
						created = refreshed
					}
				}
			}
		}
	}

	if imported == nil {
		imported = []db.Camera{}
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"nvr":       created,
		"cameras":   imported,
		"syncError": syncErrMsg,
	})
}

func (s *Server) handleUpdateNVR(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	existing, err := s.store.GetNVRByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NVR não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar NVR")
		return
	}

	var req nvrPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Host = strings.TrimSpace(req.Host)
	if req.Name == "" || req.Host == "" {
		writeError(w, http.StatusBadRequest, "Nome e IP/Host são obrigatórios")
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

	nvrInput := buildNVRModel(req, slug, passEnc, existing.Enabled)
	updated, err := s.store.UpdateNVR(r.Context(), id, nvrInput)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Erro ao atualizar NVR")
		return
	}

	if err := s.store.PropagateNVRConnectionToCameras(r.Context(), *updated); err != nil {
		log.Printf("nvr propagate connection error (%d): %v", updated.ID, err)
	}

	if cams, cerr := s.store.ListCamerasByNVR(r.Context(), updated.ID); cerr == nil {
		for _, cam := range cams {
			s.syncCameraToMedia(r.Context(), cam, plainPass)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"nvr": updated})
}

func (s *Server) handleDeleteNVR(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	existing, err := s.store.GetNVRByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NVR não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar NVR")
		return
	}

	cams, _ := s.store.ListCamerasByNVR(r.Context(), id)
	for _, cam := range cams {
		_ = s.go2rtc.RemoveCamera(r.Context(), cam.Slug)
	}

	if err := s.store.DeleteNVR(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao remover NVR")
		return
	}

	claims := getClaims(r.Context())
	s.store.InsertAuditLog(r.Context(), &claims.UserID, nil, "nvr.delete", map[string]any{"name": existing.Name}, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleProbeNVR(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	nvr, err := s.store.GetNVRByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NVR não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar NVR")
		return
	}

	plainPass, _ := s.cipher.Decrypt(nvr.PasswordEnc)
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	probeInfo, channels, perr := s.probeNVRInternal(ctx, *nvr, plainPass)
	if perr != nil {
		_ = s.store.UpdateNVRStatusAndInfo(r.Context(), nvr.ID, "offline", 0, nil, nil)
		writeError(w, http.StatusBadGateway, perr.Error())
		return
	}

	var devInfo map[string]any
	chCount := nvr.ChannelCount
	if probeInfo != nil {
		devInfo = deviceInfoFromProbe(probeInfo)
		chCount = probeInfo.ChannelCount
	}
	_ = s.store.UpdateNVRStatusAndInfo(r.Context(), nvr.ID, "online", chCount, devInfo, timePtr(time.Now()))

	updated, _ := s.store.GetNVRByID(r.Context(), nvr.ID)
	if updated == nil {
		updated = nvr
	}

	existingCams, _ := s.store.ListCamerasByNVR(r.Context(), nvr.ID)
	chToCam := make(map[int]db.Camera, len(existingCams))
	for _, c := range existingCams {
		chToCam[c.Channel] = c
	}

	dtoList := make([]nvrChannelProbeDTO, 0, len(channels))
	for _, ch := range channels {
		dto := nvrChannelProbeDTO{
			Index:     ch.Index,
			Number:    ch.Number,
			Name:      ch.Name,
			Connected: ch.Connected,
		}
		if existingCam, ok := chToCam[ch.Index]; ok {
			camID := existingCam.ID
			dto.AlreadyImported = true
			dto.CameraID = &camID
			dto.Name = existingCam.Name
		}
		dtoList = append(dtoList, dto)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"nvr":      updated,
		"probe":    probeInfo,
		"channels": dtoList,
	})
}

func (s *Server) handleSyncNVRChannels(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	nvr, err := s.store.GetNVRByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NVR não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar NVR")
		return
	}

	var req struct {
		Channels []nvrSyncChannelInput `json:"channels"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if len(req.Channels) == 0 {
		writeError(w, http.StatusBadRequest, "Selecione ao menos um canal para sincronizar")
		return
	}

	plainPass, _ := s.cipher.Decrypt(nvr.PasswordEnc)
	cams, serr := s.syncNVRChannelsInternal(r.Context(), *nvr, plainPass, req.Channels)
	if serr != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Erro ao sincronizar canais: %v", serr))
		return
	}

	claims := getClaims(r.Context())
	s.store.InsertAuditLog(r.Context(), &claims.UserID, nil, "nvr.sync_channels", map[string]any{"nvrId": nvr.ID, "count": len(cams)}, clientIP(r))

	writeJSON(w, http.StatusOK, map[string]any{
		"cameras":     cams,
		"syncedCount": len(cams),
	})
}

func (s *Server) probeNVRInternal(ctx context.Context, nvr db.NVR, plainPass string) (*dvrip.NVRProbeInfo, []dvrip.NVRChannelInfo, error) {
	if nvr.Protocol == "dvrip" {
		port := nvr.ControlPort
		if port <= 0 {
			port = nvr.Port
		}
		if port <= 0 {
			port = 34567
		}
		info, err := dvrip.ProbeNVR(ctx, nvr.Host, port, nvr.Username, plainPass)
		if err != nil {
			return nil, nil, fmt.Errorf("falha ao consultar NVR DVRIP (%s:%d): %w", nvr.Host, port, err)
		}
		return info, info.Channels, nil
	}

	port := nvr.Port
	if port <= 0 {
		port = 554
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(nvr.Host, strconv.Itoa(port)), 3*time.Second)
	if err != nil {
		return nil, nil, fmt.Errorf("porta %d inacessível no NVR %s: %w", port, nvr.Host, err)
	}
	_ = conn.Close()

	channels := dvrip.BuildNVRChannels(nvr.ChannelCount, nil, nil)
	return nil, channels, nil
}

func (s *Server) syncNVRChannelsInternal(ctx context.Context, nvr db.NVR, plainPass string, inputs []nvrSyncChannelInput) ([]db.Camera, error) {
	synced := make([]db.Camera, 0, len(inputs))

	for _, ch := range inputs {
		if ch.Index < 0 || ch.Index >= 64 {
			continue
		}
		chName := strings.TrimSpace(ch.Name)
		if chName == "" {
			chName = fmt.Sprintf("%s - Canal %d", nvr.Name, ch.Index+1)
		}

		existing, err := s.store.GetCameraByNVRChannel(ctx, nvr.ID, ch.Index)
		if err == nil && existing != nil {
			existing.LocationID = nvr.LocationID
			existing.Name = chName
			existing.Host = nvr.Host
			existing.Port = nvr.Port
			existing.ControlPort = nvr.ControlPort
			existing.Username = nvr.Username
			existing.PasswordEnc = nvr.PasswordEnc
			if ch.PTZ != nil {
				existing.Capabilities.PTZ = *ch.PTZ
				existing.Capabilities.Presets = *ch.PTZ && (existing.ControlProtocol == "dvrip" || existing.ControlProtocol == "onvif")
			}
			if ch.Enabled != nil {
				existing.Enabled = *ch.Enabled
			}
			updated, uerr := s.store.UpdateCamera(ctx, existing.ID, *existing)
			if uerr != nil {
				return nil, uerr
			}
			s.syncCameraToMedia(ctx, *updated, plainPass)
			synced = append(synced, *updated)
			continue
		}

		streamProto, ctrlProto, mainURI, subURI := buildNVRChannelURIs(nvr, ch.Index)
		ptz := ctrlProto == "dvrip" || ctrlProto == "onvif"
		if ch.PTZ != nil {
			ptz = *ch.PTZ
		}
		enabled := true
		if ch.Enabled != nil {
			enabled = *ch.Enabled
		}

		slug := fmt.Sprintf("%s-ch%d-%d", nvr.Slug, ch.Index+1, time.Now().Unix()%1000)
		camModel := db.Camera{
			LocationID:      nvr.LocationID,
			NVRID:           &nvr.ID,
			Name:            chName,
			Slug:            slug,
			Brand:           nvr.Brand,
			StreamProtocol:  streamProto,
			ControlProtocol: ctrlProto,
			Host:            nvr.Host,
			Port:            nvr.Port,
			ControlPort:     nvr.ControlPort,
			Username:        nvr.Username,
			PasswordEnc:     nvr.PasswordEnc,
			MainStreamURI:   mainURI,
			SubStreamURI:    subURI,
			Channel:         ch.Index,
			Capabilities: db.Capabilities{
				PTZ:         ptz,
				TwoWayAudio: streamProto == "dvrip",
				Presets:     ptz && (ctrlProto == "dvrip" || ctrlProto == "onvif"),
				HDSD:        true,
			},
			Status:    nvr.Status,
			Enabled:   enabled,
			SortOrder: ch.Index,
		}
		created, cerr := s.store.CreateCamera(ctx, camModel)
		if cerr != nil {
			return nil, cerr
		}
		s.syncCameraToMedia(ctx, *created, plainPass)
		synced = append(synced, *created)
	}

	return synced, nil
}

func buildNVRChannelURIs(nvr db.NVR, channelIndex int) (streamProto, ctrlProto, mainURI, subURI string) {
	switch {
	case nvr.Protocol == "dvrip":
		return "dvrip", "dvrip", "", ""
	case nvr.Brand == "intelbras":
		port := nvr.Port
		if port <= 0 {
			port = 554
		}
		chOne := channelIndex + 1
		mainURI = fmt.Sprintf("rtsp://%s:%d/cam/realmonitor?channel=%d&subtype=0", nvr.Host, port, chOne)
		subURI = fmt.Sprintf("rtsp://%s:%d/cam/realmonitor?channel=%d&subtype=1", nvr.Host, port, chOne)
		return "rtsp", "onvif", mainURI, subURI
	default:
		port := nvr.Port
		if port <= 0 {
			port = 554
		}
		chOne := channelIndex + 1
		mainURI = fmt.Sprintf("rtsp://%s:%d/ch%d/0", nvr.Host, port, chOne)
		subURI = fmt.Sprintf("rtsp://%s:%d/ch%d/1", nvr.Host, port, chOne)
		return "rtsp", "onvif", mainURI, subURI
	}
}

func buildNVRModel(req nvrPayload, slug, passEnc string, defaultEnabled bool) db.NVR {
	brand := strings.TrimSpace(strings.ToLower(req.Brand))
	if brand == "" {
		brand = "icsee"
	}
	proto := strings.TrimSpace(strings.ToLower(req.Protocol))
	if proto == "" {
		if brand == "icsee" {
			proto = "dvrip"
		} else {
			proto = "rtsp"
		}
	}
	port := req.Port
	if port <= 0 {
		if proto == "dvrip" {
			port = 34567
		} else {
			port = 554
		}
	}
	ctrlPort := req.ControlPort
	if ctrlPort <= 0 {
		if proto == "dvrip" {
			ctrlPort = 34567
		} else {
			ctrlPort = 80
		}
	}
	username := strings.TrimSpace(req.Username)
	if username == "" {
		username = "admin"
	}
	chCount := req.ChannelCount
	if chCount <= 0 {
		chCount = 4
	}
	if chCount > 64 {
		chCount = 64
	}
	enabled := defaultEnabled
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	return db.NVR{
		LocationID:   req.LocationID,
		Name:         req.Name,
		Slug:         slug,
		Brand:        brand,
		Protocol:     proto,
		Host:         req.Host,
		Port:         port,
		ControlPort:  ctrlPort,
		Username:     username,
		PasswordEnc:  passEnc,
		ChannelCount: chCount,
		DeviceInfo:   map[string]any{},
		Status:       "unknown",
		Enabled:      enabled,
	}
}

func deviceInfoFromProbe(info *dvrip.NVRProbeInfo) map[string]any {
	if info == nil {
		return map[string]any{}
	}
	return map[string]any{
		"deviceType": info.DeviceType,
		"hardware":   info.Hardware,
		"firmware":   info.Firmware,
		"serialNo":   info.SerialNo,
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}
