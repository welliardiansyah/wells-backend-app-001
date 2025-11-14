package migrate

import (
	"fmt"
	"strings"
	"wells-backend/domain/entities"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	models := []interface{}{
		&entities.UserEntity{},
		&entities.RoleEntity{},
		&entities.PermissionEntity{},
		&entities.RouteAccessEntities{},
		&entities.PathRouteEntities{},
		&entities.SupplierEntity{},
		&entities.WarehouseEntity{},
		&entities.ParcelEntity{},
		&entities.ParcelTrackingEntity{},
		&entities.ShipmentEntity{},
		&entities.ScanLogEntity{},
		&entities.VehicleEntity{},
		&entities.CourierEntity{},
	}

	for _, model := range models {
		tableName := db.NamingStrategy.TableName(fmt.Sprintf("%T", model))

		fmt.Printf("🛠️  Memeriksa atau membuat tabel: %s...\n", tableName)

		if err := db.AutoMigrate(model); err != nil {
			if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "42P07") {
				fmt.Printf("⚠️  Constraint/index sudah ada, dilewati untuk model: %T\n", model)
				continue
			}
			return fmt.Errorf("❌ Gagal migrasi untuk %T: %w", model, err)
		}

		fmt.Printf("✅ Migrasi berhasil untuk model: %T\n", model)
	}

	fmt.Println("🚀 Semua migrasi selesai tanpa error fatal!")
	return nil
}
