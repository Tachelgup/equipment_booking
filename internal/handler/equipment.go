package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"equipment-booking/internal/dto"
	"equipment-booking/internal/models"
	"equipment-booking/internal/repository"
	"equipment-booking/internal/service"

	"github.com/go-chi/chi/v5"
)

type CategoryService interface {
	Create(ctx context.Context, input dto.CategoryRequest) (models.EquipmentCategory, error)
	Update(ctx context.Context, id int64, input dto.CategoryRequest) (models.EquipmentCategory, error)
	List(ctx context.Context) ([]models.EquipmentCategory, error)
}

type EquipmentService interface {
	Create(ctx context.Context, input dto.EquipmentRequest) (models.Equipment, error)
	Update(ctx context.Context, id int64, input dto.EquipmentRequest) (models.Equipment, error)
	GetByID(ctx context.Context, id int64) (models.Equipment, error)
	List(ctx context.Context, filter repository.EquipmentFilter) ([]models.Equipment, error)
	ChangeStatus(ctx context.Context, id int64, status models.EquipmentStatus) (models.Equipment, error)
	SoftDelete(ctx context.Context, id int64) (models.Equipment, error)
}

type CategoryHandler struct {
	categories CategoryService
}

func NewCategoryHandler(categories CategoryService) *CategoryHandler {
	return &CategoryHandler{categories: categories}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categories.List(r.Context())
	if err != nil {
		http.Error(w, "failed to list categories", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, categories)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input dto.CategoryRequest
	if err := readJSONOrForm(r, &input); err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/admin/equipment")
		return
	}

	category, err := h.categories.Create(r.Context(), input)
	if err != nil {
		writeEquipmentError(w, r, err, "/admin/equipment")
		return
	}
	if !wantsJSON(r) {
		redirectWithFlash(w, r, "/admin/equipment", "success", "Категория создана.")
		return
	}
	writeJSON(w, http.StatusCreated, category)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid id", "/admin/equipment")
		return
	}

	var input dto.CategoryRequest
	if err := readJSONOrForm(r, &input); err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/admin/equipment")
		return
	}

	category, err := h.categories.Update(r.Context(), id, input)
	if err != nil {
		writeEquipmentError(w, r, err, "/admin/equipment")
		return
	}
	if !wantsJSON(r) {
		redirectWithFlash(w, r, "/admin/equipment", "success", "Категория обновлена.")
		return
	}
	writeJSON(w, http.StatusOK, category)
}

type EquipmentHandler struct {
	equipment  EquipmentService
	categories CategoryService
	renderer   *Renderer
}

func NewEquipmentHandler(equipment EquipmentService, categories CategoryService, renderer *Renderer) *EquipmentHandler {
	return &EquipmentHandler{
		equipment:  equipment,
		categories: categories,
		renderer:   renderer,
	}
}

type AdminEquipmentPageData struct {
	Equipment  []models.Equipment
	Categories []models.EquipmentCategory
}

type EquipmentEditPageData struct {
	Equipment  models.Equipment
	Categories []models.EquipmentCategory
}

func (h *EquipmentHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := equipmentFilterFromQuery(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	equipmentList, err := h.equipment.List(r.Context(), filter)
	if err != nil {
		http.Error(w, "failed to list equipment", http.StatusInternalServerError)
		return
	}
	if !wantsJSON(r) {
		h.renderer.Render(w, r, "equipment_list.html", PageData{
			Title: "Каталог",
			Data:  equipmentList,
		})
		return
	}
	writeJSON(w, http.StatusOK, equipmentList)
}

func (h *EquipmentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	equipment, err := h.equipment.GetByID(r.Context(), id)
	if err != nil {
		writeEquipmentError(w, r, err, "")
		return
	}
	if !wantsJSON(r) {
		h.renderer.Render(w, r, "equipment_detail.html", PageData{
			Title: equipment.Name,
			Data:  equipment,
		})
		return
	}
	writeJSON(w, http.StatusOK, equipment)
}

func (h *EquipmentHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	filter, err := equipmentFilterFromQuery(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}
	filter.Limit = 100

	equipmentList, err := h.equipment.List(r.Context(), filter)
	if err != nil {
		http.Error(w, "failed to list equipment", http.StatusInternalServerError)
		return
	}

	categories, err := h.categories.List(r.Context())
	if err != nil {
		http.Error(w, "failed to list categories", http.StatusInternalServerError)
		return
	}

	if !wantsJSON(r) {
		h.renderer.Render(w, r, "admin_equipment.html", PageData{
			Title: "Управление оборудованием",
			Data: AdminEquipmentPageData{
				Equipment:  equipmentList,
				Categories: categories,
			},
		})
		return
	}
	writeJSON(w, http.StatusOK, equipmentList)
}

func (h *EquipmentHandler) EditPage(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	equipment, err := h.equipment.GetByID(r.Context(), id)
	if err != nil {
		writeEquipmentError(w, r, err, "")
		return
	}

	categories, err := h.categories.List(r.Context())
	if err != nil {
		http.Error(w, "failed to list categories", http.StatusInternalServerError)
		return
	}

	h.renderer.Render(w, r, "admin_equipment_edit.html", PageData{
		Title: equipment.Name,
		Data: EquipmentEditPageData{
			Equipment:  equipment,
			Categories: categories,
		},
	})
}

func (h *EquipmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input dto.EquipmentRequest
	if err := readJSONOrForm(r, &input); err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/admin/equipment")
		return
	}

	equipment, err := h.equipment.Create(r.Context(), input)
	if err != nil {
		writeEquipmentError(w, r, err, "/admin/equipment")
		return
	}
	if !wantsJSON(r) {
		redirectWithFlash(w, r, "/admin/equipment", "success", "Оборудование создано.")
		return
	}
	writeJSON(w, http.StatusCreated, equipment)
}

