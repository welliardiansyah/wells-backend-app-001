package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ParcelTrackingEntity struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	ParcelID  uuid.UUID      `gorm:"type:uuid;not null" json:"parcel_id"`
	Status    string         `gorm:"type:varchar(50);not null" json:"status"`
	Latitude  *float64       `gorm:"type:double precision" json:"latitude,omitempty"`
	Longitude *float64       `gorm:"type:double precision" json:"longitude,omitempty"`
	Note      string         `gorm:"type:text" json:"note,omitempty"`
	ScannedBy *uuid.UUID     `gorm:"type:uuid" json:"scanned_by,omitempty"`
	Timestamp time.Time      `gorm:"autoCreateTime" json:"timestamp"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Parcel  ParcelEntity   `gorm:"foreignKey:ParcelID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"parcel"`
	Courier *CourierEntity `gorm:"foreignKey:ScannedBy;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"courier,omitempty"`
}

func (ParcelTrackingEntity) TableName() string { return "wells_parcel_trackings" }

func (pt *ParcelTrackingEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if pt.ID == uuid.Nil {
		pt.ID = uuid.New()
	}
	return
}
