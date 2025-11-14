package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShippingFeeEntity struct {
	ID         uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Name       string         `gorm:"type:varchar(100);not null;unique" json:"name"`
	PricePerKg float64        `gorm:"type:decimal(12,2);default:0.0" json:"price_per_kg"`
	PricePerM3 float64        `gorm:"type:decimal(12,2);default:0.0" json:"price_per_m3"`
	CreatedAt  time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ShippingFeeEntity) TableName() string { return "wells_shipping_fees" }

func (s *ShippingFeeEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return
}
