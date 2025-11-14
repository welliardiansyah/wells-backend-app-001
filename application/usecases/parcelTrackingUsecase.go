package usecases

import (
	"errors"

	"wells-backend/application/dtos"
	"wells-backend/application/mappers"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ParcelTrackingUsecase struct {
	db           *gorm.DB
	trackingRepo repositories.ParcelTrackingRepository
	parcelRepo   repositories.ParcelRepository
}

func NewParcelTrackingUsecase(db *gorm.DB, trackingRepo repositories.ParcelTrackingRepository, parcelRepo repositories.ParcelRepository) *ParcelTrackingUsecase {
	return &ParcelTrackingUsecase{
		db:           db,
		trackingRepo: trackingRepo,
		parcelRepo:   parcelRepo,
	}
}

func (u *ParcelTrackingUsecase) CreateTracking(input *dtos.ParcelTrackingCreateUpdateDTO) (*dtos.ParcelTrackingResponseDTO, error) {
	entity := mappers.ToParcelTrackingEntity(input)

	err := u.db.Transaction(func(tx *gorm.DB) error {
		if err := u.trackingRepo.Create(entity); err != nil {
			return err
		}

		parcel, err := u.parcelRepo.FindByID(entity.ParcelID)
		if err != nil {
			return err
		}
		if parcel == nil {
			return errors.New("parcel not found")
		}

		parcel.Status = entity.Status
		return tx.Save(parcel).Error
	})

	if err != nil {
		return nil, err
	}

	return mappers.ToParcelTrackingResponseDTO(entity), nil
}

func (u *ParcelTrackingUsecase) FindAll() ([]dtos.ParcelTrackingResponseDTO, error) {
	data, err := u.trackingRepo.FindAll()
	if err != nil {
		return nil, err
	}
	return mappers.ToParcelTrackingResponseList(data), nil
}

func (u *ParcelTrackingUsecase) FindByID(id uuid.UUID) (*dtos.ParcelTrackingResponseDTO, error) {
	data, err := u.trackingRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	return mappers.ToParcelTrackingResponseDTO(data), nil
}

func (u *ParcelTrackingUsecase) FindByParcelID(parcelID uuid.UUID) ([]dtos.ParcelTrackingResponseDTO, error) {
	data, err := u.trackingRepo.FindByParcelID(parcelID)
	if err != nil {
		return nil, err
	}
	return mappers.ToParcelTrackingResponseList(data), nil
}

func (u *ParcelTrackingUsecase) UpdateTracking(id uuid.UUID, input *dtos.ParcelTrackingCreateUpdateDTO) (*dtos.ParcelTrackingResponseDTO, error) {
	entity := mappers.ToParcelTrackingEntity(input)
	entity.ID = id

	err := u.db.Transaction(func(tx *gorm.DB) error {
		if err := u.trackingRepo.Update(entity); err != nil {
			return err
		}

		parcel, err := u.parcelRepo.FindByID(entity.ParcelID)
		if err != nil {
			return err
		}
		if parcel == nil {
			return errors.New("parcel not found")
		}

		parcel.Status = entity.Status
		return tx.Save(parcel).Error
	})

	if err != nil {
		return nil, err
	}

	return mappers.ToParcelTrackingResponseDTO(entity), nil
}

func (u *ParcelTrackingUsecase) DeleteTracking(id uuid.UUID) error {
	return u.trackingRepo.Delete(id)
}
