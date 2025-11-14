package mappers

import (
	"time"
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"
)

func ToSupplierResponse(s *entities.SupplierEntity) dtos.ResponseSupplierDto {
	var deletedAt *time.Time
	if !s.DeletedAt.Time.IsZero() {
		deletedAt = &s.DeletedAt.Time
	}
	return dtos.ResponseSupplierDto{
		ID:        s.ID.String(),
		Name:      s.Name,
		Phone:     s.Phone,
		Email:     s.Email,
		Address:   s.Address,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
		DeletedAt: deletedAt,
	}
}

func ToSupplierResponses(suppliers []entities.SupplierEntity) []dtos.ResponseSupplierDto {
	res := make([]dtos.ResponseSupplierDto, len(suppliers))
	for i, s := range suppliers {
		res[i] = ToSupplierResponse(&s)
	}
	return res
}

func FromSupplierDto(dto dtos.RequestSupplierDto) entities.SupplierEntity {
	return entities.SupplierEntity{
		Name:    dto.Name,
		Phone:   dto.Phone,
		Email:   dto.Email,
		Address: dto.Address,
	}
}
