package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"equipment-booking/internal/models"
	"equipment-booking/internal/repository"
)

const (
	DefaultSessionCookieName = "equipment_booking_session"
	DefaultSessionTTL        = 7 * 24 * time.Hour
)

var ErrInvalidSession = errors.New("invalid session")

type SessionStore interface {
	Create(ctx context.Context, session *models.Session) error
	GetByTokenHash(ctx context.Context, tokenHash string) (models.Session, error)
	DeleteByTokenHash(ctx context.Context, tokenHash string) error
	DeleteExpired(ctx context.Context, now time.Time) error
}

type SessionManager struct {
	store      SessionStore
	secret     []byte
	cookieName string
	ttl        time.Duration
}

func NewSessionManager(store SessionStore, secret string) *SessionManager {
	return &SessionManager{
		store:      store,
		secret:     []byte(secret),
		cookieName: DefaultSessionCookieName,
		ttl:        DefaultSessionTTL,
	}
}

func (m *SessionManager) CookieName() string {
	return m.cookieName
}

func (m *SessionManager) Create(ctx context.Context, userID int64) (string, models.Session, error) {
	token, err := newToken()
	if err != nil {
		return "", models.Session{}, err
	}

	session := models.Session{
		UserID:    userID,
		TokenHash: m.hashToken(token),
		ExpiresAt: time.Now().Add(m.ttl),
	}

	if err := m.store.Create(ctx, &session); err != nil {
		return "", models.Session{}, err
	}

	return token, session, nil
}

func (m *SessionManager) Validate(ctx context.Context, token string) (models.Session, error) {
	if token == "" {
		return models.Session{}, ErrInvalidSession
	}

	session, err := m.store.GetByTokenHash(ctx, m.hashToken(token))
	if errors.Is(err, repository.ErrNotFound) {
		return models.Session{}, ErrInvalidSession
	}
	if err != nil {
		return models.Session{}, err
	}

	if !session.ExpiresAt.After(time.Now()) {
		_ = m.store.DeleteByTokenHash(ctx, session.TokenHash)
		return models.Session{}, ErrInvalidSession
	}

	return session, nil
}

func (m *SessionManager) Destroy(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return m.store.DeleteByTokenHash(ctx, m.hashToken(token))
}

func (m *SessionManager) DeleteExpired(ctx context.Context) error {
	return m.store.DeleteExpired(ctx, time.Now())
}

func (m *SessionManager) Cookie(token string, expiresAt time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     m.cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
	}
}

func (m *SessionManager) ClearCookie() *http.Cookie {
	return &http.Cookie{
		Name:     m.cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	}
}

func (m *SessionManager) hashToken(token string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(token))
	return hex.EncodeToString(mac.Sum(nil))
}

func newToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}
