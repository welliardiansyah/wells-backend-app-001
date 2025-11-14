package vechile

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteVehicle(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewVehicleRepositoryImpl(db)
	//repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewVehicleUsecase(repo)
	handler := NewVehicleHandler(usecase)

	protected := router.Group("/vehicles")
	protected.Use(middleware.AuthMiddleware(maker))
	//protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))

	protected.POST("", handler.CreateVehicle)
	protected.GET("", handler.GetAllVehicles)
	protected.GET("/:id", handler.GetVehicleByID)
	protected.PUT("/:id", handler.UpdateVehicle)
	protected.DELETE("/:id", handler.DeleteVehicle)
}
