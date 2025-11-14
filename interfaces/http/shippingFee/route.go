package shippingfee

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteShippingFee(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewShippingFeeRepositoryImpl(db)
	//repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewShippingFeeUsecase(repo)
	controller := NewShippingFeeHandler(usecase)

	protected := router.Group("/shippingfees")
	protected.Use(middleware.AuthMiddleware(maker))
	//protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))

	protected.POST("/", controller.Create)
	protected.GET("/", controller.GetAll)
	protected.GET("/:id", controller.GetByID)
	protected.PUT("/:id", controller.Update)
	protected.DELETE("/:id", controller.Delete)
}
