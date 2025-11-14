package persistence

import (
	"errors"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShippingFeeRepositoryImpl struct {
	db *gorm.DB
}

func NewShippingFeeRepositoryImpl(db *gorm.DB) repositories.ShippingFeeRepository {
	return &ShippingFeeRepositoryImpl{db: db}
}

func (r *ShippingFeeRepositoryImpl) Create(fee *entities.ShippingFeeEntity) error {
	if fee.ID == uuid.Nil {
		fee.BeforeCreate(r.db)
	}
	return r.db.Create(fee).Error
}

func (r *ShippingFeeRepositoryImpl) FindAll() ([]entities.ShippingFeeEntity, error) {
	var fees []entities.ShippingFeeEntity
	if err := r.db.Find(&fees).Error; err != nil {
		return nil, err
	}
	return fees, nil
}

func (r *ShippingFeeRepositoryImpl) FindByID(id uuid.UUID) (*entities.ShippingFeeEntity, error) {
	var fee entities.ShippingFeeEntity
	if err := r.db.First(&fee, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("shipping fee not found")
		}
		return nil, err
	}
	return &fee, nil
}

func (r *ShippingFeeRepositoryImpl) Update(fee *entities.ShippingFeeEntity) error {
	if fee.ID == uuid.Nil {
		return errors.New("invalid shipping fee ID")
	}
	return r.db.Model(&entities.ShippingFeeEntity{}).Where("id = ?", fee.ID).Updates(fee).Error
}

func (r *ShippingFeeRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.ShippingFeeEntity{}, "id = ?", id).Error
}
