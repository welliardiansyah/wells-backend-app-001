package repositories

import "wells-backend/domain/entities"
import "github.com/google/uuid"

type ShippingFeeRepository interface {
	Create(fee *entities.ShippingFeeEntity) error
	FindAll() ([]entities.ShippingFeeEntity, error)
	FindByID(id uuid.UUID) (*entities.ShippingFeeEntity, error)
	Update(fee *entities.ShippingFeeEntity) error
	Delete(id uuid.UUID) error
}
