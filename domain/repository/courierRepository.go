package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type CourierRepository interface {
	Create(c *entities.CourierEntity) error
	FindAll() ([]entities.CourierEntity, error)
	FindByID(id uuid.UUID) (*entities.CourierEntity, error)
	Update(c *entities.CourierEntity) error
	Delete(id uuid.UUID) error
}
