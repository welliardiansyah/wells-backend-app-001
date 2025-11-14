package parcelTracking

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteParcelTracking(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repoTracking := persistence.NewParcelTrackingRepositoryImpl(db)
	repoParcel := persistence.NewParcelRepositoryImpl(db)

	usecase := usecases.NewParcelTrackingUsecase(db, repoTracking, repoParcel)
	controller := NewParcelTrackingHandler(usecase)

	protected := router.Group("/parcel/tracking")
	protected.Use(middleware.AuthMiddleware(maker))

	protected.POST("", controller.Create)
	protected.GET("", controller.FindAll)
	protected.GET("/:id", controller.FindByID)
	protected.GET("/parcel/:parcel_id", controller.FindByParcelID)
	protected.PUT("/:id", controller.Update)
	protected.DELETE("/:id", controller.Delete)
}
