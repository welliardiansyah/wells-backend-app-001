package persistence

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SupplierRepositoryImpl struct {
	db *gorm.DB
}

func NewSupplierRepositoryImpl(db *gorm.DB) *SupplierRepositoryImpl {
	return &SupplierRepositoryImpl{db: db}
}

func (r *SupplierRepositoryImpl) Create(supplier *entities.SupplierEntity) error {
	return r.db.Create(supplier).Error
}

func (r *SupplierRepositoryImpl) FindAll() ([]entities.SupplierEntity, error) {
	var suppliers []entities.SupplierEntity
	err := r.db.Find(&suppliers).Error
	if err != nil {
		return nil, err
	}
	return suppliers, nil
}

func (r *SupplierRepositoryImpl) FindByID(id uuid.UUID) (*entities.SupplierEntity, error) {
	var supplier entities.SupplierEntity
	err := r.db.First(&supplier, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &supplier, nil
}

func (r *SupplierRepositoryImpl) Update(supplier *entities.SupplierEntity) error {
	return r.db.Session(&gorm.Session{FullSaveAssociations: true}).Updates(supplier).Error
}

func (r *SupplierRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.SupplierEntity{}, "id = ?", id).Error
}

func (r *SupplierRepositoryImpl) FindAllWithPagination(search string, limit, offset int) ([]entities.SupplierEntity, int64, error) {
	var suppliers []entities.SupplierEntity
	var total int64

	query := r.db.Model(&entities.SupplierEntity{})
	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	if err := query.Order("created_at desc").Find(&suppliers).Error; err != nil {
		return nil, 0, err
	}

	return suppliers, total, nil
}
