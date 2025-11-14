package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type RoleRepository interface {
	Create(role *entities.RoleEntity) error
	FindAll() ([]entities.RoleEntity, error)
	FindByID(id uuid.UUID) (*entities.RoleEntity, error)
	Update(role *entities.RoleEntity) error
	Delete(id uuid.UUID) error
	FindAllWithPagination(search string, limit, offset int) ([]entities.RoleEntity, int64, error)
}
