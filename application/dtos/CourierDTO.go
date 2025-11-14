package dtos

import "github.com/google/uuid"

type CourierCreateDTO struct {
	Name        string   `json:"name" binding:"required"`
	PhoneNumber string   `json:"phone_number" binding:"required"`
	Email       string   `json:"email"`
	IsActive    bool     `json:"is_active"`
	CurrentLat  *float64 `json:"current_lat,omitempty"`
	CurrentLong *float64 `json:"current_long,omitempty"`
}

type CourierUpdateDTO struct {
	Name        string   `json:"name"`
	PhoneNumber string   `json:"phone_number"`
	Email       string   `json:"email"`
	IsActive    bool     `json:"is_active"`
	CurrentLat  *float64 `json:"current_lat,omitempty"`
	CurrentLong *float64 `json:"current_long,omitempty"`
}

type CourierResponseDTO struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	PhoneNumber string    `json:"phone_number"`
	Email       string    `json:"email"`
	IsActive    bool      `json:"is_active"`
	CurrentLat  *float64  `json:"current_lat,omitempty"`
	CurrentLong *float64  `json:"current_long,omitempty"`
}
