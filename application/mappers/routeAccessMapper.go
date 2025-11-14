package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

func ToRouteAccessResponse(e *entities.RouteAccessEntities) dtos.RouteAccessResponse {
	return dtos.RouteAccessResponse{
		ID:             e.ID.String(),
		RoutePath:      e.RoutePath,
		HTTPMethod:     e.HTTPMethod,
		RoleName:       e.RoleName,
		PermissionName: e.PermissionName,
	}
}

func ToRouteAccessEntity(dto *dtos.RouteAccessRequestDTO) *entities.RouteAccessEntities {
	return &entities.RouteAccessEntities{
		ID:             uuid.New(),
		RoutePath:      dto.RoutePath,
		HTTPMethod:     dto.HTTPMethod,
		RoleName:       dto.RoleName,
		PermissionName: dto.PermissionName,
	}
}

func ToRouteAccessEntityWithID(id uuid.UUID, dto *dtos.RouteAccessRequestDTO) *entities.RouteAccessEntities {
	return &entities.RouteAccessEntities{
		ID:             id,
		RoutePath:      dto.RoutePath,
		HTTPMethod:     dto.HTTPMethod,
		RoleName:       dto.RoleName,
		PermissionName: dto.PermissionName,
	}
}
