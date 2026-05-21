package dto

type BookingRequest struct {
	EquipmentID int64  `json:"equipment_id"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
}
