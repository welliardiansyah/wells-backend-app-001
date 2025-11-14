package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type ScanLogRepository interface {
	Create(s *entities.ScanLogEntity) error
	FindAll() ([]entities.ScanLogEntity, error)
	FindByID(id uuid.UUID) (*entities.ScanLogEntity, error)
	Update(s *entities.ScanLogEntity) error
	Delete(id uuid.UUID) error
}
