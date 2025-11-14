package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"
)

func ToWarehouseEntity(dto dtos.CreateWarehouseRequest) *entities.WarehouseEntity {
	return &entities.WarehouseEntity{
		Name:       dto.Name,
		Code:       dto.Code,
		Address:    dto.Address,
		City:       dto.City,
		Latitude:   dto.Latitude,
		Longitude:  dto.Longitude,
		CapacityM3: dto.CapacityM3,
		UsedM3:     dto.UsedM3,
	}
}

func ToWarehouseEntityFromUpdate(dto dtos.UpdateWarehouseRequest, id string) *entities.WarehouseEntity {
	uuid := entities.ParseUUID(id)
	return &entities.WarehouseEntity{
		ID:         uuid,
		Name:       dto.Name,
		Code:       dto.Code,
		Address:    dto.Address,
		City:       dto.City,
		Latitude:   dto.Latitude,
		Longitude:  dto.Longitude,
		CapacityM3: dto.CapacityM3,
		UsedM3:     dto.UsedM3,
	}
}

func ToWarehouseResponse(entity *entities.WarehouseEntity) *dtos.WarehouseResponse {
	if entity == nil {
		return nil
	}

	return &dtos.WarehouseResponse{
		ID:         entity.ID,
		Name:       entity.Name,
		Code:       entity.Code,
		Address:    entity.Address,
		City:       entity.City,
		Latitude:   entity.Latitude,
		Longitude:  entity.Longitude,
		CapacityM3: entity.CapacityM3,
		UsedM3:     entity.UsedM3,
		CreatedAt:  entity.CreatedAt,
		UpdatedAt:  entity.UpdatedAt,
	}
}

func ToWarehouseResponses(entities []entities.WarehouseEntity) []*dtos.WarehouseResponse {
	responses := make([]*dtos.WarehouseResponse, len(entities))
	for i, entity := range entities {
		responses[i] = ToWarehouseResponse(&entity)
	}
	return responses
}

func ToWarehouseSummaryResponse(entity *entities.WarehouseEntity) *dtos.WarehouseSummaryResponse {
	if entity == nil {
		return nil
	}

	return &dtos.WarehouseSummaryResponse{
		ID:         entity.ID,
		Name:       entity.Name,
		Code:       entity.Code,
		City:       entity.City,
		CapacityM3: entity.CapacityM3,
		UsedM3:     entity.UsedM3,
	}
}

func ToWarehouseSummaryResponses(entities []entities.WarehouseEntity) []*dtos.WarehouseSummaryResponse {
	responses := make([]*dtos.WarehouseSummaryResponse, len(entities))
	for i, entity := range entities {
		responses[i] = ToWarehouseSummaryResponse(&entity)
	}
	return responses
}

func ToWarehouseListResponse(warehouses []entities.WarehouseEntity, total int64, page, limit int) *dtos.WarehouseListResponse {
	totalPages := 0
	if limit > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return &dtos.WarehouseListResponse{
		Warehouses: ToWarehouseResponses(warehouses),
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}
}

func UpdateEntityFromDTO(entity *entities.WarehouseEntity, dto dtos.UpdateWarehouseRequest) {
	entity.Name = dto.Name
	entity.Code = dto.Code
	entity.Address = dto.Address
	entity.City = dto.City
	entity.Latitude = dto.Latitude
	entity.Longitude = dto.Longitude
	entity.CapacityM3 = dto.CapacityM3
	entity.UsedM3 = dto.UsedM3
}