func (h *EquipmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid id", "/admin/equipment")
		return
	}

	var input dto.EquipmentRequest
	if err := readJSONOrForm(r, &input); err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/admin/equipment")
		return
	}

	equipment, err := h.equipment.Update(r.Context(), id, input)
	if err != nil {
		writeEquipmentError(w, r, err, "/admin/equipment")
		return
	}
	if !wantsJSON(r) {
		redirectWithFlash(w, r, "/admin/equipment", "success", "Оборудование обновлено.")
		return
	}
	writeJSON(w, http.StatusOK, equipment)
}

func (h *EquipmentHandler) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid id", "/admin/equipment")
		return
	}

	var input dto.EquipmentStatusRequest
	if err := readJSONOrForm(r, &input); err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/admin/equipment")
		return
	}

	equipment, err := h.equipment.ChangeStatus(r.Context(), id, models.EquipmentStatus(input.Status))
	if err != nil {
		writeEquipmentError(w, r, err, "/admin/equipment")
		return
	}
	if !wantsJSON(r) {
		redirectWithFlash(w, r, "/admin/equipment", "success", "Статус оборудования обновлен.")
		return
	}
	writeJSON(w, http.StatusOK, equipment)
}

func (h *EquipmentHandler) Deactivate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid id", "/admin/equipment")
		return
	}

	equipment, err := h.equipment.SoftDelete(r.Context(), id)
	if err != nil {
		writeEquipmentError(w, r, err, "/admin/equipment")
		return
	}
	if !wantsJSON(r) {
		redirectWithFlash(w, r, "/admin/equipment", "success", "Оборудование деактивировано.")
		return
	}
	writeJSON(w, http.StatusOK, equipment)
}

func readJSONOrForm(r *http.Request, dst any) error {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return json.NewDecoder(r.Body).Decode(dst)
	}

	if err := r.ParseForm(); err != nil {
		return err
	}

	switch value := dst.(type) {
	case *dto.CategoryRequest:
		value.Name = r.FormValue("name")
		value.Description = r.FormValue("description")
	case *dto.EquipmentRequest:
		value.Name = r.FormValue("name")
		value.Description = r.FormValue("description")
		value.InventoryNumber = r.FormValue("inventory_number")
		value.CategoryID = parseInt64OrZero(r.FormValue("category_id"))
		value.Status = r.FormValue("status")
	case *dto.EquipmentStatusRequest:
		value.Status = r.FormValue("status")
	case *dto.UserRoleRequest:
		value.Role = r.FormValue("role")
	}

	return nil
}

func equipmentFilterFromQuery(r *http.Request) (repository.EquipmentFilter, error) {
	query := r.URL.Query()

	filter := repository.EquipmentFilter{
		Search: query.Get("q"),
		Limit:  parseIntOrDefault(query.Get("limit"), 20),
		Offset: parseIntOrDefault(query.Get("offset"), 0),
	}

	if category := query.Get("category_id"); category != "" {
		categoryID, err := strconv.ParseInt(category, 10, 64)
		if err != nil || categoryID <= 0 {
			return repository.EquipmentFilter{}, errors.New("invalid category_id")
		}
		filter.CategoryID = &categoryID
	}

	if value := query.Get("status"); value != "" {
		status := models.EquipmentStatus(value)
		if !status.IsValid() {
			return repository.EquipmentFilter{}, service.ErrInvalidEquipmentStatus
		}
		filter.Status = &status
	}

	return filter, nil
}

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func parseInt64OrZero(value string) int64 {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return parsed
}

func parseIntOrDefault(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func writeEquipmentError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrCategoryNameRequired),
		errors.Is(err, service.ErrCategoryNotFound),
		errors.Is(err, service.ErrEquipmentNameRequired),
		errors.Is(err, service.ErrInventoryNumberRequired),
		errors.Is(err, service.ErrCategoryRequired),
		errors.Is(err, service.ErrInvalidEquipmentStatus):
		writeErrorOrFlash(w, r, http.StatusBadRequest, err.Error(), fallback)
	case errors.Is(err, service.ErrInventoryNumberAlreadyUsed):
		writeErrorOrFlash(w, r, http.StatusConflict, err.Error(), fallback)
	case errors.Is(err, service.ErrCategoryAlreadyExists):
		writeErrorOrFlash(w, r, http.StatusConflict, err.Error(), fallback)
	case errors.Is(err, repository.ErrNotFound):
		writeErrorOrFlash(w, r, http.StatusNotFound, "not found", fallback)
	default:
		writeErrorOrFlash(w, r, http.StatusInternalServerError, "internal server error", fallback)
	}
}
