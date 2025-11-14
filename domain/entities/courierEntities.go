package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourierEntity struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Name        string         `gorm:"type:varchar(150);not null" json:"name"`
	PhoneNumber string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"phone_number"`
	Email       string         `gorm:"type:varchar(100)" json:"email"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CurrentLat  *float64       `gorm:"type:double precision" json:"current_lat,omitempty"`
	CurrentLong *float64       `gorm:"type:double precision" json:"current_long,omitempty"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Vehicles        []VehicleEntity        `gorm:"foreignKey:DriverID" json:"vehicles,omitempty"`
	ParcelTrackings []ParcelTrackingEntity `gorm:"foreignKey:ScannedBy" json:"parcel_trackings,omitempty"`
	ScanLogs        []ScanLogEntity        `gorm:"foreignKey:ScannedByID" json:"scan_logs,omitempty"`
}

func (CourierEntity) TableName() string { return "wells_couriers" }

func (c *CourierEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return
}
