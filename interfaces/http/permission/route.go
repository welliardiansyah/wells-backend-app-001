package permission

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RoutePermissions(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewPermissionRepositoryImpl(db)
	repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewPermissionUsecase(repo)
	controller := NewPermissionController(usecase)

	protected := router.Group("/permissions")
	protected.Use(middleware.AuthMiddleware(maker))
	protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))

	protected.POST("/create", controller.Create)
	protected.GET("/get/all", controller.FindAll)
	protected.GET("/get/:id", controller.FindByID)
	protected.PUT("/update/:id", controller.Update)
	protected.DELETE("/delete/:id", controller.Delete)
}
