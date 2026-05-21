package service

import (
	"context"
	"errors"
	"time"

	"equipment-booking/internal/dto"
	"equipment-booking/internal/models"
	"equipment-booking/internal/repository"

	"github.com/jackc/pgx/v5"
)

var (
	ErrBookingEquipmentRequired = errors.New("equipment is required")
	ErrBookingStartRequired     = errors.New("start time is required")
	ErrBookingEndRequired       = errors.New("end time is required")
	ErrInvalidBookingDateTime   = errors.New("booking datetime is invalid")
	ErrInvalidBookingStatus     = errors.New("booking status is invalid")
	ErrInvalidBookingTimeRange  = errors.New("start time must be before end time")
	ErrBookingInPast            = errors.New("booking cannot be in the past")
	ErrEquipmentUnavailable     = errors.New("equipment is unavailable for booking")
	ErrBookingOverlap           = errors.New("equipment is already booked for this time")
	ErrBookingAccessDenied      = errors.New("booking access denied")
	ErrBookingNotActive         = errors.New("booking is not active")
)

type BookingDB interface {
	repository.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type BookingService struct {
	db  BookingDB
	now func() time.Time
}

func NewBookingService(db BookingDB) *BookingService {
	return &BookingService{
		db:  db,
		now: time.Now,
	}
}

func (s *BookingService) Create(ctx context.Context, userID int64, input dto.BookingRequest) (models.Booking, error) {
	startTime, endTime, err := parseBookingTimes(input)
	if err != nil {
		return models.Booking{}, err
	}
	if input.EquipmentID <= 0 {
		return models.Booking{}, ErrBookingEquipmentRequired
	}
	if startTime.Before(s.now()) {
		return models.Booking{}, ErrBookingInPast
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return models.Booking{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := lockEquipmentSchedule(ctx, tx, input.EquipmentID); err != nil {
		return models.Booking{}, err
	}

	equipmentRepo := repository.NewEquipmentRepository(tx)
	bookingRepo := repository.NewBookingRepository(tx)

	equipment, err := equipmentRepo.GetByID(ctx, input.EquipmentID)
	if err != nil {
		return models.Booking{}, err
	}
	if !equipment.Status.CanBeBooked() {
		return models.Booking{}, ErrEquipmentUnavailable
	}

	hasOverlap, err := bookingRepo.FindOverlap(ctx, input.EquipmentID, startTime, endTime)
	if err != nil {
		return models.Booking{}, err
	}
	if hasOverlap {
		return models.Booking{}, ErrBookingOverlap
	}

	booking := models.Booking{
		UserID:      userID,
		EquipmentID: input.EquipmentID,
		StartTime:   startTime,
		EndTime:     endTime,
		Status:      models.BookingStatusActive,
	}
	if err := bookingRepo.Create(ctx, &booking); err != nil {
		return models.Booking{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.Booking{}, err
	}
	return booking, nil
}

func (s *BookingService) ListByUser(ctx context.Context, userID int64, filter repository.BookingFilter) ([]models.Booking, error) {
	filter = normalizeBookingFilter(filter)
	return repository.NewBookingRepository(s.db).ListByUser(ctx, userID, filter)
}

func (s *BookingService) ListAll(ctx context.Context, filter repository.BookingFilter) ([]models.Booking, error) {
	filter = normalizeBookingFilter(filter)
	return repository.NewBookingRepository(s.db).ListAll(ctx, filter)
}

func (s *BookingService) GetByID(ctx context.Context, id int64, actor models.User) (models.Booking, error) {
	booking, err := repository.NewBookingRepository(s.db).GetByID(ctx, id)
	if err != nil {
		return models.Booking{}, err
	}
	if actor.Role != models.RoleAdmin && booking.UserID != actor.ID {
		return models.Booking{}, ErrBookingAccessDenied
	}
	return booking, nil
}

func (s *BookingService) Cancel(ctx context.Context, id int64, actor models.User) (models.Booking, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return models.Booking{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	bookingRepo := repository.NewBookingRepository(tx)
	booking, err := bookingRepo.GetByID(ctx, id)
	if err != nil {
		return models.Booking{}, err
	}
	if actor.Role != models.RoleAdmin && booking.UserID != actor.ID {
		return models.Booking{}, ErrBookingAccessDenied
	}
	if !booking.Status.CanBeCancelled() {
		return models.Booking{}, ErrBookingNotActive
	}

	cancelled, err := bookingRepo.Cancel(ctx, id, s.now())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return models.Booking{}, ErrBookingNotActive
		}
		return models.Booking{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.Booking{}, err
	}
	return cancelled, nil
}

func parseBookingTimes(input dto.BookingRequest) (time.Time, time.Time, error) {
	if input.StartTime == "" {
		return time.Time{}, time.Time{}, ErrBookingStartRequired
	}
	if input.EndTime == "" {
		return time.Time{}, time.Time{}, ErrBookingEndRequired
	}

	startTime, err := parseDateTime(input.StartTime)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidBookingDateTime
	}
	endTime, err := parseDateTime(input.EndTime)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidBookingDateTime
	}
	if !startTime.Before(endTime) {
		return time.Time{}, time.Time{}, ErrInvalidBookingTimeRange
	}

	return startTime, endTime, nil
}

func parseDateTime(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02 15:04",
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

func normalizeBookingFilter(filter repository.BookingFilter) repository.BookingFilter {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return filter
}

func lockEquipmentSchedule(ctx context.Context, tx pgx.Tx, equipmentID int64) error {
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", equipmentID)
	return err
}
