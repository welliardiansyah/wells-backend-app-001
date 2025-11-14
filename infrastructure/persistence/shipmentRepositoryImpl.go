package persistence

import (
	"errors"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShipmentRepositoryImpl struct {
	db *gorm.DB
}

func NewShipmentRepositoryImpl(db *gorm.DB) repositories.ShipmentRepository {
	return &ShipmentRepositoryImpl{db: db}
}

func (r *ShipmentRepositoryImpl) Create(shipment *entities.ShipmentEntity) error {
	return r.db.Create(shipment).Error
}

func (r *ShipmentRepositoryImpl) GetByID(id uuid.UUID) (*entities.ShipmentEntity, error) {
	var shipment entities.ShipmentEntity
	err := r.db.Preload("Vehicle").
		Preload("Courier").
		Preload("OriginWH").
		Preload("DestinationWH").
		Preload("Parcels").
		First(&shipment, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("shipment not found")
	}
	return &shipment, err
}

func (r *ShipmentRepositoryImpl) AddParcelToShipment(shipmentID uuid.UUID, parcelID uuid.UUID) (*entities.ShipmentEntity, error) {
	var parcel entities.ParcelEntity
	if err := r.db.First(&parcel, "id = ?", parcelID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("parcel not found")
		}
		return nil, err
	}

	parcel.ShipmentID = &shipmentID
	if err := r.db.Save(&parcel).Error; err != nil {
		return nil, err
	}

	if err := r.db.Model(&entities.ShipmentEntity{}).
		Where("id = ?", shipmentID).
		UpdateColumn("total_parcels", gorm.Expr("total_parcels + ?", 1)).Error; err != nil {
		return nil, err
	}

	return r.GetByID(shipmentID)
}

func (r *ShipmentRepositoryImpl) GetAll() ([]entities.ShipmentEntity, error) {
	var shipments []entities.ShipmentEntity
	err := r.db.Preload("Vehicle").
		Preload("Courier").
		Preload("OriginWH").
		Preload("DestinationWH").
		Preload("Parcels").
		Find(&shipments).Error
	return shipments, err
}

func (r *ShipmentRepositoryImpl) UpdateStatus(id uuid.UUID, status string) (*entities.ShipmentEntity, error) {
	if err := r.db.Model(&entities.ShipmentEntity{}).
		Where("id = ?", id).
		Update("status", status).Error; err != nil {
		return nil, err
	}
	return r.GetByID(id)
}
