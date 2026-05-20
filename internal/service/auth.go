package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"equipment-booking/internal/auth"
	"equipment-booking/internal/dto"
	"equipment-booking/internal/models"
	"equipment-booking/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
)

const uniqueViolationCode = "23505"

var (
	ErrNameRequired       = errors.New("name is required")
	ErrEmailRequired      = errors.New("email is required")
	ErrInvalidEmail       = errors.New("email is invalid")
	ErrPasswordRequired   = errors.New("password is required")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type AuthUserStore interface {
	Create(ctx context.Context, user *models.User) error
	GetByEmail(ctx context.Context, email string) (models.User, error)
}

type AuthSessionManager interface {
	Create(ctx context.Context, userID int64) (string, models.Session, error)
	Destroy(ctx context.Context, token string) error
}

type AuthResult struct {
	User    models.User
	Token   string
	Session models.Session
}

type AuthService struct {
	users    AuthUserStore
	sessions AuthSessionManager
}

func NewAuthService(users AuthUserStore, sessions AuthSessionManager) *AuthService {
	return &AuthService{
		users:    users,
		sessions: sessions,
	}
}

func (s *AuthService) Register(ctx context.Context, input dto.RegisterRequest) (AuthResult, error) {
	name := strings.TrimSpace(input.Name)
	email := normalizeEmail(input.Email)
	password := input.Password

	if name == "" {
		return AuthResult{}, ErrNameRequired
	}
	if email == "" {
		return AuthResult{}, ErrEmailRequired
	}
	if !isValidEmail(email) {
		return AuthResult{}, ErrInvalidEmail
	}
	if password == "" {
		return AuthResult{}, ErrPasswordRequired
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return AuthResult{}, err
	}

	user := models.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         models.RoleUser,
	}

	if err := s.users.Create(ctx, &user); err != nil {
		if isUniqueViolation(err) {
			return AuthResult{}, ErrEmailAlreadyExists
		}
		return AuthResult{}, err
	}

	token, session, err := s.sessions.Create(ctx, user.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:    user,
		Token:   token,
		Session: session,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, input dto.LoginRequest) (AuthResult, error) {
	email := normalizeEmail(input.Email)
	if email == "" {
		return AuthResult{}, ErrEmailRequired
	}
	if input.Password == "" {
		return AuthResult{}, ErrPasswordRequired
	}

	user, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return AuthResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return AuthResult{}, err
	}

	if !auth.ComparePassword(user.PasswordHash, input.Password) {
		return AuthResult{}, ErrInvalidCredentials
	}

	token, session, err := s.sessions.Create(ctx, user.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:    user,
		Token:   token,
		Session: session,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.sessions.Destroy(ctx, token)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}
