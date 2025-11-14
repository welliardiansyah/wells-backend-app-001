package parcel

import (
	"wells-backend/application/usecases"
	"wells-backend/infrastructure/middleware"
	"wells-backend/infrastructure/persistence"
	"wells-backend/pkg/security"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RouteParcel(db *gorm.DB, router *gin.RouterGroup, maker security.Maker) {
	repo := persistence.NewParcelRepositoryImpl(db)
	repoShipping := persistence.NewShippingFeeRepositoryImpl(db)
	usecase := usecases.NewParcelUsecase(repo, repoShipping)
	controller := NewParcelHandler(usecase)

	// public tanpa auth
	public := router.Group("/parcel")
	public.GET("/:id/label", controller.GenerateParcelLabel)
	public.GET("/check/:tracking_number", controller.GetByTracking)

	// protected dengan auth
	protected := router.Group("/parcel")
	protected.Use(middleware.AuthMiddleware(maker))
	protected.POST("", controller.CreateParcel)
	protected.GET("", controller.GetAllParcels)
	protected.GET("/:id", controller.GetParcelByID)
	protected.PUT("/:id", controller.UpdateParcel)
	protected.DELETE("/:id", controller.DeleteParcel)
}
