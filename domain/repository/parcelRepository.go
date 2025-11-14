package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type ParcelRepository interface {
	Create(p *entities.ParcelEntity) error
	FindAll() ([]entities.ParcelEntity, error)
	FindByID(id uuid.UUID) (*entities.ParcelEntity, error)
	FindByTracking(TrackingNumber string) (*entities.ParcelEntity, error)
	Update(p *entities.ParcelEntity) error
	Delete(id uuid.UUID) error
	GetLastTrackingNumber() (string, error)
}
