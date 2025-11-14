package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

func ToParcelTrackingEntity(dto *dtos.ParcelTrackingCreateUpdateDTO) *entities.ParcelTrackingEntity {
	return &entities.ParcelTrackingEntity{
		ParcelID:  dto.ParcelID,
		Status:    dto.Status,
		Latitude:  dto.Latitude,
		Longitude: dto.Longitude,
		Note:      dto.Note,
		ScannedBy: dto.ScannedBy,
	}
}

func ToParcelTrackingResponseDTO(entity *entities.ParcelTrackingEntity) *dtos.ParcelTrackingResponseDTO {
	dto := &dtos.ParcelTrackingResponseDTO{
		ID:        entity.ID,
		ParcelID:  entity.ParcelID,
		Status:    entity.Status,
		Latitude:  entity.Latitude,
		Longitude: entity.Longitude,
		Note:      entity.Note,
		ScannedBy: entity.ScannedBy,
		Timestamp: entity.Timestamp,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}

	if entity.Parcel.ID != uuid.Nil {
		dto.ParcelCode = entity.Parcel.TrackingNumber
	}
	if entity.Courier != nil {
		dto.Courier = entity.Courier.Name
	}

	return dto
}

func ToParcelTrackingResponseList(entities []entities.ParcelTrackingEntity) []dtos.ParcelTrackingResponseDTO {
	list := make([]dtos.ParcelTrackingResponseDTO, len(entities))
	for i, e := range entities {
		list[i] = *ToParcelTrackingResponseDTO(&e)
	}
	return list
}
