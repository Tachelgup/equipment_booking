package handler

import (
	"net/http"
	"net/url"
	"strings"
)

const flashCookieName = "equipment_booking_flash"

type FlashMessage struct {
	Level   string
	Message string
}

func setFlash(w http.ResponseWriter, level, message string) {
	http.SetCookie(w, &http.Cookie{
		Name:     flashCookieName,
		Value:    url.QueryEscape(level + "|" + message),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   60,
	})
}

func popFlash(w http.ResponseWriter, r *http.Request) *FlashMessage {
	cookie, err := r.Cookie(flashCookieName)
	if err != nil || cookie.Value == "" {
		return nil
	}

	http.SetCookie(w, &http.Cookie{
		Name:     flashCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	value, err := url.QueryUnescape(cookie.Value)
	if err != nil {
		return nil
	}

	level, message, ok := strings.Cut(value, "|")
	if !ok || level == "" || message == "" {
		return nil
	}

	return &FlashMessage{
		Level:   level,
		Message: message,
	}
}

func redirectWithFlash(w http.ResponseWriter, r *http.Request, target, level, message string) {
	setFlash(w, level, message)
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func redirectBackWithFlash(w http.ResponseWriter, r *http.Request, fallback, level, message string) {
	target := r.Header.Get("Referer")
	if target == "" {
		target = fallback
	}
	redirectWithFlash(w, r, target, level, message)
}

func writeErrorOrFlash(w http.ResponseWriter, r *http.Request, status int, message, fallback string) {
	if wantsJSON(r) || r.Method == http.MethodGet || fallback == "" {
		http.Error(w, message, status)
		return
	}
	redirectBackWithFlash(w, r, fallback, "danger", message)
}
