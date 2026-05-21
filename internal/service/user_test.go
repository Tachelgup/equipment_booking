package service

import (
	"context"
	"errors"
	"testing"

	"equipment-booking/internal/dto"
	"equipment-booking/internal/models"
)

type userStoreStub struct {
	updatedID   int64
	updatedRole models.UserRole
}

func (s *userStoreStub) List(ctx context.Context) ([]models.User, error) {
	return nil, nil
}

func (s *userStoreStub) UpdateRole(ctx context.Context, id int64, role models.UserRole) (models.User, error) {
	s.updatedID = id
	s.updatedRole = role
	return models.User{
		ID:   id,
		Role: role,
	}, nil
}

func TestUserServiceUpdateRole(t *testing.T) {
	store := &userStoreStub{}
	service := NewUserService(store)
	actor := models.User{ID: 1, Role: models.RoleAdmin}

	user, err := service.UpdateRole(context.Background(), actor, 2, dto.UserRoleRequest{Role: " admin "})
	if err != nil {
		t.Fatal(err)
	}

	if user.ID != 2 || user.Role != models.RoleAdmin {
		t.Fatalf("unexpected user: %+v", user)
	}
	if store.updatedID != 2 || store.updatedRole != models.RoleAdmin {
		t.Fatalf("unexpected update: id=%d role=%s", store.updatedID, store.updatedRole)
	}
}

func TestUserServiceUpdateRoleRejectsInvalidRole(t *testing.T) {
	service := NewUserService(&userStoreStub{})
	actor := models.User{ID: 1, Role: models.RoleAdmin}

	_, err := service.UpdateRole(context.Background(), actor, 2, dto.UserRoleRequest{Role: "owner"})
	if !errors.Is(err, ErrInvalidUserRole) {
		t.Fatalf("expected ErrInvalidUserRole, got %v", err)
	}
}

func TestUserServiceUpdateRoleRejectsOwnRoleChange(t *testing.T) {
	service := NewUserService(&userStoreStub{})
	actor := models.User{ID: 1, Role: models.RoleAdmin}

	_, err := service.UpdateRole(context.Background(), actor, 1, dto.UserRoleRequest{Role: "user"})
	if !errors.Is(err, ErrCannotChangeOwnRole) {
		t.Fatalf("expected ErrCannotChangeOwnRole, got %v", err)
	}
}
