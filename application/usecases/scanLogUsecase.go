package usecases

import (
	"fmt"
	"time"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
)

type ScanLogUsecase struct {
	scanRepo     repositories.ScanLogRepository
	trackingRepo repositories.ParcelTrackingRepository
	parcelRepo   repositories.ParcelRepository
}

func NewScanLogUsecase(
	scanRepo repositories.ScanLogRepository,
	trackingRepo repositories.ParcelTrackingRepository,
	parcelRepo repositories.ParcelRepository,
) *ScanLogUsecase {
	return &ScanLogUsecase{
		scanRepo:     scanRepo,
		trackingRepo: trackingRepo,
		parcelRepo:   parcelRepo,
	}
}

func (u *ScanLogUsecase) CreateScanLog(s *entities.ScanLogEntity) error {
	if s.ParcelID == uuid.Nil || s.ScannedByID == uuid.Nil {
		return fmt.Errorf("ParcelID dan ScannedByID wajib diisi")
	}

	parcel, err := u.parcelRepo.FindByID(s.ParcelID)
	if err != nil {
		return fmt.Errorf("parcel tidak ditemukan: %w", err)
	}

	if err := u.scanRepo.Create(s); err != nil {
		return fmt.Errorf("gagal membuat scan log: %w", err)
	}

	tracking := &entities.ParcelTrackingEntity{
		ID:        uuid.New(),
		ParcelID:  s.ParcelID,
		Status:    s.ScanType,
		Latitude:  s.Latitude,
		Longitude: s.Longitude,
		Note:      s.Remarks,
		ScannedBy: &s.ScannedByID,
		Timestamp: time.Now(),
	}

	if err := u.trackingRepo.Create(tracking); err != nil {
		return fmt.Errorf("gagal membuat parcel tracking: %w", err)
	}

	parcel.Status = s.ScanType
	if err := u.parcelRepo.Update(parcel); err != nil {
		return fmt.Errorf("gagal memperbarui status parcel: %w", err)
	}

	return nil
}

func (u *ScanLogUsecase) GetScanLogsByType(scanType string) ([]entities.ScanLogEntity, error) {
	all, err := u.scanRepo.FindAll()
	if err != nil {
		return nil, err
	}

	var filtered []entities.ScanLogEntity
	for _, log := range all {
		if log.ScanType == scanType {
			filtered = append(filtered, log)
		}
	}
	return filtered, nil
}

func (u *ScanLogUsecase) GetAllScanLogs() ([]entities.ScanLogEntity, error) {
	return u.scanRepo.FindAll()
}

func (u *ScanLogUsecase) GetScanLogByID(id uuid.UUID) (*entities.ScanLogEntity, error) {
	return u.scanRepo.FindByID(id)
}

func (u *ScanLogUsecase) UpdateScanLog(s *entities.ScanLogEntity) error {
	if err := u.scanRepo.Update(s); err != nil {
		return fmt.Errorf("gagal update scan log: %w", err)
	}

	tracking := &entities.ParcelTrackingEntity{
		ID:        uuid.New(),
		ParcelID:  s.ParcelID,
		Status:    s.ScanType,
		Latitude:  s.Latitude,
		Longitude: s.Longitude,
		Note:      s.Remarks,
		ScannedBy: &s.ScannedByID,
		Timestamp: time.Now(),
	}

	if err := u.trackingRepo.Create(tracking); err != nil {
		return fmt.Errorf("gagal update tracking parcel: %w", err)
	}

	return nil
}

func (u *ScanLogUsecase) DeleteScanLog(id uuid.UUID) error {
	return u.scanRepo.Delete(id)
}
