package persistence

import (
	"fmt"
	"strings"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WarehouseRepositoryImpl struct {
	db *gorm.DB
}

func NewWarehouseRepositoryImpl(db *gorm.DB) repositories.WarehouseRepository {
	return &WarehouseRepositoryImpl{db: db}
}

func (r *WarehouseRepositoryImpl) Create(w *entities.WarehouseEntity) error {
	return r.db.Create(w).Error
}

func (r *WarehouseRepositoryImpl) FindAll() ([]entities.WarehouseEntity, error) {
	var warehouses []entities.WarehouseEntity
	err := r.db.Find(&warehouses).Error
	return warehouses, err
}

func (r *WarehouseRepositoryImpl) FindByID(id uuid.UUID) (*entities.WarehouseEntity, error) {
	var warehouse entities.WarehouseEntity
	err := r.db.First(&warehouse, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &warehouse, nil
}

func (r *WarehouseRepositoryImpl) Update(w *entities.WarehouseEntity) error {
	return r.db.Save(w).Error
}

func (r *WarehouseRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.WarehouseEntity{}, "id = ?", id).Error
}

func (r *WarehouseRepositoryImpl) FindAllWithPagination(search string, limit int, offset int) ([]entities.WarehouseEntity, int64, error) {
	var warehouses []entities.WarehouseEntity
	var total int64

	query := r.db.Model(&entities.WarehouseEntity{})
	if search != "" {
		searchPattern := fmt.Sprintf("%%%s%%", strings.ToLower(search))
		query = query.Where(
			"LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(city) LIKE ? OR LOWER(address) LIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern,
		)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Order("created_at DESC").Find(&warehouses).Error
	if err != nil {
		return nil, 0, err
	}

	return warehouses, total, nil
}
