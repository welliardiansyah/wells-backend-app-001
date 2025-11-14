package persistence

import (
	"errors"
	"time"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ParcelRepositoryImpl struct {
	db *gorm.DB
}

func NewParcelRepositoryImpl(db *gorm.DB) repositories.ParcelRepository {
	return &ParcelRepositoryImpl{db: db}
}

func (r *ParcelRepositoryImpl) Create(p *entities.ParcelEntity) error {
	if p.ID == uuid.Nil {
		p.BeforeCreate(r.db)
	}
	return r.db.Create(p).Error
}

func (r *ParcelRepositoryImpl) FindAll() ([]entities.ParcelEntity, error) {
	var parcels []entities.ParcelEntity
	err := r.db.
		Preload("Shipment").
		Preload("ShippingFee").
		Preload("ParcelTrackings").
		Preload("ScanLogs").
		Find(&parcels).Error
	if err != nil {
		return nil, err
	}
	return parcels, nil
}

func (r *ParcelRepositoryImpl) FindByID(id uuid.UUID) (*entities.ParcelEntity, error) {
	var parcel entities.ParcelEntity
	err := r.db.
		Preload("Shipment").
		Preload("ShippingFee").
		Preload("ParcelTrackings").
		Preload("ScanLogs").
		First(&parcel, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("parcel not found")
		}
		return nil, err
	}
	return &parcel, nil
}

func (r *ParcelRepositoryImpl) FindByTracking(trackingNumber string) (*entities.ParcelEntity, error) {
	var parcel entities.ParcelEntity
	err := r.db.
		Preload("Shipment").
		Preload("ShippingFee").
		Preload("ParcelTrackings").
		Preload("ScanLogs").
		First(&parcel, "tracking_number = ?", trackingNumber).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("parcel not found")
		}
		return nil, err
	}
	return &parcel, nil
}

func (r *ParcelRepositoryImpl) Update(p *entities.ParcelEntity) error {
	if p.ID == uuid.Nil {
		return errors.New("invalid parcel ID")
	}
	updates := map[string]interface{}{
		"shipment_id":        p.ShipmentID,
		"sender_name":        p.SenderName,
		"receiver_name":      p.ReceiverName,
		"receiver_phone":     p.ReceiverPhone,
		"origin_lat":         p.OriginLat,
		"origin_long":        p.OriginLong,
		"dest_lat":           p.DestLat,
		"dest_long":          p.DestLong,
		"weight_kg":          p.WeightKg,
		"volume_m3":          p.VolumeM3,
		"value_insured":      p.ValueInsured,
		"insurance_fee":      p.InsuranceFee,
		"shipping_fee_id":    p.ShippingFeeID,
		"shipping_fee_value": p.ShippingFeeValue,
		"barcode":            p.Barcode,
		"qr_code_url":        p.QRCodeURL,
		"qr_code_base64":     p.QRCodeBase64,
		"label_path":         p.LabelPath,
		"updated_at":         time.Now(),
	}
	return r.db.Model(&entities.ParcelEntity{}).
		Where("id = ?", p.ID).
		Updates(updates).Error
}

func (r *ParcelRepositoryImpl) Delete(id uuid.UUID) error {
	tx := r.db.Begin()
	var parcel entities.ParcelEntity
	if err := tx.First(&parcel, "id = ?", id).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("parcel not found")
		}
		return err
	}
	if err := tx.Delete(&parcel).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func (r *ParcelRepositoryImpl) GetLastTrackingNumber() (string, error) {
	var lastTracking string
	err := r.db.Session(&gorm.Session{PrepareStmt: false}).
		Model(&entities.ParcelEntity{}).
		Select("tracking_number").
		Order("created_at DESC").
		Limit(1).
		Scan(&lastTracking).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}

	return lastTracking, nil
}
