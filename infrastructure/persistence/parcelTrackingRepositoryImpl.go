package persistence

import (
	"errors"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ParcelTrackingRepositoryImpl struct {
	db *gorm.DB
}

func NewParcelTrackingRepositoryImpl(db *gorm.DB) repositories.ParcelTrackingRepository {
	return &ParcelTrackingRepositoryImpl{db: db}
}

func (r *ParcelTrackingRepositoryImpl) Create(t *entities.ParcelTrackingEntity) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return r.db.Create(t).Error
}

func (r *ParcelTrackingRepositoryImpl) BulkInsert(trackings []entities.ParcelTrackingEntity) error {
	for i := range trackings {
		if trackings[i].ID == uuid.Nil {
			trackings[i].ID = uuid.New()
		}
	}
	return r.db.Create(&trackings).Error
}

func (r *ParcelTrackingRepositoryImpl) FindAll() ([]entities.ParcelTrackingEntity, error) {
	var trackings []entities.ParcelTrackingEntity
	err := r.db.Preload("Parcel").Preload("Courier").Order("created_at DESC").Find(&trackings).Error
	return trackings, err
}

func (r *ParcelTrackingRepositoryImpl) FindByID(id uuid.UUID) (*entities.ParcelTrackingEntity, error) {
	var tracking entities.ParcelTrackingEntity
	err := r.db.Preload("Parcel").Preload("Courier").First(&tracking, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &tracking, err
}

func (r *ParcelTrackingRepositoryImpl) FindByParcelID(parcelID uuid.UUID) ([]entities.ParcelTrackingEntity, error) {
	var trackings []entities.ParcelTrackingEntity
	err := r.db.Preload("Parcel").Preload("Courier").Where("parcel_id = ?", parcelID).
		Order("created_at DESC").Find(&trackings).Error
	return trackings, err
}

func (r *ParcelTrackingRepositoryImpl) Update(t *entities.ParcelTrackingEntity) error {
	return r.db.Save(t).Error
}

func (r *ParcelTrackingRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.ParcelTrackingEntity{}, "id = ?", id).Error
}
