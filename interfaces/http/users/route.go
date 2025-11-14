package users

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/config"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteUsers(db *gorm.DB, router *gin.RouterGroup, cfg *config.Config, maker security.Maker) {
	repo := persistence.NewUserRepository(db)
	repoRole := persistence.NewRoleRepositoryImpl(db)
	repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewUserUsecase(repo, repoRole, cfg, maker)
	controller := NewUserController(usecase)

	// Public routes
	router.POST("/users/register", controller.Register)
	router.POST("/users/login", controller.Login)

	// Protected routes
	protected := router.Group("/users")
	protected.Use(middleware.AuthMiddleware(maker))

	protected.GET("/profile", controller.GetProfile)
	protected.PUT("/profile", controller.UpdateProfile)
	
	protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))
	protected.GET("/", controller.GetUsers)
	protected.GET("/:id", controller.GetUserByID)
	protected.PUT("/:id", controller.UpdateUser)
	protected.DELETE("/:id", controller.DeleteUser)
	protected.POST("/logout", controller.Logout)
}
