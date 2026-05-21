package service

import (
	"context"
	"errors"
	"strings"

	"equipment-booking/internal/dto"
	"equipment-booking/internal/models"
)

var (
	ErrInvalidUserRole     = errors.New("user role is invalid")
	ErrCannotChangeOwnRole = errors.New("cannot change your own role")
)

type UserStore interface {
	List(ctx context.Context) ([]models.User, error)
	UpdateRole(ctx context.Context, id int64, role models.UserRole) (models.User, error)
}

type UserService struct {
	users UserStore
}

func NewUserService(users UserStore) *UserService {
	return &UserService{users: users}
}

func (s *UserService) List(ctx context.Context) ([]models.User, error) {
	return s.users.List(ctx)
}

func (s *UserService) UpdateRole(ctx context.Context, actor models.User, id int64, input dto.UserRoleRequest) (models.User, error) {
	role := models.UserRole(strings.TrimSpace(input.Role))
	if !role.IsValid() {
		return models.User{}, ErrInvalidUserRole
	}
	if actor.ID == id {
		return models.User{}, ErrCannotChangeOwnRole
	}
	return s.users.UpdateRole(ctx, id, role)
}
