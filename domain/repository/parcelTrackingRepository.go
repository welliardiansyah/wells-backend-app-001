package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type ParcelTrackingRepository interface {
	Create(t *entities.ParcelTrackingEntity) error
	BulkInsert(trackings []entities.ParcelTrackingEntity) error
	FindAll() ([]entities.ParcelTrackingEntity, error)
	FindByID(id uuid.UUID) (*entities.ParcelTrackingEntity, error)
	FindByParcelID(parcelID uuid.UUID) ([]entities.ParcelTrackingEntity, error)
	Update(t *entities.ParcelTrackingEntity) error
	Delete(id uuid.UUID) error
}
