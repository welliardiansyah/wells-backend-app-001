package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ScanLogEntity struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	ParcelID    uuid.UUID      `gorm:"type:uuid;not null" json:"parcel_id"`
	ScanType    string         `gorm:"type:varchar(50);not null" json:"scan_type"`
	Barcode     string         `gorm:"type:varchar(100)" json:"barcode"`
	ScannedByID uuid.UUID      `gorm:"type:uuid;not null" json:"scanned_by_id"`
	WarehouseID *uuid.UUID     `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	Latitude    *float64       `gorm:"type:double precision" json:"latitude,omitempty"`
	Longitude   *float64       `gorm:"type:double precision" json:"longitude,omitempty"`
	Remarks     string         `gorm:"type:text" json:"remarks,omitempty"`
	ScannedAt   time.Time      `gorm:"autoCreateTime" json:"scanned_at"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Parcel    ParcelEntity    `gorm:"foreignKey:ParcelID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"parcel"`
	Courier   CourierEntity   `gorm:"foreignKey:ScannedByID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"courier"`
	Warehouse WarehouseEntity `gorm:"foreignKey:WarehouseID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"warehouse"`
}

func (ScanLogEntity) TableName() string { return "wells_scan_logs" }

func (sl *ScanLogEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if sl.ID == uuid.Nil {
		sl.ID = uuid.New()
	}
	return
}
