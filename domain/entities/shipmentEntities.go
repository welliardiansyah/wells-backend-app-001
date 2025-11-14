package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShipmentEntity struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Code            string         `gorm:"type:varchar(100);uniqueIndex:idx_shipment_code;not null" json:"code"`
	VehicleID       *uuid.UUID     `gorm:"type:uuid" json:"vehicle_id,omitempty"`
	CourierID       *uuid.UUID     `gorm:"type:uuid" json:"courier_id,omitempty"`
	OriginWHID      uuid.UUID      `gorm:"type:uuid;not null" json:"origin_wh_id"`
	DestWHID        uuid.UUID      `gorm:"type:uuid;not null" json:"dest_wh_id"`
	TotalParcels    int            `gorm:"default:0" json:"total_parcels"`
	TotalWeightKg   float64        `gorm:"type:decimal(12,3);default:0.0" json:"total_weight_kg"`
	TotalVolumeM3   float64        `gorm:"type:decimal(12,4);default:0.0" json:"total_volume_m3"`
	DepartureTime   time.Time      `json:"departure_time"`
	ArrivalEstimate time.Time      `json:"arrival_estimate"`
	StartedAt       time.Time      `json:"started_at"`
	CompletedAt     *time.Time     `json:"completed_at,omitempty"`
	Status          string         `gorm:"type:varchar(50);default:'IN_TRANSIT'" json:"status"`
	CreatedAt       time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	Vehicle       *VehicleEntity   `gorm:"foreignKey:VehicleID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"vehicle,omitempty"`
	Courier       *CourierEntity   `gorm:"foreignKey:CourierID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"courier,omitempty"`
	OriginWH      *WarehouseEntity `gorm:"foreignKey:OriginWHID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"origin_warehouse,omitempty"`
	DestinationWH *WarehouseEntity `gorm:"foreignKey:DestWHID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"destination_warehouse,omitempty"`
	Parcels       []ParcelEntity   `gorm:"foreignKey:ShipmentID" json:"parcels,omitempty"`
}

func (ShipmentEntity) TableName() string { return "wells_shipments" }

func (w *ShipmentEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return
}
