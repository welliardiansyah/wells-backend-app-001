package dtos

import (
	"time"

	"github.com/google/uuid"
)

type ParcelRequestDTO struct {
	TrackingNumber   string     `json:"tracking_number"`
	Barcode          string     `json:"barcode"`
	ShipmentID       *uuid.UUID `json:"shipment_id,omitempty"`
	SenderName       string     `json:"sender_name" binding:"required"`
	SenderPhone      string     `json:"sender_phone" binding:"required"`
	SenderAddress    string     `json:"sender_address,omitempty"`
	SenderCity       string     `json:"sender_city,omitempty"`
	SenderProvince   string     `json:"sender_province,omitempty"`
	SenderCountry    string     `json:"sender_country,omitempty"`
	ReceiverName     string     `json:"receiver_name" binding:"required"`
	ReceiverPhone    string     `json:"receiver_phone"`
	ReceiverAddress  string     `json:"receiver_address,omitempty"`
	ReceiverCity     string     `json:"receiver_city,omitempty"`
	ReceiverProvince string     `json:"receiver_province,omitempty"`
	ReceiverCountry  string     `json:"receiver_country,omitempty"`
	OriginLat        *float64   `json:"origin_lat,omitempty"`
	OriginLong       *float64   `json:"origin_long,omitempty"`
	DestLat          *float64   `json:"dest_lat,omitempty"`
	DestLong         *float64   `json:"dest_long,omitempty"`
	WeightKg         float64    `json:"weight_kg"`
	VolumeM3         float64    `json:"volume_m3"`
	ValueInsured     float64    `json:"value_insured"`
	InsuranceFee     float64    `json:"insurance_fee"`
	ShippingFeeID    *uuid.UUID `json:"shipping_fee_id,omitempty"`
}

type UpdateParcelRequestDTO struct {
	SenderName       string `json:"sender_name"`
	SenderPhone      string `json:"sender_phone"`
	SenderAddress    string `json:"sender_address,omitempty"`
	SenderCity       string `json:"sender_city,omitempty"`
	SenderProvince   string `json:"sender_province,omitempty"`
	SenderCountry    string `json:"sender_country,omitempty"`
	ReceiverName     string `json:"receiver_name"`
	ReceiverPhone    string `json:"receiver_phone"`
	ReceiverAddress  string `json:"receiver_address,omitempty"`
	ReceiverCity     string `json:"receiver_city,omitempty"`
	ReceiverProvince string `json:"receiver_province,omitempty"`
	ReceiverCountry  string `json:"receiver_country,omitempty"`
	Status           string `json:"status"`
	IsDamaged        bool   `json:"is_damaged"`
	IsLost           bool   `json:"is_lost"`
}

type ParcelResponseDTO struct {
	ID               uuid.UUID                   `json:"id"`
	TrackingNumber   string                      `json:"tracking_number"`
	Barcode          string                      `json:"barcode"`
	QRCodeURL        string                      `json:"qr_code_url"`
	QRCodeBase64     string                      `json:"qr_code_base64,omitempty"`
	LabelPath        string                      `json:"label_path"`
	SenderName       string                      `json:"sender_name"`
	SenderPhone      string                      `json:"sender_phone"`
	SenderAddress    string                      `json:"sender_address,omitempty"`
	SenderCity       string                      `json:"sender_city,omitempty"`
	SenderProvince   string                      `json:"sender_province,omitempty"`
	SenderCountry    string                      `json:"sender_country,omitempty"`
	ReceiverName     string                      `json:"receiver_name"`
	ReceiverPhone    string                      `json:"receiver_phone"`
	ReceiverAddress  string                      `json:"receiver_address,omitempty"`
	ReceiverCity     string                      `json:"receiver_city,omitempty"`
	ReceiverProvince string                      `json:"receiver_province,omitempty"`
	ReceiverCountry  string                      `json:"receiver_country,omitempty"`
	Status           string                      `json:"status"`
	IsDamaged        bool                        `json:"is_damaged"`
	IsLost           bool                        `json:"is_lost"`
	WeightKg         float64                     `json:"weight_kg"`
	VolumeM3         float64                     `json:"volume_m3"`
	ValueInsured     float64                     `json:"value_insured"`
	InsuranceFee     float64                     `json:"insurance_fee"`
	ShipmentID       *uuid.UUID                  `json:"shipment_id,omitempty"`
	ShippingFeeID    *uuid.UUID                  `json:"shipping_fee_id,omitempty"`
	ShippingFeeValue float64                     `json:"shipping_fee_value"`
	TotalFee         float64                     `json:"total_fee"`
	Shipment         *ShipmentResponse           `json:"shipment,omitempty"`
	ShippingFee      *ShippingFeeRequestDTO      `json:"shipping_fee,omitempty"`
	ParcelTrackings  []ParcelTrackingResponseDTO `json:"parcel_trackings,omitempty"`
	ScanLogs         []ScanLogResponse           `json:"scan_logs,omitempty"`
	CreatedAt        time.Time                   `json:"created_at"`
	UpdatedAt        time.Time                   `json:"updated_at"`
}
