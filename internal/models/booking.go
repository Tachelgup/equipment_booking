package models

import "time"

type BookingStatus string

const (
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusCompleted BookingStatus = "completed"
)

type Booking struct {
	ID                       int64
	UserID                   int64
	UserName                 string
	UserEmail                string
	EquipmentID              int64
	EquipmentName            string
	EquipmentInventoryNumber string
	StartTime                time.Time
	EndTime                  time.Time
	Status                   BookingStatus
	CreatedAt                time.Time
	UpdatedAt                time.Time
	CancelledAt              *time.Time
}

func (s BookingStatus) IsValid() bool {
	switch s {
	case BookingStatusActive, BookingStatusCancelled, BookingStatusCompleted:
		return true
	default:
		return false
	}
}

func (s BookingStatus) CanBeCancelled() bool {
	return s == BookingStatusActive
}
