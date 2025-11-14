package usecases

import (
	"errors"
	"time"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
)

type VehicleUsecase struct {
	repo repositories.VehicleRepository
}

func NewVehicleUsecase(repo repositories.VehicleRepository) *VehicleUsecase {
	return &VehicleUsecase{repo: repo}
}

func (u *VehicleUsecase) CreateVehicle(vehicle *entities.VehicleEntity) error {
	if vehicle.PlateNumber == "" {
		return errors.New("nomor plat kendaraan wajib diisi")
	}
	if vehicle.Type == "" {
		return errors.New("tipe kendaraan wajib diisi")
	}
	if vehicle.DriverID == uuid.Nil {
		return errors.New("driver ID wajib diisi")
	}

	vehicle.CreatedAt = time.Now()
	vehicle.UpdatedAt = time.Now()
	vehicle.IsActive = true

	return u.repo.Create(vehicle)
}

func (u *VehicleUsecase) GetAllVehicles() ([]entities.VehicleEntity, error) {
	return u.repo.FindAll()
}

func (u *VehicleUsecase) GetVehicleByID(id uuid.UUID) (*entities.VehicleEntity, error) {
	vehicle, err := u.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("kendaraan tidak ditemukan")
	}
	return vehicle, nil
}

func (u *VehicleUsecase) UpdateVehicle(vehicle *entities.VehicleEntity) error {
	existing, err := u.repo.FindByID(vehicle.ID)
	if err != nil {
		return errors.New("kendaraan tidak ditemukan")
	}

	existing.PlateNumber = vehicle.PlateNumber
	existing.Type = vehicle.Type
	existing.CapacityKg = vehicle.CapacityKg
	existing.DriverID = vehicle.DriverID
	existing.IsActive = vehicle.IsActive
	existing.UpdatedAt = time.Now()

	return u.repo.Update(existing)
}

func (u *VehicleUsecase) DeleteVehicle(id uuid.UUID) error {
	_, err := u.repo.FindByID(id)
	if err != nil {
		return errors.New("kendaraan tidak ditemukan")
	}
	return u.repo.Delete(id)
}
