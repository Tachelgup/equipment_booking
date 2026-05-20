package dto

type CategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type EquipmentRequest struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	InventoryNumber string `json:"inventory_number"`
	CategoryID      int64  `json:"category_id"`
	Status          string `json:"status"`
}

type EquipmentStatusRequest struct {
	Status string `json:"status"`
}
