package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type SupplierRepository interface {
	Create(supplier *entities.SupplierEntity) error
	FindAll() ([]entities.SupplierEntity, error)
	FindByID(id uuid.UUID) (*entities.SupplierEntity, error)
	Update(supplier *entities.SupplierEntity) error
	Delete(id uuid.UUID) error
	FindAllWithPagination(search string, limit, offset int) ([]entities.SupplierEntity, int64, error)
}
