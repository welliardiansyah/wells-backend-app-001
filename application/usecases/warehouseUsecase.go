package usecases

import (
	"wells-backend/application/dtos"
	"wells-backend/application/mappers"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
)

type WarehouseUsecase struct {
	repo repositories.WarehouseRepository
}

func NewWarehouseUsecase(repo repositories.WarehouseRepository) *WarehouseUsecase {
	return &WarehouseUsecase{repo: repo}
}

func (u *WarehouseUsecase) CreateWarehouse(req dtos.CreateWarehouseRequest) (*dtos.WarehouseResponse, error) {
	entity := mappers.ToWarehouseEntity(req)
	if err := u.repo.Create(entity); err != nil {
		return nil, err
	}
	return mappers.ToWarehouseResponse(entity), nil
}

func (u *WarehouseUsecase) GetAllWarehouses() ([]*dtos.WarehouseResponse, error) {
	warehouses, err := u.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return mappers.ToWarehouseResponses(warehouses), nil
}

func (u *WarehouseUsecase) GetWarehouseByID(id uuid.UUID) (*dtos.WarehouseResponse, error) {
	entity, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return mappers.ToWarehouseResponse(entity), nil
}

func (u *WarehouseUsecase) UpdateWarehouse(id uuid.UUID, req dtos.UpdateWarehouseRequest) (*dtos.WarehouseResponse, error) {
	entity, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	mappers.UpdateEntityFromDTO(entity, req)

	if err := u.repo.Update(entity); err != nil {
		return nil, err
	}
	return mappers.ToWarehouseResponse(entity), nil
}

func (u *WarehouseUsecase) DeleteWarehouse(id uuid.UUID) error {
	return u.repo.Delete(id)
}

func (u *WarehouseUsecase) GetAllWarehousesWithPagination(search string, page, limit int) (*dtos.WarehouseListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit
	warehouses, total, err := u.repo.FindAllWithPagination(search, limit, offset)
	if err != nil {
		return nil, err
	}

	totalPages := 0
	if limit > 0 && total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	response := &dtos.WarehouseListResponse{
		Warehouses: mappers.ToWarehouseResponses(warehouses),
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	return response, nil
}
