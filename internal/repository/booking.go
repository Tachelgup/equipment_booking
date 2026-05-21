package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"equipment-booking/internal/models"
)

type BookingFilter struct {
	UserID      *int64
	EquipmentID *int64
	Status      *models.BookingStatus
	From        *time.Time
	To          *time.Time
	Limit       int
	Offset      int
}

type BookingRepository struct {
	db DBTX
}

func NewBookingRepository(db DBTX) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, booking *models.Booking) error {
	const query = `
		INSERT INTO bookings (user_id, equipment_id, start_time, end_time, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, equipment_id, start_time, end_time, status, created_at, updated_at, cancelled_at
	`

	created, err := scanBooking(r.db.QueryRow(
		ctx,
		query,
		booking.UserID,
		booking.EquipmentID,
		booking.StartTime,
		booking.EndTime,
		booking.Status,
	))
	if err != nil {
		return err
	}

	*booking = created
	return nil
}

func (r *BookingRepository) GetByID(ctx context.Context, id int64) (models.Booking, error) {
	const query = `
		SELECT id, user_id, equipment_id, start_time, end_time, status, created_at, updated_at, cancelled_at
		FROM bookings
		WHERE id = $1
	`

	return scanBooking(r.db.QueryRow(ctx, query, id))
}

func (r *BookingRepository) ListByUser(ctx context.Context, userID int64, filter BookingFilter) ([]models.Booking, error) {
	filter.UserID = &userID
	return r.ListAll(ctx, filter)
}

func (r *BookingRepository) ListAll(ctx context.Context, filter BookingFilter) ([]models.Booking, error) {
	query := strings.Builder{}
	query.WriteString(`
		SELECT
			b.id,
			b.user_id,
			b.equipment_id,
			b.start_time,
			b.end_time,
			b.status,
			b.created_at,
			b.updated_at,
			b.cancelled_at,
			u.name,
			u.email,
			e.name,
			e.inventory_number
		FROM bookings b
		JOIN users u ON u.id = b.user_id
		JOIN equipment e ON e.id = b.equipment_id
		WHERE 1 = 1
	`)

	args := make([]any, 0)
	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		query.WriteString(fmt.Sprintf(" AND b.user_id = $%d", len(args)))
	}
	if filter.EquipmentID != nil {
		args = append(args, *filter.EquipmentID)
		query.WriteString(fmt.Sprintf(" AND b.equipment_id = $%d", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		query.WriteString(fmt.Sprintf(" AND b.status = $%d", len(args)))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		query.WriteString(fmt.Sprintf(" AND b.start_time >= $%d", len(args)))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		query.WriteString(fmt.Sprintf(" AND b.end_time <= $%d", len(args)))
	}

	query.WriteString(" ORDER BY b.start_time DESC, b.id DESC")
	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		query.WriteString(fmt.Sprintf(" LIMIT $%d", len(args)))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		query.WriteString(fmt.Sprintf(" OFFSET $%d", len(args)))
	}

	rows, err := r.db.Query(ctx, query.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := make([]models.Booking, 0)
	for rows.Next() {
		booking, err := scanBookingWithDetails(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bookings, nil
}

func (r *BookingRepository) Cancel(ctx context.Context, id int64, cancelledAt time.Time) (models.Booking, error) {
	const query = `
		UPDATE bookings
		SET status = $2,
			cancelled_at = $3,
			updated_at = now()
		WHERE id = $1
			AND status = $4
		RETURNING id, user_id, equipment_id, start_time, end_time, status, created_at, updated_at, cancelled_at
	`

	return scanBooking(r.db.QueryRow(
		ctx,
		query,
		id,
		models.BookingStatusCancelled,
		cancelledAt,
		models.BookingStatusActive,
	))
}

func (r *BookingRepository) FindOverlap(ctx context.Context, equipmentID int64, startTime, endTime time.Time) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM bookings
			WHERE equipment_id = $1
				AND status = $2
				AND start_time < $4
				AND end_time > $3
		)
	`

	var exists bool
	err := r.db.QueryRow(
		ctx,
		query,
		equipmentID,
		models.BookingStatusActive,
		startTime,
		endTime,
	).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func scanBooking(row scanner) (models.Booking, error) {
	var booking models.Booking
	var cancelledAt sql.NullTime

	err := row.Scan(
		&booking.ID,
		&booking.UserID,
		&booking.EquipmentID,
		&booking.StartTime,
		&booking.EndTime,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
		&cancelledAt,
	)
	if err != nil {
		return models.Booking{}, mapError(err)
	}

	if cancelledAt.Valid {
		booking.CancelledAt = &cancelledAt.Time
	}

	return booking, nil
}

func scanBookingWithDetails(row scanner) (models.Booking, error) {
	var booking models.Booking
	var cancelledAt sql.NullTime

	err := row.Scan(
		&booking.ID,
		&booking.UserID,
		&booking.EquipmentID,
		&booking.StartTime,
		&booking.EndTime,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
		&cancelledAt,
		&booking.UserName,
		&booking.UserEmail,
		&booking.EquipmentName,
		&booking.EquipmentInventoryNumber,
	)
	if err != nil {
		return models.Booking{}, mapError(err)
	}

	if cancelledAt.Valid {
		booking.CancelledAt = &cancelledAt.Time
	}

	return booking, nil
}
