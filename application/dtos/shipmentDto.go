package dtos

import (
	"time"

	"github.com/google/uuid"
)

type CreateShipmentRequest struct {
	Code            string    `json:"code" binding:"required"`
	OriginWarehouse uuid.UUID `json:"origin_warehouse" binding:"required"`
	DestWarehouse   uuid.UUID `json:"dest_warehouse" binding:"required"`
	CourierID       uuid.UUID `json:"courier_id" binding:"required"`
	VehicleID       uuid.UUID `json:"vehicle_id" binding:"required"`
	DepartureTime   time.Time `json:"departure_time" binding:"required"`
	ArrivalEstimate time.Time `json:"arrival_estimate" binding:"required"`
}

type UpdateShipmentStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type AddParcelToShipmentRequest struct {
	ParcelID uuid.UUID `json:"parcel_id" binding:"required"`
}

type ShipmentResponse struct {
	ID              uuid.UUID         `json:"id"`
	Code            string            `json:"code"`
	Status          string            `json:"status"`
	OriginWarehouse *WarehouseSummary `json:"origin_warehouse,omitempty"`
	DestWarehouse   *WarehouseSummary `json:"dest_warehouse,omitempty"`
	Courier         *CourierSummary   `json:"courier,omitempty"`
	Vehicle         *VehicleSummary   `json:"vehicle,omitempty"`
	Parcels         []ParcelSummary   `json:"parcels,omitempty"`
	DepartureTime   time.Time         `json:"departure_time"`
	ArrivalEstimate time.Time         `json:"arrival_estimate"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

type WarehouseSummary struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Code string    `json:"code"`
}

type CourierSummary struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type VehicleSummary struct {
	ID          uuid.UUID `json:"id"`
	PlateNumber string    `json:"plate_number"`
}

type ParcelSummary struct {
	ID             uuid.UUID `json:"id"`
	TrackingNumber string    `json:"tracking_number"`
	Status         string    `json:"status"`
}
