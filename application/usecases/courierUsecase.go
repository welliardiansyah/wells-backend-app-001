package usecases

import (
	"wells-backend/application/dtos"
	"wells-backend/application/mappers"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
)

type CourierUsecase struct {
	repo repositories.CourierRepository
}

func NewCourierUsecase(repo repositories.CourierRepository) *CourierUsecase {
	return &CourierUsecase{repo: repo}
}

func (uc *CourierUsecase) CreateCourier(dto dtos.CourierCreateDTO) (*dtos.CourierResponseDTO, error) {
	entity := mappers.ToCourierEntity(dto)
	if err := uc.repo.Create(&entity); err != nil {
		return nil, err
	}
	return mappers.ToCourierResponseDTO(entity), nil
}

func (uc *CourierUsecase) GetAllCouriers() ([]dtos.CourierResponseDTO, error) {
	couriers, err := uc.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return mappers.ToCourierResponseDTOs(couriers), nil
}

func (uc *CourierUsecase) GetCourierByID(id uuid.UUID) (*dtos.CourierResponseDTO, error) {
	courier, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return mappers.ToCourierResponseDTO(*courier), nil
}

func (uc *CourierUsecase) UpdateCourier(id uuid.UUID, dto dtos.CourierUpdateDTO) (*dtos.CourierResponseDTO, error) {
	courier, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	courier.Name = dto.Name
	courier.PhoneNumber = dto.PhoneNumber
	courier.Email = dto.Email
	courier.IsActive = dto.IsActive

	if err := uc.repo.Update(courier); err != nil {
		return nil, err
	}

	return mappers.ToCourierResponseDTO(*courier), nil
}

func (uc *CourierUsecase) DeleteCourier(id uuid.UUID) error {
	return uc.repo.Delete(id)
}
