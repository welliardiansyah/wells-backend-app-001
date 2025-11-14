package shipment

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteShipment(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewShipmentRepositoryImpl(db)
	repoTracking := persistence.NewParcelTrackingRepositoryImpl(db)
	repoParcel := persistence.NewParcelRepositoryImpl(db)
	//repoAccess := persistence.NewRouteAccessRepositoryImpl(db)
	usecase := usecases.NewShipmentUsecase(repo, repoTracking, repoParcel)
	controller := NewShipmentHandler(usecase)

	protected := router.Group("/shipments")
	protected.Use(middleware.AuthMiddleware(maker))
	//protected.Use(middleware.RoleAndPermissionMiddlewareDynamic(repoAccess))

	protected.POST("", controller.CreateShipment)
	protected.PUT("/:id/status", controller.UpdateShipmentStatus)
	protected.POST("/:id/parcels", controller.AddParcel)
	protected.GET("/:id", controller.GetByID)
	protected.GET("/all", controller.GetAll)
	protected.POST("/:id/tracking", controller.BulkUpdateShipmentTracking)
}
