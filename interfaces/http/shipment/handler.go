package shipment

import (
	"net/http"
	"wells-backend/application/dtos"
	"wells-backend/application/mappers"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ShipmentHandler struct {
	usecase *usecases.ShipmentUsecase
}

func NewShipmentHandler(usecase *usecases.ShipmentUsecase) *ShipmentHandler {
	return &ShipmentHandler{usecase: usecase}
}

func (h *ShipmentHandler) CreateShipment(c *gin.Context) {
	var req dtos.CreateShipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	shipment, err := h.usecase.CreateShipment(req)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to create shipment", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Shipment created successfully", mappers.ToShipmentResponse(shipment))
}

func (h *ShipmentHandler) UpdateShipmentStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	var req dtos.UpdateShipmentStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	shipment, err := h.usecase.UpdateShipmentStatusWithTracking(
		id,
		uuid.Nil,
		0,
		0,
		req.Status,
	)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to update shipment status", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Shipment status updated successfully", mappers.ToShipmentResponse(shipment))
}

func (h *ShipmentHandler) BulkUpdateShipmentTracking(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	var req struct {
		ScannedBy    uuid.UUID `json:"scanned_by" binding:"required"`
		Latitude     float64   `json:"latitude" binding:"required"`
		Longitude    float64   `json:"longitude" binding:"required"`
		ParcelStatus string    `json:"parcel_status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	shipment, err := h.usecase.UpdateShipmentStatusWithTracking(
		shipmentID,
		req.ScannedBy,
		req.Latitude,
		req.Longitude,
		req.ParcelStatus,
	)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to bulk update shipment tracking", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Shipment tracking updated successfully", mappers.ToShipmentResponse(shipment))
}

func (h *ShipmentHandler) AddParcel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	var req dtos.AddParcelToShipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	shipment, err := h.usecase.AddParcelToShipment(id, req.ParcelID)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to add parcel to shipment", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Parcel added to shipment successfully", mappers.ToShipmentResponse(shipment))
}

func (h *ShipmentHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	shipment, err := h.usecase.GetShipmentByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "Shipment not found", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Shipment detail fetched successfully", mappers.ToShipmentResponse(shipment))
}

func (h *ShipmentHandler) GetAll(c *gin.Context) {
	shipments, err := h.usecase.ListShipments(c.Request.Context())
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to fetch shipments", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Shipments fetched successfully", mappers.ToShipmentResponses(shipments))
}
