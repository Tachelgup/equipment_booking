package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"equipment-booking/internal/dto"
	appmiddleware "equipment-booking/internal/middleware"
	"equipment-booking/internal/models"
	"equipment-booking/internal/repository"
	"equipment-booking/internal/service"
)

type UserManager interface {
	List(ctx context.Context) ([]models.User, error)
	UpdateRole(ctx context.Context, actor models.User, id int64, input dto.UserRoleRequest) (models.User, error)
}

type UserHandler struct {
	users    UserManager
	renderer *Renderer
}

type UserResponse struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Email     string          `json:"email"`
	Role      models.UserRole `json:"role"`
	CreatedAt time.Time       `json:"created_at"`
}

func NewUserHandler(users UserManager, renderer *Renderer) *UserHandler {
	return &UserHandler{
		users:    users,
		renderer: renderer,
	}
}

func (h *UserHandler) Profile(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.CurrentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if wantsJSON(r) {
		writeJSON(w, http.StatusOK, publicUser(user))
		return
	}

	h.renderer.Render(w, r, "profile.html", PageData{
		Title: "Профиль",
		Data:  user,
	})
}

func (h *UserHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.List(r.Context())
	if err != nil {
		http.Error(w, "failed to list users", http.StatusInternalServerError)
		return
	}

	if wantsJSON(r) {
		writeJSON(w, http.StatusOK, publicUsers(users))
		return
	}

	h.renderer.Render(w, r, "admin_users.html", PageData{
		Title: "Пользователи",
		Data:  publicUsers(users),
	})
}

func (h *UserHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := appmiddleware.CurrentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := pathID(r, "id")
	if err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid id", "/admin/users")
		return
	}

	var input dto.UserRoleRequest
	if err := readJSONOrForm(r, &input); err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/admin/users")
		return
	}

	user, err := h.users.UpdateRole(r.Context(), actor, id, input)
	if err != nil {
		writeUserError(w, r, err)
		return
	}

	if wantsJSON(r) {
		writeJSON(w, http.StatusOK, publicUser(user))
		return
	}
	redirectWithFlash(w, r, "/admin/users", "success", "Роль пользователя обновлена.")
}

func publicUsers(users []models.User) []UserResponse {
	result := make([]UserResponse, 0, len(users))
	for _, user := range users {
		result = append(result, publicUser(user))
	}
	return result
}

func publicUser(user models.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}
}

func writeUserError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidUserRole):
		writeErrorOrFlash(w, r, http.StatusBadRequest, err.Error(), "/admin/users")
	case errors.Is(err, service.ErrCannotChangeOwnRole):
		writeErrorOrFlash(w, r, http.StatusForbidden, err.Error(), "/admin/users")
	case errors.Is(err, repository.ErrNotFound):
		writeErrorOrFlash(w, r, http.StatusNotFound, "not found", "/admin/users")
	default:
		writeErrorOrFlash(w, r, http.StatusInternalServerError, "internal server error", "/admin/users")
	}
}
