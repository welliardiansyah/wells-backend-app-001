package dtos

import (
	"time"

	"github.com/google/uuid"
)

type ScanLogRequest struct {
	ParcelID    uuid.UUID  `json:"parcel_id" binding:"required"`
	ScanType    string     `json:"scan_type" binding:"required"`
	Barcode     string     `json:"barcode"`
	ScannedByID uuid.UUID  `json:"scanned_by_id" binding:"required"`
	WarehouseID *uuid.UUID `json:"warehouse_id,omitempty"`
	Latitude    *float64   `json:"latitude,omitempty"`
	Longitude   *float64   `json:"longitude,omitempty"`
	Remarks     string     `json:"remarks,omitempty"`
}

type ScanLogResponse struct {
	ID          uuid.UUID  `json:"id"`
	ParcelID    uuid.UUID  `json:"parcel_id"`
	ScanType    string     `json:"scan_type"`
	Barcode     string     `json:"barcode"`
	ScannedByID uuid.UUID  `json:"scanned_by_id"`
	WarehouseID *uuid.UUID `json:"warehouse_id,omitempty"`
	Latitude    *float64   `json:"latitude,omitempty"`
	Longitude   *float64   `json:"longitude,omitempty"`
	Remarks     string     `json:"remarks,omitempty"`
	ScannedAt   time.Time  `json:"scanned_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
