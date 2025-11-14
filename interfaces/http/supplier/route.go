package supplier

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteSupplier(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewSupplierRepositoryImpl(db)
	repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewSupplierUsecase(repo)
	controller := NewSupplierHandler(usecase)

	protected := router.Group("/supplier")
	protected.Use(middleware.AuthMiddleware(maker))
	protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))

	protected.POST("/", controller.CreateSupplier)
	protected.GET("/", controller.GetSuppliers)
	protected.GET("/:id", controller.GetSupplierByID)
	protected.PUT("/:id", controller.UpdateSupplier)
	protected.DELETE("/:id", controller.DeleteSupplier)
	protected.GET("/list", controller.ListSuppliers)
}
