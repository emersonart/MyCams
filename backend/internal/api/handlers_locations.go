package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mycams/mycams/internal/db"
)

type locationPayload struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Notes     string `json:"notes"`
	SortOrder int    `json:"sortOrder"`
}

func (s *Server) handleListLocations(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListLocations(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao listar locais")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"locations": items})
}

func (s *Server) handleCreateLocation(w http.ResponseWriter, r *http.Request) {
	var req locationPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Nome do local é obrigatório")
		return
	}
	if req.Type == "" {
		req.Type = "local"
	}
	loc, err := s.store.CreateLocation(r.Context(), db.Location{
		Name:      req.Name,
		Slug:      slugify(req.Name),
		Type:      req.Type,
		Notes:     strings.TrimSpace(req.Notes),
		SortOrder: req.SortOrder,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "Não foi possível criar o local (nome ou slug duplicado)")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"location": loc})
}

func (s *Server) handleUpdateLocation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	var req locationPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Nome do local é obrigatório")
		return
	}
	if req.Type == "" {
		req.Type = "local"
	}
	loc, err := s.store.UpdateLocation(r.Context(), id, db.Location{
		Name:      req.Name,
		Slug:      slugify(req.Name),
		Type:      req.Type,
		Notes:     strings.TrimSpace(req.Notes),
		SortOrder: req.SortOrder,
	})
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Local não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "Erro ao atualizar local")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"location": loc})
}

func (s *Server) handleDeleteLocation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	if err := s.store.DeleteLocation(r.Context(), id); errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Local não encontrado")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao remover local")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
