package models

import "time"

type EquipmentStatus string

const (
	EquipmentStatusAvailable   EquipmentStatus = "available"
	EquipmentStatusMaintenance EquipmentStatus = "maintenance"
	EquipmentStatusInactive    EquipmentStatus = "inactive"
)

type Equipment struct {
	ID              int64
	Name            string
	Description     string
	InventoryNumber string
	CategoryID      int64
	Status          EquipmentStatus
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (s EquipmentStatus) IsValid() bool {
	switch s {
	case EquipmentStatusAvailable, EquipmentStatusMaintenance, EquipmentStatusInactive:
		return true
	default:
		return false
	}
}

func (s EquipmentStatus) CanBeBooked() bool {
	return s == EquipmentStatusAvailable
}
