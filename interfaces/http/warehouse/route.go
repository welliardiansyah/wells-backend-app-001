package warehouse

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteWarehouses(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewWarehouseRepositoryImpl(db)
	//repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewWarehouseUsecase(repo)
	controller := NewWarehouseHandler(usecase)

	protected := router.Group("/warehouses")
	protected.Use(middleware.AuthMiddleware(maker))
	//protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))

	protected.POST("", controller.CreateWarehouse)
	protected.GET("/all", controller.GetAllWarehouses)
	protected.GET("/:id", controller.GetWarehouseByID)
	protected.PUT("/:id", controller.UpdateWarehouse)
	protected.DELETE("/:id", controller.DeleteWarehouse)
}
