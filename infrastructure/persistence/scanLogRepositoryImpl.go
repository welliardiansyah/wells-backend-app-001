package persistence

import (
	"fmt"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ScanLogRepositoryImpl struct {
	db *gorm.DB
}

func NewScanLogRepositoryImpl(db *gorm.DB) repositories.ScanLogRepository {
	return &ScanLogRepositoryImpl{db: db}
}

func (r *ScanLogRepositoryImpl) Create(s *entities.ScanLogEntity) error {
	var count int64

	if err := r.db.Model(&entities.ParcelEntity{}).Where("id = ?", s.ParcelID).Count(&count).Error; err != nil || count == 0 {
		return fmt.Errorf("parcel_id tidak ditemukan di wells_parcels")
	}

	if err := r.db.Model(&entities.CourierEntity{}).Where("id = ?", s.ScannedByID).Count(&count).Error; err != nil || count == 0 {
		return fmt.Errorf("scanned_by_id tidak ditemukan di wells_couriers")
	}

	if s.WarehouseID != nil {
		if err := r.db.Model(&entities.WarehouseEntity{}).Where("id = ?", s.WarehouseID).Count(&count).Error; err != nil || count == 0 {
			return fmt.Errorf("warehouse_id tidak ditemukan di wells_warehouses")
		}
	}

	return r.db.Create(s).Error
}

func (r *ScanLogRepositoryImpl) FindAll() ([]entities.ScanLogEntity, error) {
	var scanLogs []entities.ScanLogEntity
	err := r.db.
		Preload("Parcel").
		Preload("Warehouse").
		Preload("Courier").
		Find(&scanLogs).Error
	return scanLogs, err
}

func (r *ScanLogRepositoryImpl) FindByID(id uuid.UUID) (*entities.ScanLogEntity, error) {
	var scanLog entities.ScanLogEntity
	err := r.db.
		Preload("Parcel").
		Preload("Warehouse").
		Preload("Courier").
		First(&scanLog, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &scanLog, nil
}

func (r *ScanLogRepositoryImpl) Update(s *entities.ScanLogEntity) error {
	return r.db.Save(s).Error
}

func (r *ScanLogRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.ScanLogEntity{}, "id = ?", id).Error
}
