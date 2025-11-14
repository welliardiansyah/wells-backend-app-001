package persistence

import (
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VehicleRepositoryImpl struct {
	db *gorm.DB
}

func NewVehicleRepositoryImpl(db *gorm.DB) repositories.VehicleRepository {
	return &VehicleRepositoryImpl{db: db}
}

func (r *VehicleRepositoryImpl) Create(v *entities.VehicleEntity) error {
	if err := r.db.Create(v).Error; err != nil {
		return err
	}
	return r.db.Preload("Driver").First(v, "id = ?", v.ID).Error
}

func (r *VehicleRepositoryImpl) FindAll() ([]entities.VehicleEntity, error) {
	var vehicles []entities.VehicleEntity
	err := r.db.Preload("Driver").Find(&vehicles).Error
	return vehicles, err
}

func (r *VehicleRepositoryImpl) FindByID(id uuid.UUID) (*entities.VehicleEntity, error) {
	var vehicle entities.VehicleEntity
	err := r.db.Preload("Driver").First(&vehicle, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (r *VehicleRepositoryImpl) Update(v *entities.VehicleEntity) error {
	if err := r.db.Save(v).Error; err != nil {
		return err
	}
	return r.db.Preload("Driver").First(v, "id = ?", v.ID).Error
}

func (r *VehicleRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.VehicleEntity{}, "id = ?", id).Error
}
