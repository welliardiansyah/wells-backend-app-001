package usecases

import (
	"wells-backend/application/dtos"
	"wells-backend/application/mappers"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
)

type SupplierUsecase struct {
	repo repositories.SupplierRepository
}

func NewSupplierUsecase(repo repositories.SupplierRepository) *SupplierUsecase {
	return &SupplierUsecase{repo: repo}
}

func (uc *SupplierUsecase) Create(data dtos.RequestSupplierDto) error {
	supplier := mappers.FromSupplierDto(data)
	return uc.repo.Create(&supplier)
}

func (uc *SupplierUsecase) FindAll() ([]dtos.ResponseSupplierDto, error) {
	suppliers, err := uc.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return mappers.ToSupplierResponses(suppliers), nil
}

func (uc *SupplierUsecase) FindByID(id uuid.UUID) (*dtos.ResponseSupplierDto, error) {
	supplier, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	res := mappers.ToSupplierResponse(supplier)
	return &res, nil
}

func (uc *SupplierUsecase) Update(data dtos.RequestSupplierDto, id uuid.UUID) error {
	supplier, err := uc.repo.FindByID(id)
	if err != nil {
		return err
	}
	supplier.Name = data.Name
	supplier.Phone = data.Phone
	supplier.Email = data.Email
	supplier.Address = data.Address
	return uc.repo.Update(supplier)
}

func (uc *SupplierUsecase) Delete(id uuid.UUID) error {
	return uc.repo.Delete(id)
}

func (uc *SupplierUsecase) ListSuppliers(search string, limit, offset int) ([]dtos.ResponseSupplierDto, int64, error) {
	suppliers, total, err := uc.repo.FindAllWithPagination(search, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	return mappers.ToSupplierResponses(suppliers), total, nil
}
