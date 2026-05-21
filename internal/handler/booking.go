package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"equipment-booking/internal/dto"
	appmiddleware "equipment-booking/internal/middleware"
	"equipment-booking/internal/models"
	"equipment-booking/internal/repository"
	"equipment-booking/internal/service"
)

type BookingService interface {
	Create(ctx context.Context, userID int64, input dto.BookingRequest) (models.Booking, error)
	ListByUser(ctx context.Context, userID int64) ([]models.Booking, error)
	ListAll(ctx context.Context, filter repository.BookingFilter) ([]models.Booking, error)
	GetByID(ctx context.Context, id int64, actor models.User) (models.Booking, error)
	Cancel(ctx context.Context, id int64, actor models.User) (models.Booking, error)
}

type BookingHandler struct {
	bookings BookingService
	renderer *Renderer
}

func NewBookingHandler(bookings BookingService, renderer *Renderer) *BookingHandler {
	return &BookingHandler{
		bookings: bookings,
		renderer: renderer,
	}
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.CurrentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var input dto.BookingRequest
	if err := readBookingRequest(r, &input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	booking, err := h.bookings.Create(r.Context(), user.ID, input)
	if err != nil {
		writeBookingError(w, err)
		return
	}
	if !wantsJSON(r) {
		http.Redirect(w, r, "/my/bookings", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusCreated, booking)
}

func (h *BookingHandler) MyBookings(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.CurrentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	bookings, err := h.bookings.ListByUser(r.Context(), user.ID)
	if err != nil {
		http.Error(w, "failed to list bookings", http.StatusInternalServerError)
		return
	}
	if !wantsJSON(r) {
		h.renderer.Render(w, r, "my_bookings.html", PageData{
			Title: "Мои брони",
			Data:  bookings,
		})
		return
	}
	writeJSON(w, http.StatusOK, bookings)
}

func (h *BookingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.CurrentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := pathID(r, "id")
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	booking, err := h.bookings.GetByID(r.Context(), id, user)
	if err != nil {
		writeBookingError(w, err)
		return
	}
	if !wantsJSON(r) {
		http.Redirect(w, r, "/my/bookings", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.CurrentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := pathID(r, "id")
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	booking, err := h.bookings.Cancel(r.Context(), id, user)
	if err != nil {
		writeBookingError(w, err)
		return
	}
	if !wantsJSON(r) {
		redirectBack(w, r, "/my/bookings")
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func (h *BookingHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	filter, err := bookingFilterFromQuery(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	bookings, err := h.bookings.ListAll(r.Context(), filter)
	if err != nil {
		http.Error(w, "failed to list bookings", http.StatusInternalServerError)
		return
	}
	if !wantsJSON(r) {
		h.renderer.Render(w, r, "admin_bookings.html", PageData{
			Title: "Все брони",
			Data:  bookings,
		})
		return
	}
	writeJSON(w, http.StatusOK, bookings)
}

func readBookingRequest(r *http.Request, input *dto.BookingRequest) error {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return json.NewDecoder(r.Body).Decode(input)
	}

	if err := r.ParseForm(); err != nil {
		return err
	}

	input.EquipmentID = parseInt64OrZero(r.FormValue("equipment_id"))
	input.StartTime = r.FormValue("start_time")
	input.EndTime = r.FormValue("end_time")
	return nil
}

func bookingFilterFromQuery(r *http.Request) (repository.BookingFilter, error) {
	query := r.URL.Query()
	filter := repository.BookingFilter{
		Limit:  parseIntOrDefault(query.Get("limit"), 20),
		Offset: parseIntOrDefault(query.Get("offset"), 0),
	}

	if value := query.Get("user_id"); value != "" {
		userID, err := strconv.ParseInt(value, 10, 64)
		if err != nil || userID <= 0 {
			return repository.BookingFilter{}, errors.New("invalid user_id")
		}
		filter.UserID = &userID
	}

	if value := query.Get("equipment_id"); value != "" {
		equipmentID, err := strconv.ParseInt(value, 10, 64)
		if err != nil || equipmentID <= 0 {
			return repository.BookingFilter{}, errors.New("invalid equipment_id")
		}
		filter.EquipmentID = &equipmentID
	}

	if value := query.Get("status"); value != "" {
		status := models.BookingStatus(value)
		if !status.IsValid() {
			return repository.BookingFilter{}, service.ErrInvalidBookingStatus
		}
		filter.Status = &status
	}

	if value := query.Get("from"); value != "" {
		from, err := parseQueryDateTime(value)
		if err != nil {
			return repository.BookingFilter{}, err
		}
		filter.From = &from
	}

	if value := query.Get("to"); value != "" {
		to, err := parseQueryDateTime(value)
		if err != nil {
			return repository.BookingFilter{}, err
		}
		filter.To = &to
	}

	return filter, nil
}

func parseQueryDateTime(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02",
	}

	var lastErr error
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}

func writeBookingError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrBookingEquipmentRequired),
		errors.Is(err, service.ErrBookingStartRequired),
		errors.Is(err, service.ErrBookingEndRequired),
		errors.Is(err, service.ErrInvalidBookingDateTime),
		errors.Is(err, service.ErrInvalidBookingStatus),
		errors.Is(err, service.ErrInvalidBookingTimeRange),
		errors.Is(err, service.ErrBookingInPast),
		errors.Is(err, service.ErrEquipmentUnavailable),
		errors.Is(err, service.ErrBookingNotActive):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, service.ErrBookingOverlap):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrBookingAccessDenied):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, repository.ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func redirectBack(w http.ResponseWriter, r *http.Request, fallback string) {
	target := r.Header.Get("Referer")
	if target == "" {
		target = fallback
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}
