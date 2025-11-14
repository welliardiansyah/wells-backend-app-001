package dtos

type ShippingFeeRequestDTO struct {
	Name       string  `json:"name" binding:"required"`
	PricePerKg float64 `json:"price_per_kg" binding:"required"`
	PricePerM3 float64 `json:"price_per_m3" binding:"required"`
}
