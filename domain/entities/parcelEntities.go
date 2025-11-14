package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ParcelEntity struct {
	ID               uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	TrackingNumber   string         `gorm:"type:varchar(100);uniqueIndex:idx_tracking_number;not null" json:"tracking_number"`
	Barcode          string         `gorm:"type:varchar(100);uniqueIndex:idx_barcode" json:"barcode"`
	QRCodeURL        string         `json:"qr_code_url"`
	QRCodeBase64     string         `gorm:"type:text" json:"qr_code_base64"`
	LabelPath        string         `gorm:"type:text" json:"label_path"`
	ShipmentID       *uuid.UUID     `gorm:"type:uuid" json:"shipment_id,omitempty"`
	ShippingFeeID    *uuid.UUID     `gorm:"type:uuid" json:"shipping_fee_id,omitempty"`
	ShippingFeeValue float64        `gorm:"type:decimal(12,2);default:0.0" json:"shipping_fee_value"`
	TotalFee         float64        `gorm:"type:decimal(12,2);default:0.0" json:"total_fee"`
	SenderName       string         `gorm:"type:varchar(150);not null" json:"sender_name"`
	SenderPhone      string         `gorm:"type:varchar(150);not null" json:"sender_phone"`
	SenderAddress    *string        `gorm:"type:text" json:"sender_address,omitempty"`
	ReceiverName     string         `gorm:"type:varchar(150);not null" json:"receiver_name"`
	ReceiverAddress  string         `gorm:"type:text;not null" json:"receiver_address"`
	City             string         `gorm:"type:varchar(100);not null" json:"city"`
	Province         string         `gorm:"type:varchar(100);not null" json:"province"`
	Country          string         `gorm:"type:varchar(100);not null;default:'Indonesia'" json:"country"`
	ReceiverPhone    string         `gorm:"type:varchar(50)" json:"receiver_phone"`
	OriginLat        *float64       `gorm:"type:double precision" json:"origin_lat,omitempty"`
	OriginLong       *float64       `gorm:"type:double precision" json:"origin_long,omitempty"`
	DestLat          *float64       `gorm:"type:double precision" json:"dest_lat,omitempty"`
	DestLong         *float64       `gorm:"type:double precision" json:"dest_long,omitempty"`
	WeightKg         float64        `gorm:"type:decimal(12,3);default:0.0" json:"weight_kg"`
	VolumeM3         float64        `gorm:"type:decimal(12,4);default:0.0" json:"volume_m3"`
	ValueInsured     float64        `gorm:"type:decimal(12,2);default:0.0" json:"value_insured"`
	InsuranceFee     float64        `gorm:"type:decimal(12,2);default:0.0" json:"insurance_fee"`
	IsDamaged        bool           `gorm:"default:false" json:"is_damaged"`
	IsLost           bool           `gorm:"default:false" json:"is_lost"`
	Status           string         `gorm:"type:varchar(50);default:'CREATED'" json:"status"`
	LastUpdated      time.Time      `gorm:"autoUpdateTime" json:"last_updated"`
	CreatedAt        time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	Shipment        *ShipmentEntity        `gorm:"foreignKey:ShipmentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"shipment,omitempty"`
	ShippingFee     *ShippingFeeEntity     `gorm:"foreignKey:ShippingFeeID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"shipping_fee,omitempty"`
	ParcelTrackings []ParcelTrackingEntity `gorm:"foreignKey:ParcelID" json:"parcel_trackings,omitempty"`
	ScanLogs        []ScanLogEntity        `gorm:"foreignKey:ParcelID" json:"scan_logs,omitempty"`
}

func (ParcelEntity) TableName() string { return "wells_parcels" }

func (p *ParcelEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return
}
