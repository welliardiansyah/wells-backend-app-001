package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VehicleEntity struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	PlateNumber string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"plate_number"`
	Type        string         `gorm:"type:varchar(50);not null" json:"type"`
	CapacityKg  float64        `gorm:"type:decimal(12,2)" json:"capacity_kg"`
	DriverID    uuid.UUID      `gorm:"type:uuid;not null" json:"driver_id"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Driver    CourierEntity    `gorm:"foreignKey:DriverID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"driver"`
	Shipments []ShipmentEntity `gorm:"foreignKey:VehicleID" json:"shipments,omitempty"`
}

func (VehicleEntity) TableName() string { return "wells_vehicles" }

func (v *VehicleEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return
}
