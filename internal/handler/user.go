package handler

import (
	"context"
	"net/http"
	"time"

	appmiddleware "equipment-booking/internal/middleware"
	"equipment-booking/internal/models"
)

type UserStore interface {
	appmiddleware.UserGetter
	List(ctx context.Context) ([]models.User, error)
}

type UserHandler struct {
	users    UserStore
	renderer *Renderer
}

type UserResponse struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Email     string          `json:"email"`
	Role      models.UserRole `json:"role"`
	CreatedAt time.Time       `json:"created_at"`
}

func NewUserHandler(users UserStore, renderer *Renderer) *UserHandler {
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
