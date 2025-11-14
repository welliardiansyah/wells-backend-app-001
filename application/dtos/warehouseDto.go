package dtos

import (
	"time"

	"github.com/google/uuid"
)

type CreateWarehouseRequest struct {
	Name       string   `json:"name" binding:"required,min=1,max=150"`
	Code       string   `json:"code" binding:"required,min=1,max=50"`
	Address    string   `json:"address" binding:"required"`
	City       string   `json:"city" binding:"required,max=100"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
	CapacityM3 *float64 `json:"capacity_m3,omitempty"`
	UsedM3     *float64 `json:"used_m3,omitempty"`
}

type UpdateWarehouseRequest struct {
	Name       string   `json:"name" binding:"required,min=1,max=150"`
	Code       string   `json:"code" binding:"required,min=1,max=50"`
	Address    string   `json:"address" binding:"required"`
	City       string   `json:"city" binding:"required,max=100"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
	CapacityM3 *float64 `json:"capacity_m3,omitempty"`
	UsedM3     *float64 `json:"used_m3,omitempty"`
}

type WarehouseResponse struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Code       string    `json:"code"`
	Address    string    `json:"address"`
	City       string    `json:"city"`
	Latitude   *float64  `json:"latitude,omitempty"`
	Longitude  *float64  `json:"longitude,omitempty"`
	CapacityM3 *float64  `json:"capacity_m3,omitempty"`
	UsedM3     *float64  `json:"used_m3,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type WarehouseListResponse struct {
	Warehouses []*WarehouseResponse `json:"warehouses"`
	Total      int64                `json:"total"`
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	TotalPages int                  `json:"total_pages"`
}

type WarehouseSummaryResponse struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Code       string    `json:"code"`
	City       string    `json:"city"`
	CapacityM3 *float64  `json:"capacity_m3,omitempty"`
	UsedM3     *float64  `json:"used_m3,omitempty"`
}
