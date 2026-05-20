package repository

import (
	"context"

	"equipment-booking/internal/models"
)

type CategoryRepository struct {
	db DBTX
}

func NewCategoryRepository(db DBTX) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, category *models.EquipmentCategory) error {
	const query = `
		INSERT INTO equipment_categories (name, description)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		category.Name,
		category.Description,
	).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt)
}

func (r *CategoryRepository) Update(ctx context.Context, category *models.EquipmentCategory) error {
	const query = `
		UPDATE equipment_categories
		SET name = $2,
			description = $3,
			updated_at = now()
		WHERE id = $1
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		category.ID,
		category.Name,
		category.Description,
	).Scan(&category.CreatedAt, &category.UpdatedAt)
	return mapError(err)
}

func (r *CategoryRepository) List(ctx context.Context) ([]models.EquipmentCategory, error) {
	const query = `
		SELECT id, name, description, created_at, updated_at
		FROM equipment_categories
		ORDER BY name ASC, id ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]models.EquipmentCategory, 0)
	for rows.Next() {
		category, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

func scanCategory(row scanner) (models.EquipmentCategory, error) {
	var category models.EquipmentCategory
	err := row.Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
	if err != nil {
		return models.EquipmentCategory{}, mapError(err)
	}
	return category, nil
}
