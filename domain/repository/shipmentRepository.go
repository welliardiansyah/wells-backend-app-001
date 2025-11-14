package repositories

import (
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

type ShipmentRepository interface {
	Create(shipment *entities.ShipmentEntity) error
	GetByID(id uuid.UUID) (*entities.ShipmentEntity, error)
	AddParcelToShipment(shipmentID uuid.UUID, parcelID uuid.UUID) (*entities.ShipmentEntity, error)
	GetAll() ([]entities.ShipmentEntity, error)
	UpdateStatus(id uuid.UUID, status string) (*entities.ShipmentEntity, error)
}
