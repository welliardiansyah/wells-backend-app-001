package usecases

import (
	"fmt"
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
)

type ShippingFeeUsecase struct {
	repo repositories.ShippingFeeRepository
}

func NewShippingFeeUsecase(repo repositories.ShippingFeeRepository) *ShippingFeeUsecase {
	return &ShippingFeeUsecase{repo: repo}
}

func (u *ShippingFeeUsecase) CreateShippingFee(req *dtos.ShippingFeeRequestDTO) (*entities.ShippingFeeEntity, error) {
	entity := entities.ShippingFeeEntity{
		Name:       req.Name,
		PricePerKg: req.PricePerKg,
		PricePerM3: req.PricePerM3,
	}
	if err := u.repo.Create(&entity); err != nil {
		return nil, fmt.Errorf("failed to create shipping fee: %w", err)
	}
	return &entity, nil
}

func (u *ShippingFeeUsecase) GetAllShippingFees() ([]entities.ShippingFeeEntity, error) {
	return u.repo.FindAll()
}

func (u *ShippingFeeUsecase) GetShippingFeeByID(id uuid.UUID) (*entities.ShippingFeeEntity, error) {
	return u.repo.FindByID(id)
}

func (u *ShippingFeeUsecase) UpdateShippingFee(id uuid.UUID, req *dtos.ShippingFeeRequestDTO) (*entities.ShippingFeeEntity, error) {
	entity, err := u.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("shipping fee not found: %w", err)
	}

	entity.Name = req.Name
	entity.PricePerKg = req.PricePerKg
	entity.PricePerM3 = req.PricePerM3

	if err := u.repo.Update(entity); err != nil {
		return nil, fmt.Errorf("failed to update shipping fee: %w", err)
	}

	return entity, nil
}

func (u *ShippingFeeUsecase) DeleteShippingFee(id uuid.UUID) error {
	return u.repo.Delete(id)
}
