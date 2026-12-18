package api

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 64 * 1024,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		if err != nil {
			return false
		}
		return strings.EqualFold(u.Host, r.Host)
	},
}

func streamNameForQuality(slug, quality string) string {
	if strings.EqualFold(quality, "main") || strings.EqualFold(quality, "hd") {
		return slug + "_main"
	}
	return slug + "_sub"
}

func (s *Server) handleStreamWS(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, _, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, id)
	if err != nil || !canView {
		writeError(w, http.StatusForbidden, "Sem permissão para visualizar câmera")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), id)
	if err != nil || !cam.Enabled {
		writeError(w, http.StatusNotFound, "Câmera indisponível")
		return
	}

	streamName := streamNameForQuality(cam.Slug, r.URL.Query().Get("quality"))
	upstreamURL := fmt.Sprintf("%s/api/ws?src=%s", s.go2rtc.WSBaseURL(), url.QueryEscape(streamName))

	upstreamConn, _, err := websocket.DefaultDialer.DialContext(r.Context(), upstreamURL, nil)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Falha ao conectar ao gateway de mídia")
		return
	}
	defer upstreamConn.Close()

	clientConn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer clientConn.Close()

	errCh := make(chan error, 2)

	// Client -> go2rtc
	go func() {
		for {
			msgType, payload, rerr := clientConn.ReadMessage()
			if rerr != nil {
				errCh <- rerr
				return
			}
			if werr := upstreamConn.WriteMessage(msgType, payload); werr != nil {
				errCh <- werr
				return
			}
		}
	}()

	// go2rtc -> Client
	go func() {
		for {
			msgType, payload, rerr := upstreamConn.ReadMessage()
			if rerr != nil {
				errCh <- rerr
				return
			}
			if werr := clientConn.WriteMessage(msgType, payload); werr != nil {
				errCh <- werr
				return
			}
		}
	}()

	<-errCh
	_ = upstreamConn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
	_ = clientConn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
}

func (s *Server) handleStreamHLS(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, _, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, id)
	if err != nil || !canView {
		writeError(w, http.StatusForbidden, "Sem permissão")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), id)
	if err != nil || !cam.Enabled {
		writeError(w, http.StatusNotFound, "Câmera indisponível")
		return
	}

	streamName := streamNameForQuality(cam.Slug, r.URL.Query().Get("quality"))
	upstreamURL := fmt.Sprintf("%s/api/stream.m3u8?src=%s", s.go2rtc.BaseURL(), url.QueryEscape(streamName))

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, upstreamURL, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	resp, err := s.proxyHTTP.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Gateway de mídia indisponível")
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		writeError(w, http.StatusBadGateway, "Erro ao ler playlist HLS")
		return
	}
	if resp.StatusCode >= 400 {
		writeError(w, resp.StatusCode, "HLS indisponível para este stream")
		return
	}

	// Rewrite relative segment/playlist references to stay inside authenticated /api/cameras/{id}/hls-segment
	tokenQuery := ""
	if qTok := strings.TrimSpace(r.URL.Query().Get("token")); qTok != "" {
		tokenQuery = "&token=" + url.QueryEscape(qTok)
	}
	lines := strings.Split(string(body), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
			lines[i] = fmt.Sprintf("/api/cameras/%d/hls-segment?target=%s%s", id, url.QueryEscape(trimmed), tokenQuery)
		}
	}

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(strings.Join(lines, "\n")))
}

func (s *Server) handleStreamMP4(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, _, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, id)
	if err != nil || !canView {
		writeError(w, http.StatusForbidden, "Sem permissão")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), id)
	if err != nil || !cam.Enabled {
		writeError(w, http.StatusNotFound, "Câmera indisponível")
		return
	}

	streamName := streamNameForQuality(cam.Slug, r.URL.Query().Get("quality"))
	upstreamURL := fmt.Sprintf("%s/api/stream.mp4?src=%s&mp4=all", s.go2rtc.BaseURL(), url.QueryEscape(streamName))

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, upstreamURL, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	streamClient := &http.Client{Timeout: 0}
	resp, err := streamClient.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Gateway de mídia indisponível")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		writeError(w, resp.StatusCode, "Stream MP4 indisponível")
		return
	}

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	flusher, canFlush := w.(http.Flusher)
	buf := make([]byte, 32*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			if canFlush {
				flusher.Flush()
			}
		}
		if rerr != nil {
			return
		}
	}
}

var (
	hlsPathPattern = regexp.MustCompile(`^/?(?:api/)?hls/[A-Za-z0-9_.-]+\.(?:m3u8|mp4|m4s|ts)$`)
	hlsIDPattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

func validateHLSTarget(target string) (string, error) {
	if target == "" || len(target) > 512 {
		return "", fmt.Errorf("alvo HLS inválido")
	}
	if strings.ContainsAny(target, "\\\r\n\t ") || strings.Contains(target, "..") || strings.Contains(target, "://") {
		return "", fmt.Errorf("alvo HLS inválido")
	}
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil {
		return "", fmt.Errorf("alvo HLS inválido")
	}
	if !hlsPathPattern.MatchString(u.Path) {
		return "", fmt.Errorf("caminho HLS não permitido")
	}
	q := u.Query()
	for k := range q {
		if k != "id" {
			return "", fmt.Errorf("parâmetro HLS não permitido")
		}
	}
	cleanPath := strings.TrimPrefix(strings.TrimPrefix(u.Path, "/"), "api/")
	out := "/api/" + cleanPath
	if idVal := q.Get("id"); idVal != "" {
		if !hlsIDPattern.MatchString(idVal) {
			return "", fmt.Errorf("identificador HLS inválido")
		}
		out += "?id=" + url.QueryEscape(idVal)
	}
	return out, nil
}

func (s *Server) handleStreamHLSSegment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, _, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, id)
	if err != nil || !canView {
		writeError(w, http.StatusForbidden, "Sem permissão")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), id)
	if err != nil || !cam.Enabled {
		writeError(w, http.StatusNotFound, "Câmera indisponível")
		return
	}
	validatedPath, verr := validateHLSTarget(strings.TrimSpace(r.URL.Query().Get("target")))
	if verr != nil {
		writeError(w, http.StatusBadRequest, verr.Error())
		return
	}
	upstreamURL := s.go2rtc.BaseURL() + validatedPath

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, upstreamURL, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	resp, err := s.proxyHTTP.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Erro ao buscar segmento HLS")
		return
	}
	defer resp.Body.Close()

	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	canView, _, err := s.store.CheckUserCameraPermission(r.Context(), claims.UserID, claims.Role, id)
	if err != nil || !canView {
		writeError(w, http.StatusForbidden, "Sem permissão")
		return
	}
	cam, err := s.store.GetCameraByID(r.Context(), id)
	if err != nil || !cam.Enabled {
		writeError(w, http.StatusNotFound, "Câmera indisponível")
		return
	}

	streamName := streamNameForQuality(cam.Slug, r.URL.Query().Get("quality"))
	upstreamURL := fmt.Sprintf("%s/api/frame.jpeg?src=%s", s.go2rtc.BaseURL(), url.QueryEscape(streamName))

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, upstreamURL, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	resp, err := s.proxyHTTP.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Falha ao capturar snapshot")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		writeError(w, http.StatusBadGateway, "Não foi possível gerar snapshot da câmera")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s.jpg"`, cam.Slug))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, resp.Body)
}
