package pathRoute

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RoutePathRoute(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewPathRouteRepositoryImpl(db)
	repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewPathRouteUsecase(repo)
	controller := NewPathRouteHandler(usecase)

	// Protected route group
	protected := router.Group("/path-route")
	protected.Use(middleware.AuthMiddleware(maker))
	protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))

	protected.GET("", controller.GetAllRoutes)
}
