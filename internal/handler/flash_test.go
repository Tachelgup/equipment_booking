package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteErrorOrFlashRedirectsFormWithFlashCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.Header.Set("Referer", "/login")
	rec := httptest.NewRecorder()

	writeErrorOrFlash(rec, req, http.StatusBadRequest, "invalid credentials", "/")

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, res.StatusCode)
	}
	if location := res.Header.Get("Location"); location != "/login" {
		t.Fatalf("expected redirect to referer, got %q", location)
	}

	var flashCookie *http.Cookie
	for _, cookie := range res.Cookies() {
		if cookie.Name == flashCookieName {
			flashCookie = cookie
			break
		}
	}
	if flashCookie == nil {
		t.Fatal("expected flash cookie")
	}
	if flashCookie.Value == "" {
		t.Fatal("expected non-empty flash cookie value")
	}
}

func TestWriteErrorOrFlashWritesJSONError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()

	writeErrorOrFlash(rec, req, http.StatusUnauthorized, "invalid credentials", "/login")

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, res.StatusCode)
	}
	if location := res.Header.Get("Location"); location != "" {
		t.Fatalf("expected no redirect, got %q", location)
	}
	if body := rec.Body.String(); !strings.Contains(body, "invalid credentials") {
		t.Fatalf("expected error body, got %q", body)
	}
}

func TestWriteErrorOrFlashWritesGETError(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/equipment/0", nil)
	rec := httptest.NewRecorder()

	writeErrorOrFlash(rec, req, http.StatusNotFound, "not found", "/equipment")

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, res.StatusCode)
	}
	if location := res.Header.Get("Location"); location != "" {
		t.Fatalf("expected no redirect, got %q", location)
	}
}
