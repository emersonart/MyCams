package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mycams/mycams/internal/auth"
	"github.com/mycams/mycams/internal/db"
)

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar usuários")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
		Role        string `json:"role"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Username = strings.TrimSpace(strings.ToLower(req.Username))
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	req.Role = strings.TrimSpace(strings.ToLower(req.Role))
	if req.Role == "" {
		req.Role = "viewer"
	}
	if req.Role != "admin" && req.Role != "viewer" {
		writeError(w, http.StatusBadRequest, "Perfil inválido (use admin ou viewer)")
		return
	}
	if len(req.Username) < 3 {
		writeError(w, http.StatusBadRequest, "Usuário deve ter ao menos 3 caracteres")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "Senha deve ter ao menos 8 caracteres")
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = req.Username
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao gerar hash da senha")
		return
	}
	user, err := s.store.CreateUser(r.Context(), req.Username, req.DisplayName, hash, req.Role)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Não foi possível criar usuário (nome já existe)")
		return
	}

	claims := getClaims(r.Context())
	s.store.InsertAuditLog(r.Context(), &claims.UserID, nil, "user.create", map[string]any{"username": user.Username, "role": user.Role}, clientIP(r))
	writeJSON(w, http.StatusCreated, map[string]any{"user": user})
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	claims := getClaims(r.Context())
	if claims.UserID == id {
		writeError(w, http.StatusBadRequest, "Você não pode remover sua própria conta")
		return
	}
	target, err := s.store.GetUserByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Usuário não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao buscar usuário")
		return
	}
	if target.Role == "admin" {
		admins, _ := s.store.CountAdmins(r.Context())
		if admins <= 1 {
			writeError(w, http.StatusBadRequest, "Não é possível remover o último administrador")
			return
		}
	}

	if err := s.store.DeleteUser(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao remover usuário")
		return
	}
	s.store.InsertAuditLog(r.Context(), &claims.UserID, nil, "user.delete", map[string]any{"username": target.Username}, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGetUserPermissions(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	perms, err := s.store.ListUserCameraPermissions(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar permissões")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"permissions": perms})
}

func (s *Server) handleSetUserPermissions(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	var req struct {
		Permissions []db.UserCameraPermission `json:"permissions"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if err := s.store.ReplaceUserCameraPermissions(r.Context(), id, req.Permissions); err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao salvar permissões")
		return
	}
	perms, _ := s.store.ListUserCameraPermissions(r.Context(), id)
	writeJSON(w, http.StatusOK, map[string]any{"permissions": perms})
}

func (s *Server) handleListLayouts(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	layouts, err := s.store.ListLayoutsByUser(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar mosaicos")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"layouts": layouts})
}

func (s *Server) handleCreateLayout(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	var req struct {
		Name       string         `json:"name"`
		GridConfig map[string]any `json:"gridConfig"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Nome do mosaico é obrigatório")
		return
	}
	layout, err := s.store.CreateLayout(r.Context(), claims.UserID, req.Name, req.GridConfig)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao salvar mosaico")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"layout": layout})
}

func (s *Server) handleDeleteLayout(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	if err := s.store.DeleteLayout(r.Context(), claims.UserID, id); errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Mosaico não encontrado")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao remover mosaico")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
