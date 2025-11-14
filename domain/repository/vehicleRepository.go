package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type VehicleRepository interface {
	Create(v *entities.VehicleEntity) error
	FindAll() ([]entities.VehicleEntity, error)
	FindByID(id uuid.UUID) (*entities.VehicleEntity, error)
	Update(v *entities.VehicleEntity) error
	Delete(id uuid.UUID) error
}
