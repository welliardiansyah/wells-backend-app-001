package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SupplierEntity struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Name      string         `gorm:"column:name;type:varchar(100);uniqueIndex:idx_role_name;not null" json:"name"`
	Phone     string         `gorm:"column:phone;type:varchar(100);uniqueIndex:idx_role_name" json:"phone"`
	Email     string         `gorm:"column:email;type:varchar(100);uniqueIndex:idx_role_name" json:"email"`
	Address   string         `gorm:"column:address;type:varchar(100);uniqueIndex:idx_role_name" json:"address"`
	CreatedAt time.Time      `gorm:"index:idx_role_created_at" json:"created_at"`
	UpdatedAt time.Time      `gorm:"index:idx_role_updated_at" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index:idx_role_deleted_at" json:"deleted_at,omitempty"`
}

func (SupplierEntity) TableName() string {
	return "wells_suppliers"
}

func (r *SupplierEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return
}
