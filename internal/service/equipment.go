package service

import (
	"context"
	"errors"
	"strings"

	"equipment-booking/internal/dto"
	"equipment-booking/internal/models"
	"equipment-booking/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
)

const foreignKeyViolationCode = "23503"

var (
	ErrCategoryNameRequired       = errors.New("category name is required")
	ErrCategoryAlreadyExists      = errors.New("category already exists")
	ErrCategoryNotFound           = errors.New("category not found")
	ErrEquipmentNameRequired      = errors.New("equipment name is required")
	ErrInventoryNumberRequired    = errors.New("inventory number is required")
	ErrCategoryRequired           = errors.New("category is required")
	ErrInvalidEquipmentStatus     = errors.New("equipment status is invalid")
	ErrInventoryNumberAlreadyUsed = errors.New("inventory number already exists")
)

type CategoryStore interface {
	Create(ctx context.Context, category *models.EquipmentCategory) error
	Update(ctx context.Context, category *models.EquipmentCategory) error
	List(ctx context.Context) ([]models.EquipmentCategory, error)
}

type EquipmentStore interface {
	Create(ctx context.Context, equipment *models.Equipment) error
	Update(ctx context.Context, equipment *models.Equipment) error
	GetByID(ctx context.Context, id int64) (models.Equipment, error)
	List(ctx context.Context, filter repository.EquipmentFilter) ([]models.Equipment, error)
	ChangeStatus(ctx context.Context, id int64, status models.EquipmentStatus) (models.Equipment, error)
	SoftDelete(ctx context.Context, id int64) (models.Equipment, error)
}

type CategoryService struct {
	categories CategoryStore
}

func NewCategoryService(categories CategoryStore) *CategoryService {
	return &CategoryService{categories: categories}
}

func (s *CategoryService) Create(ctx context.Context, input dto.CategoryRequest) (models.EquipmentCategory, error) {
	category := models.EquipmentCategory{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
	}

	if category.Name == "" {
		return models.EquipmentCategory{}, ErrCategoryNameRequired
	}

	if err := s.categories.Create(ctx, &category); err != nil {
		if isUniqueViolation(err) {
			return models.EquipmentCategory{}, ErrCategoryAlreadyExists
		}
		return models.EquipmentCategory{}, err
	}
	return category, nil
}

func (s *CategoryService) Update(ctx context.Context, id int64, input dto.CategoryRequest) (models.EquipmentCategory, error) {
	category := models.EquipmentCategory{
		ID:          id,
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
	}

	if category.Name == "" {
		return models.EquipmentCategory{}, ErrCategoryNameRequired
	}

	if err := s.categories.Update(ctx, &category); err != nil {
		if isUniqueViolation(err) {
			return models.EquipmentCategory{}, ErrCategoryAlreadyExists
		}
		return models.EquipmentCategory{}, err
	}
	return category, nil
}

func (s *CategoryService) List(ctx context.Context) ([]models.EquipmentCategory, error) {
	return s.categories.List(ctx)
}

type EquipmentService struct {
	equipment EquipmentStore
}

func NewEquipmentService(equipment EquipmentStore) *EquipmentService {
	return &EquipmentService{equipment: equipment}
}

func (s *EquipmentService) Create(ctx context.Context, input dto.EquipmentRequest) (models.Equipment, error) {
	equipment, err := equipmentFromRequest(input)
	if err != nil {
		return models.Equipment{}, err
	}

	if err := s.equipment.Create(ctx, &equipment); err != nil {
		if isUniqueViolation(err) {
			return models.Equipment{}, ErrInventoryNumberAlreadyUsed
		}
		if isForeignKeyViolation(err) {
			return models.Equipment{}, ErrCategoryNotFound
		}
		return models.Equipment{}, err
	}
	return equipment, nil
}

func (s *EquipmentService) Update(ctx context.Context, id int64, input dto.EquipmentRequest) (models.Equipment, error) {
	equipment, err := equipmentFromRequest(input)
	if err != nil {
		return models.Equipment{}, err
	}
	equipment.ID = id

	if err := s.equipment.Update(ctx, &equipment); err != nil {
		if isUniqueViolation(err) {
			return models.Equipment{}, ErrInventoryNumberAlreadyUsed
		}
		if isForeignKeyViolation(err) {
			return models.Equipment{}, ErrCategoryNotFound
		}
		return models.Equipment{}, err
	}
	return equipment, nil
}

func (s *EquipmentService) GetByID(ctx context.Context, id int64) (models.Equipment, error) {
	return s.equipment.GetByID(ctx, id)
}

func (s *EquipmentService) List(ctx context.Context, filter repository.EquipmentFilter) ([]models.Equipment, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	filter.Search = strings.TrimSpace(filter.Search)
	return s.equipment.List(ctx, filter)
}

func (s *EquipmentService) ChangeStatus(ctx context.Context, id int64, status models.EquipmentStatus) (models.Equipment, error) {
	if !status.IsValid() {
		return models.Equipment{}, ErrInvalidEquipmentStatus
	}
	return s.equipment.ChangeStatus(ctx, id, status)
}

func (s *EquipmentService) SoftDelete(ctx context.Context, id int64) (models.Equipment, error) {
	return s.equipment.SoftDelete(ctx, id)
}

func equipmentFromRequest(input dto.EquipmentRequest) (models.Equipment, error) {
	status := models.EquipmentStatus(strings.TrimSpace(input.Status))
	if status == "" {
		status = models.EquipmentStatusAvailable
	}

	equipment := models.Equipment{
		Name:            strings.TrimSpace(input.Name),
		Description:     strings.TrimSpace(input.Description),
		InventoryNumber: strings.TrimSpace(input.InventoryNumber),
		CategoryID:      input.CategoryID,
		Status:          status,
	}

	if equipment.Name == "" {
		return models.Equipment{}, ErrEquipmentNameRequired
	}
	if equipment.InventoryNumber == "" {
		return models.Equipment{}, ErrInventoryNumberRequired
	}
	if equipment.CategoryID <= 0 {
		return models.Equipment{}, ErrCategoryRequired
	}
	if !equipment.Status.IsValid() {
		return models.Equipment{}, ErrInvalidEquipmentStatus
	}

	return equipment, nil
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolationCode
}
