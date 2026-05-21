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
	ListByUser(ctx context.Context, userID int64, filter repository.BookingFilter) ([]models.Booking, error)
	ListAll(ctx context.Context, filter repository.BookingFilter) ([]models.Booking, error)
	GetByID(ctx context.Context, id int64, actor models.User) (models.Booking, error)
	Cancel(ctx context.Context, id int64, actor models.User) (models.Booking, error)
}

const (
	defaultBookingPageSize = 10
	maxBookingPageSize     = 100
)

type BookingHandler struct {
	bookings BookingService
	renderer *Renderer
}

type MyBookingsPageData struct {
	Bookings   []models.Booking
	Pagination BookingPagination
}

type AdminBookingsPageData struct {
	Bookings   []models.Booking
	Filter     BookingFilterForm
	Pagination BookingPagination
}

type BookingFilterForm struct {
	UserID      string
	EquipmentID string
	Status      string
	From        string
	To          string
}

type BookingPagination struct {
	Page    int
	Limit   int
	HasPrev bool
	HasNext bool
	PrevURL string
	NextURL string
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
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid request", "/equipment")
		return
	}

	booking, err := h.bookings.Create(r.Context(), user.ID, input)
	if err != nil {
		writeBookingError(w, r, err, "/equipment")
		return
	}
	if !wantsJSON(r) {
		redirectWithFlash(w, r, "/my/bookings", "success", "Бронирование создано.")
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

	filter := repository.BookingFilter{}
	pagination := bookingPaginationFromQuery(r)
	if !wantsJSON(r) {
		applyBookingPagination(&filter, pagination)
	}

	bookings, err := h.bookings.ListByUser(r.Context(), user.ID, filter)
	if err != nil {
		http.Error(w, "failed to list bookings", http.StatusInternalServerError)
		return
	}
	if !wantsJSON(r) {
		bookings, pagination = finalizeBookingPagination(r, bookings, pagination)
		h.renderer.Render(w, r, "my_bookings.html", PageData{
			Title: "Мои брони",
			Data: MyBookingsPageData{
				Bookings:   bookings,
				Pagination: pagination,
			},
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
		writeBookingError(w, r, err, "")
		return
	}
	if !wantsJSON(r) {
		http.Redirect(w, r, "/my/bookings", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	h.cancel(w, r, "/my/bookings")
}

func (h *BookingHandler) AdminCancel(w http.ResponseWriter, r *http.Request) {
	h.cancel(w, r, "/admin/bookings")
}

func (h *BookingHandler) cancel(w http.ResponseWriter, r *http.Request, fallback string) {
	user, ok := appmiddleware.CurrentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := pathID(r, "id")
	if err != nil {
		writeErrorOrFlash(w, r, http.StatusBadRequest, "invalid id", fallback)
		return
	}

	booking, err := h.bookings.Cancel(r.Context(), id, user)
	if err != nil {
		writeBookingError(w, r, err, fallback)
		return
	}
	if !wantsJSON(r) {
		redirectBackWithFlash(w, r, fallback, "success", "Бронирование отменено.")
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

	pagination := bookingPaginationFromQuery(r)
	if !wantsJSON(r) {
		applyBookingPagination(&filter, pagination)
	}

	bookings, err := h.bookings.ListAll(r.Context(), filter)
	if err != nil {
		http.Error(w, "failed to list bookings", http.StatusInternalServerError)
		return
	}
	if !wantsJSON(r) {
		bookings, pagination = finalizeBookingPagination(r, bookings, pagination)
		h.renderer.Render(w, r, "admin_bookings.html", PageData{
			Title: "Все брони",
			Data: AdminBookingsPageData{
				Bookings:   bookings,
				Filter:     bookingFilterFormFromQuery(r),
				Pagination: pagination,
			},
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
		if isDateOnly(value) {
			to = to.Add(24 * time.Hour)
		}
		filter.To = &to
	}

	return filter, nil
}

func bookingFilterFormFromQuery(r *http.Request) BookingFilterForm {
	query := r.URL.Query()
	return BookingFilterForm{
		UserID:      query.Get("user_id"),
		EquipmentID: query.Get("equipment_id"),
		Status:      query.Get("status"),
		From:        query.Get("from"),
		To:          query.Get("to"),
	}
}

func bookingPaginationFromQuery(r *http.Request) BookingPagination {
	query := r.URL.Query()
	limit := parseIntOrDefault(query.Get("limit"), defaultBookingPageSize)
	if limit <= 0 {
		limit = defaultBookingPageSize
	}
	if limit > maxBookingPageSize {
		limit = maxBookingPageSize
	}

	page := parseIntOrDefault(query.Get("page"), 1)
	if page <= 0 {
		page = 1
	}

	return BookingPagination{
		Page:  page,
		Limit: limit,
	}
}

func applyBookingPagination(filter *repository.BookingFilter, pagination BookingPagination) {
	filter.Limit = pagination.Limit + 1
	filter.Offset = (pagination.Page - 1) * pagination.Limit
}

func finalizeBookingPagination(r *http.Request, bookings []models.Booking, pagination BookingPagination) ([]models.Booking, BookingPagination) {
	if len(bookings) > pagination.Limit {
		pagination.HasNext = true
		bookings = bookings[:pagination.Limit]
	}

	if pagination.Page > 1 {
		pagination.HasPrev = true
		pagination.PrevURL = bookingPageURL(r, pagination.Page-1, pagination.Limit)
	}
	if pagination.HasNext {
		pagination.NextURL = bookingPageURL(r, pagination.Page+1, pagination.Limit)
	}

	return bookings, pagination
}

func bookingPageURL(r *http.Request, page, limit int) string {
	query := r.URL.Query()
	query.Set("page", strconv.Itoa(page))
	query.Set("limit", strconv.Itoa(limit))
	query.Del("offset")
	return r.URL.Path + "?" + query.Encode()
}

func isDateOnly(value string) bool {
	_, err := time.Parse("2006-01-02", value)
	return err == nil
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

func writeBookingError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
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
		writeErrorOrFlash(w, r, http.StatusBadRequest, err.Error(), fallback)
	case errors.Is(err, service.ErrBookingOverlap):
		writeErrorOrFlash(w, r, http.StatusConflict, err.Error(), fallback)
	case errors.Is(err, service.ErrBookingAccessDenied):
		writeErrorOrFlash(w, r, http.StatusForbidden, err.Error(), fallback)
	case errors.Is(err, repository.ErrNotFound):
		writeErrorOrFlash(w, r, http.StatusNotFound, "not found", fallback)
	default:
		writeErrorOrFlash(w, r, http.StatusInternalServerError, "internal server error", fallback)
	}
}
