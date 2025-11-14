package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WarehouseEntity struct {
	ID         uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Name       string         `gorm:"type:varchar(150);not null" json:"name"`
	Code       string         `gorm:"type:varchar(50);uniqueIndex:idx_warehouse_code;not null" json:"code"`
	Address    string         `gorm:"type:text" json:"address"`
	City       string         `gorm:"type:varchar(100)" json:"city"`
	Latitude   *float64       `gorm:"type:double precision" json:"latitude,omitempty"`
	Longitude  *float64       `gorm:"type:double precision" json:"longitude,omitempty"`
	CapacityM3 *float64       `gorm:"type:decimal(12,4)" json:"capacity_m3,omitempty"`
	UsedM3     *float64       `gorm:"type:decimal(12,4)" json:"used_m3,omitempty"`
	CreatedAt  time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	OriginShipments      []ShipmentEntity `gorm:"foreignKey:OriginWHID" json:"origin_shipments,omitempty"`
	DestinationShipments []ShipmentEntity `gorm:"foreignKey:DestWHID" json:"destination_shipments,omitempty"`
	ScanLogs             []ScanLogEntity  `gorm:"foreignKey:WarehouseID" json:"scan_logs,omitempty"`
}

func (WarehouseEntity) TableName() string { return "wells_warehouses" }

func (w *WarehouseEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return
}
