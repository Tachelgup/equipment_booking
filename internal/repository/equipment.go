package repository

import (
	"context"
	"fmt"
	"strings"

	"equipment-booking/internal/models"
)

type EquipmentFilter struct {
	CategoryID *int64
	Status     *models.EquipmentStatus
	Search     string
	Limit      int
	Offset     int
}

type EquipmentRepository struct {
	db DBTX
}

func NewEquipmentRepository(db DBTX) *EquipmentRepository {
	return &EquipmentRepository{db: db}
}

func (r *EquipmentRepository) Create(ctx context.Context, equipment *models.Equipment) error {
	const query = `
		INSERT INTO equipment (name, description, inventory_number, category_id, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		equipment.Name,
		equipment.Description,
		equipment.InventoryNumber,
		equipment.CategoryID,
		equipment.Status,
	).Scan(&equipment.ID, &equipment.CreatedAt, &equipment.UpdatedAt)
}

func (r *EquipmentRepository) Update(ctx context.Context, equipment *models.Equipment) error {
	const query = `
		UPDATE equipment
		SET name = $2,
			description = $3,
			inventory_number = $4,
			category_id = $5,
			status = $6,
			updated_at = now()
		WHERE id = $1
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		equipment.ID,
		equipment.Name,
		equipment.Description,
		equipment.InventoryNumber,
		equipment.CategoryID,
		equipment.Status,
	).Scan(&equipment.CreatedAt, &equipment.UpdatedAt)
	return mapError(err)
}

func (r *EquipmentRepository) GetByID(ctx context.Context, id int64) (models.Equipment, error) {
	const query = `
		SELECT id, name, description, inventory_number, category_id, status, created_at, updated_at
		FROM equipment
		WHERE id = $1
	`

	return scanEquipment(r.db.QueryRow(ctx, query, id))
}

func (r *EquipmentRepository) List(ctx context.Context, filter EquipmentFilter) ([]models.Equipment, error) {
	query := strings.Builder{}
	query.WriteString(`
		SELECT id, name, description, inventory_number, category_id, status, created_at, updated_at
		FROM equipment
		WHERE 1 = 1
	`)

	args := make([]any, 0)
	if filter.CategoryID != nil {
		args = append(args, *filter.CategoryID)
		query.WriteString(fmt.Sprintf(" AND category_id = $%d", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		query.WriteString(fmt.Sprintf(" AND status = $%d", len(args)))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		query.WriteString(fmt.Sprintf(" AND (name ILIKE $%d OR inventory_number ILIKE $%d)", len(args), len(args)))
	}

	query.WriteString(" ORDER BY created_at DESC, id DESC")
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

	equipmentList := make([]models.Equipment, 0)
	for rows.Next() {
		equipment, err := scanEquipment(rows)
		if err != nil {
			return nil, err
		}
		equipmentList = append(equipmentList, equipment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return equipmentList, nil
}

func (r *EquipmentRepository) ChangeStatus(ctx context.Context, id int64, status models.EquipmentStatus) (models.Equipment, error) {
	const query = `
		UPDATE equipment
		SET status = $2,
			updated_at = now()
		WHERE id = $1
		RETURNING id, name, description, inventory_number, category_id, status, created_at, updated_at
	`

	return scanEquipment(r.db.QueryRow(ctx, query, id, status))
}

func (r *EquipmentRepository) SoftDelete(ctx context.Context, id int64) (models.Equipment, error) {
	return r.ChangeStatus(ctx, id, models.EquipmentStatusInactive)
}

func scanEquipment(row scanner) (models.Equipment, error) {
	var equipment models.Equipment
	err := row.Scan(
		&equipment.ID,
		&equipment.Name,
		&equipment.Description,
		&equipment.InventoryNumber,
		&equipment.CategoryID,
		&equipment.Status,
		&equipment.CreatedAt,
		&equipment.UpdatedAt,
	)
	if err != nil {
		return models.Equipment{}, mapError(err)
	}
	return equipment, nil
}
