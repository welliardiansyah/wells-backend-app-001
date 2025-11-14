package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type WarehouseRepository interface {
	Create(w *entities.WarehouseEntity) error
	FindAll() ([]entities.WarehouseEntity, error)
	FindByID(id uuid.UUID) (*entities.WarehouseEntity, error)
	Update(w *entities.WarehouseEntity) error
	Delete(id uuid.UUID) error
	FindAllWithPagination(search string, limit, offset int) ([]entities.WarehouseEntity, int64, error)
}
