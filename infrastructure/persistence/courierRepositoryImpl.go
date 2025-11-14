package persistence

import (
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourierRepositoryImpl struct {
	db *gorm.DB
}

func NewCourierRepositoryImpl(db *gorm.DB) repositories.CourierRepository {
	return &CourierRepositoryImpl{db: db}
}

func (r *CourierRepositoryImpl) Create(c *entities.CourierEntity) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return r.db.Create(c).Error
}

func (r *CourierRepositoryImpl) FindAll() ([]entities.CourierEntity, error) {
	var couriers []entities.CourierEntity
	err := r.db.
		Preload("ParcelTrackings").
		Find(&couriers).Error
	return couriers, err
}

func (r *CourierRepositoryImpl) FindByID(id uuid.UUID) (*entities.CourierEntity, error) {
	var courier entities.CourierEntity
	err := r.db.
		Preload("ParcelTrackings.Parcel").
		First(&courier, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &courier, nil
}

func (r *CourierRepositoryImpl) Update(c *entities.CourierEntity) error {
	return r.db.Save(c).Error
}

func (r *CourierRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.CourierEntity{}, "id = ?", id).Error
}
