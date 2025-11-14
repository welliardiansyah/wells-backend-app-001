package dtos

import (
	"time"

	"github.com/google/uuid"
)

type ParcelTrackingCreateUpdateDTO struct {
	ParcelID  uuid.UUID  `json:"parcel_id" binding:"required"`
	Status    string     `json:"status" binding:"required"`
	Latitude  *float64   `json:"latitude,omitempty"`
	Longitude *float64   `json:"longitude,omitempty"`
	Note      string     `json:"note,omitempty"`
	ScannedBy *uuid.UUID `json:"scanned_by,omitempty"`
}

type ParcelTrackingResponseDTO struct {
	ID         uuid.UUID  `json:"id"`
	ParcelID   uuid.UUID  `json:"parcel_id"`
	Status     string     `json:"status"`
	Latitude   *float64   `json:"latitude,omitempty"`
	Longitude  *float64   `json:"longitude,omitempty"`
	Note       string     `json:"note,omitempty"`
	ScannedBy  *uuid.UUID `json:"scanned_by,omitempty"`
	Timestamp  time.Time  `json:"timestamp"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	ParcelCode string     `json:"parcel_code,omitempty"`
	Courier    string     `json:"courier,omitempty"`
}
