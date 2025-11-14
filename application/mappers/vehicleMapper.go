package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"
)

func ToVehicleResponseDTO(v entities.VehicleEntity) dtos.VehicleResponseDTO {
	return dtos.VehicleResponseDTO{
		ID:          v.ID,
		PlateNumber: v.PlateNumber,
		Type:        v.Type,
		CapacityKg:  v.CapacityKg,
		DriverID:    v.DriverID,
		DriverName:  v.Driver.Name,
		IsActive:    v.IsActive,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}
}

func ToVehicleEntity(dto dtos.VehicleRequestDTO) entities.VehicleEntity {
	return entities.VehicleEntity{
		PlateNumber: dto.PlateNumber,
		Type:        dto.Type,
		CapacityKg:  dto.CapacityKg,
		DriverID:    dto.DriverID,
		IsActive:    dto.IsActive,
	}
}
