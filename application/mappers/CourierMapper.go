package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

func ToCourierEntity(dto dtos.CourierCreateDTO) entities.CourierEntity {
	return entities.CourierEntity{
		ID:          uuid.New(),
		Name:        dto.Name,
		PhoneNumber: dto.PhoneNumber,
		Email:       dto.Email,
		IsActive:    dto.IsActive,
		CurrentLat:  dto.CurrentLat,
		CurrentLong: dto.CurrentLong,
	}
}

func ToCourierResponseDTO(entity entities.CourierEntity) *dtos.CourierResponseDTO {
	return &dtos.CourierResponseDTO{
		ID:          entity.ID,
		Name:        entity.Name,
		PhoneNumber: entity.PhoneNumber,
		Email:       entity.Email,
		IsActive:    entity.IsActive,
		CurrentLat:  entity.CurrentLat,
		CurrentLong: entity.CurrentLong,
	}
}

func ToCourierResponseDTOs(entities []entities.CourierEntity) []dtos.CourierResponseDTO {
	var list []dtos.CourierResponseDTO
	for _, e := range entities {
		list = append(list, *ToCourierResponseDTO(e))
	}
	return list
}
