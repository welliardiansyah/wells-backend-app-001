package courier

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteCourier(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewCourierRepositoryImpl(db)
	//repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewCourierUsecase(repo)
	controller := NewCourierHandler(usecase)

	protected := router.Group("/couriers")
	protected.Use(middleware.AuthMiddleware(maker))
	//protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))

	protected.POST("", controller.CreateCourier)
	protected.GET("", controller.GetAllCouriers)
	protected.GET("/:id", controller.GetCourierByID)
	protected.PUT("/:id", controller.UpdateCourier)
	protected.DELETE("/:id", controller.DeleteCourier)
}
