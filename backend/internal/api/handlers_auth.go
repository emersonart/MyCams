package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/mycams/mycams/internal/auth"
	"github.com/mycams/mycams/internal/db"
)

type setupRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	TOTPCode string `json:"totpCode"`
}

func (s *Server) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	count, err := s.store.CountUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao verificar status inicial")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"needsSetup": count == 0})
}

func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	var req setupRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	req.Username = strings.TrimSpace(strings.ToLower(req.Username))
	req.DisplayName = strings.TrimSpace(req.DisplayName)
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

	s.setupMu.Lock()
	defer s.setupMu.Unlock()

	count, err := s.store.CountUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao verificar usuários")
		return
	}
	if count > 0 {
		writeError(w, http.StatusConflict, "Setup inicial já foi concluído")
		return
	}

	user, err := s.store.CreateUser(r.Context(), req.Username, req.DisplayName, hash, "admin")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao criar usuário administrador")
		return
	}

	token, err := s.sessions.SignToken(user.ID, user.Username, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao criar sessão")
		return
	}
	s.sessions.SetSessionCookie(w, r, token)
	s.store.InsertAuditLog(r.Context(), &user.ID, nil, "auth.setup", map[string]any{"username": user.Username}, clientIP(r))

	writeJSON(w, http.StatusCreated, map[string]any{"user": user, "token": token})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if !s.loginLimiter.Allow("ip:" + ip) {
		writeError(w, http.StatusTooManyRequests, "Muitas tentativas de login. Aguarde alguns minutos.")
		return
	}

	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	username := strings.TrimSpace(strings.ToLower(req.Username))
	if username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "Informe usuário e senha")
		return
	}
	if !s.loginLimiter.Allow("user:" + username) {
		writeError(w, http.StatusTooManyRequests, "Muitas tentativas de login para este usuário. Aguarde alguns minutos.")
		return
	}

	user, err := s.store.GetUserByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "Credenciais inválidas")
			return
		}
		writeError(w, http.StatusInternalServerError, "Erro ao autenticar")
		return
	}

	if !auth.VerifyPassword(req.Password, user.PasswordHash) {
		s.store.InsertAuditLog(r.Context(), &user.ID, nil, "auth.login_failed", map[string]any{"username": username}, ip)
		writeError(w, http.StatusUnauthorized, "Credenciais inválidas")
		return
	}

	if user.TOTPEnabled {
		if strings.TrimSpace(req.TOTPCode) == "" {
			writeJSON(w, http.StatusOK, map[string]any{"requiresTotp": true})
			return
		}
		secret, derr := s.cipher.Decrypt(user.TOTPSecretEnc)
		if derr != nil || !auth.VerifyTOTP(secret, req.TOTPCode, time.Now()) {
			s.store.InsertAuditLog(r.Context(), &user.ID, nil, "auth.totp_failed", map[string]any{"username": username}, ip)
			writeError(w, http.StatusUnauthorized, "Código 2FA inválido")
			return
		}
	}

	s.loginLimiter.Reset("ip:" + ip)
	s.loginLimiter.Reset("user:" + username)
	token, err := s.sessions.SignToken(user.ID, user.Username, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao gerar sessão")
		return
	}
	s.sessions.SetSessionCookie(w, r, token)
	s.store.InsertAuditLog(r.Context(), &user.ID, nil, "auth.login", map[string]any{"username": user.Username}, ip)

	writeJSON(w, http.StatusOK, map[string]any{"user": user, "token": token})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.sessions.ClearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	user, err := s.store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Usuário não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if len(req.NewPassword) < 8 {
		writeError(w, http.StatusBadRequest, "A nova senha deve ter ao menos 8 caracteres")
		return
	}
	user, err := s.store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Usuário não encontrado")
		return
	}
	if !auth.VerifyPassword(req.CurrentPassword, user.PasswordHash) {
		writeError(w, http.StatusUnauthorized, "Senha atual incorreta")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao gerar hash da nova senha")
		return
	}
	if err := s.store.UpdateUserPassword(r.Context(), user.ID, hash); err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao atualizar senha")
		return
	}
	s.store.InsertAuditLog(r.Context(), &user.ID, nil, "auth.password_change", nil, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleTOTPSetup(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	user, err := s.store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Usuário não encontrado")
		return
	}
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao gerar chave 2FA")
		return
	}
	encSecret, err := s.cipher.Encrypt(secret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao criptografar chave 2FA")
		return
	}
	if err := s.store.UpdateUserTOTP(r.Context(), user.ID, encSecret, false); err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao salvar chave 2FA")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"secret":     secret,
		"otpauthUrl": auth.BuildOTPAuthURL("MyCams", user.Username, secret),
	})
}

func (s *Server) handleTOTPEnable(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	user, err := s.store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Usuário não encontrado")
		return
	}
	if user.TOTPSecretEnc == "" {
		writeError(w, http.StatusBadRequest, "Inicie a configuração do 2FA primeiro")
		return
	}
	secret, err := s.cipher.Decrypt(user.TOTPSecretEnc)
	if err != nil || !auth.VerifyTOTP(secret, req.Code, time.Now()) {
		writeError(w, http.StatusBadRequest, "Código 2FA inválido")
		return
	}
	if err := s.store.UpdateUserTOTP(r.Context(), user.ID, user.TOTPSecretEnc, true); err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao ativar 2FA")
		return
	}
	s.store.InsertAuditLog(r.Context(), &user.ID, nil, "auth.2fa_enabled", nil, clientIP(r))
	updated, _ := s.store.GetUserByID(r.Context(), user.ID)
	writeJSON(w, http.StatusOK, map[string]any{"user": updated})
}

func (s *Server) handleTOTPDisable(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r.Context())
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	user, err := s.store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Usuário não encontrado")
		return
	}
	if !auth.VerifyPassword(req.Password, user.PasswordHash) {
		writeError(w, http.StatusUnauthorized, "Senha incorreta")
		return
	}
	if err := s.store.UpdateUserTOTP(r.Context(), user.ID, "", false); err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao desativar 2FA")
		return
	}
	s.store.InsertAuditLog(r.Context(), &user.ID, nil, "auth.2fa_disabled", nil, clientIP(r))
	updated, _ := s.store.GetUserByID(r.Context(), user.ID)
	writeJSON(w, http.StatusOK, map[string]any{"user": updated})
}
