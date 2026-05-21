package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	authpkg "equipment-booking/internal/auth"
	"equipment-booking/internal/dto"
	"equipment-booking/internal/models"
	"equipment-booking/internal/service"
)

type AuthService interface {
	Register(ctx context.Context, input dto.RegisterRequest) (service.AuthResult, error)
	Login(ctx context.Context, input dto.LoginRequest) (service.AuthResult, error)
	Logout(ctx context.Context, token string) error
}

type SessionCookies interface {
	CookieName() string
	Cookie(token string, expiresAt time.Time) *http.Cookie
	ClearCookie() *http.Cookie
}

type AuthHandler struct {
	authService AuthService
	sessions    SessionCookies
	renderer    *Renderer
}

func NewAuthHandler(authService AuthService, sessions SessionCookies, renderer *Renderer) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		sessions:    sessions,
		renderer:    renderer,
	}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	h.renderer.Render(w, r, "login.html", PageData{Title: "Вход"})
}

func (h *AuthHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	h.renderer.Render(w, r, "register.html", PageData{Title: "Регистрация"})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input dto.RegisterRequest
	if err := readRequest(r, &input); err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/register")
		return
	}

	result, err := h.authService.Register(r.Context(), input)
	if err != nil {
		writeAuthError(w, r, err, "/register")
		return
	}

	http.SetCookie(w, h.sessions.Cookie(result.Token, result.Session.ExpiresAt))
	writeAuthSuccess(w, r, result.User, http.StatusCreated)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input dto.LoginRequest
	if err := readRequest(r, &input); err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/login")
		return
	}

	result, err := h.authService.Login(r.Context(), input)
	if err != nil {
		writeAuthError(w, r, err, "/login")
		return
	}

	http.SetCookie(w, h.sessions.Cookie(result.Token, result.Session.ExpiresAt))
	writeAuthSuccess(w, r, result.User, http.StatusOK)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(h.sessions.CookieName())
	if err == nil {
		if err := h.authService.Logout(r.Context(), cookie.Value); err != nil {
			writeErrorOrFlash(w, r, http.StatusInternalServerError, "logout failed", "/")
			return
		}
	}

	http.SetCookie(w, h.sessions.ClearCookie())
	if wantsJSON(r) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	redirectWithFlash(w, r, "/", "success", "Вы вышли из аккаунта.")
}

func readRequest(r *http.Request, dst any) error {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return json.NewDecoder(r.Body).Decode(dst)
	}

	if err := r.ParseForm(); err != nil {
		return err
	}

	switch value := dst.(type) {
	case *dto.RegisterRequest:
		value.Name = r.FormValue("name")
		value.Email = r.FormValue("email")
		value.Password = r.FormValue("password")
	case *dto.LoginRequest:
		value.Email = r.FormValue("email")
		value.Password = r.FormValue("password")
	}

	return nil
}

func writeAuthSuccess(w http.ResponseWriter, r *http.Request, user models.User, status int) {
	if wantsJSON(r) {
		writeJSON(w, status, map[string]any{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		})
		return
	}

	message := "Готово."
	if status == http.StatusCreated {
		message = "Аккаунт создан, вы вошли в систему."
	} else {
		message = "Вы вошли в систему."
	}
	redirectWithFlash(w, r, "/", "success", message)
}

func writeAuthError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrNameRequired),
		errors.Is(err, service.ErrEmailRequired),
		errors.Is(err, service.ErrInvalidEmail),
		errors.Is(err, service.ErrPasswordRequired),
		errors.Is(err, authpkg.ErrPasswordTooShort):
		writeErrorOrFlash(w, r, http.StatusBadRequest, err.Error(), fallback)
	case errors.Is(err, service.ErrEmailAlreadyExists):
		writeErrorOrFlash(w, r, http.StatusConflict, err.Error(), fallback)
	case errors.Is(err, service.ErrInvalidCredentials):
		writeErrorOrFlash(w, r, http.StatusUnauthorized, err.Error(), fallback)
	default:
		writeErrorOrFlash(w, r, http.StatusInternalServerError, "internal server error", fallback)
	}
}

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json") ||
		strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
