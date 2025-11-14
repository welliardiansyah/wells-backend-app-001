package usecases

import (
	"context"
	"errors"
	"time"
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
)

type ShipmentUsecase struct {
	repo         repositories.ShipmentRepository
	repoTracking repositories.ParcelTrackingRepository
	repoParcel   repositories.ParcelRepository
}

func NewShipmentUsecase(repo repositories.ShipmentRepository, repoTracking repositories.ParcelTrackingRepository, repoParcel repositories.ParcelRepository) *ShipmentUsecase {
	return &ShipmentUsecase{
		repo:         repo,
		repoTracking: repoTracking,
		repoParcel:   repoParcel,
	}
}

func (uc *ShipmentUsecase) CreateShipment(req dtos.CreateShipmentRequest) (*entities.ShipmentEntity, error) {
	shipment := &entities.ShipmentEntity{
		ID:              uuid.New(),
		Code:            req.Code,
		VehicleID:       &req.VehicleID,
		CourierID:       &req.CourierID,
		OriginWHID:      req.OriginWarehouse,
		DestWHID:        req.DestWarehouse,
		DepartureTime:   req.DepartureTime,
		ArrivalEstimate: req.ArrivalEstimate,
		StartedAt:       time.Now(),
		Status:          "IN_TRANSIT",
		TotalParcels:    0,
	}

	if err := uc.repo.Create(shipment); err != nil {
		return nil, err
	}

	return uc.repo.GetByID(shipment.ID)
}

func (uc *ShipmentUsecase) AddParcelToShipment(shipmentID uuid.UUID, parcelID uuid.UUID) (*entities.ShipmentEntity, error) {
	shipment, err := uc.repo.GetByID(shipmentID)
	if err != nil {
		return nil, err
	}
	if shipment.Status != "IN_TRANSIT" {
		return nil, errors.New("cannot add parcel to shipment that is not IN_TRANSIT")
	}

	return uc.repo.AddParcelToShipment(shipmentID, parcelID)
}

func (uc *ShipmentUsecase) UpdateShipmentStatus(id uuid.UUID, status string) (*entities.ShipmentEntity, error) {
	if status == "" {
		return nil, errors.New("status cannot be empty")
	}
	return uc.repo.UpdateStatus(id, status)
}

func (uc *ShipmentUsecase) UpdateShipmentStatusWithTracking(shipmentID, scannedBy uuid.UUID, latitude, longitude float64, parcelStatus string) (*entities.ShipmentEntity, error) {
	shipment, err := uc.repo.GetByID(shipmentID)
	if err != nil {
		return nil, err
	}

	if len(shipment.Parcels) == 0 {
		return nil, errors.New("shipment has no parcels")
	}

	now := time.Now()
	var trackings []entities.ParcelTrackingEntity
	for _, parcel := range shipment.Parcels {
		trackings = append(trackings, entities.ParcelTrackingEntity{
			ParcelID:  parcel.ID,
			Status:    parcelStatus,
			Latitude:  &latitude,
			Longitude: &longitude,
			ScannedBy: &scannedBy,
			Timestamp: now,
		})
	}

	if err := uc.repoTracking.BulkInsert(trackings); err != nil {
		return nil, err
	}

	for i := range shipment.Parcels {
		shipment.Parcels[i].Status = parcelStatus
		if err := uc.repoParcel.Update(&shipment.Parcels[i]); err != nil {
			return nil, err
		}
	}

	allArrived := true
	for _, parcel := range shipment.Parcels {
		if parcel.Status != parcelStatus {
			allArrived = false
			break
		}
	}

	if allArrived {
		_, err := uc.repo.UpdateStatus(shipmentID, "ARRIVED_AT_DEST")
		if err != nil {
			return nil, err
		}
	}

	return uc.repo.GetByID(shipmentID)
}

func (uc *ShipmentUsecase) GetShipmentByID(id uuid.UUID) (*entities.ShipmentEntity, error) {
	return uc.repo.GetByID(id)
}

func (uc *ShipmentUsecase) ListShipments(ctx context.Context) ([]entities.ShipmentEntity, error) {
	return uc.repo.GetAll()
}
