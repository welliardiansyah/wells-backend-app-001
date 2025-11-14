package dtos

import (
	"time"

	"github.com/google/uuid"
)

type VehicleRequestDTO struct {
	PlateNumber string    `json:"plate_number" binding:"required"`
	Type        string    `json:"type" binding:"required"`
	CapacityKg  float64   `json:"capacity_kg"`
	DriverID    uuid.UUID `json:"driver_id" binding:"required"`
	IsActive    bool      `json:"is_active"`
}

type VehicleResponseDTO struct {
	ID          uuid.UUID `json:"id"`
	PlateNumber string    `json:"plate_number"`
	Type        string    `json:"type"`
	CapacityKg  float64   `json:"capacity_kg"`
	DriverID    uuid.UUID `json:"driver_id"`
	DriverName  string    `json:"driver_name,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
