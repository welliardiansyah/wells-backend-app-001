package parcelTracking

import (
	"net/http"

	"wells-backend/application/dtos"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ParcelTrackingHandler struct {
	usecase *usecases.ParcelTrackingUsecase
}

func NewParcelTrackingHandler(usecase *usecases.ParcelTrackingUsecase) *ParcelTrackingHandler {
	return &ParcelTrackingHandler{usecase: usecase}
}

func (h *ParcelTrackingHandler) Create(c *gin.Context) {
	var input dtos.ParcelTrackingCreateUpdateDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.usecase.CreateTracking(&input)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to create parcel tracking", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Parcel tracking created successfully", data)
}

func (h *ParcelTrackingHandler) FindAll(c *gin.Context) {
	data, err := h.usecase.FindAll()
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to fetch parcel tracking list", err.Error())
		return
	}
	response.SuccessResponse(c.Writer, "OK", data)
}

func (h *ParcelTrackingHandler) FindByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid UUID", err.Error())
		return
	}

	data, err := h.usecase.FindByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to fetch parcel tracking", err.Error())
		return
	}
	if data == nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "Parcel tracking not found", nil)
		return
	}

	response.SuccessResponse(c.Writer, "OK", data)
}

func (h *ParcelTrackingHandler) FindByParcelID(c *gin.Context) {
	parcelID, err := uuid.Parse(c.Param("parcel_id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid parcel ID", err.Error())
		return
	}

	data, err := h.usecase.FindByParcelID(parcelID)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to fetch parcel tracking by parcel ID", err.Error())
		return
	}
	response.SuccessResponse(c.Writer, "OK", data)
}

func (h *ParcelTrackingHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid UUID", err.Error())
		return
	}

	var input dtos.ParcelTrackingCreateUpdateDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.usecase.UpdateTracking(id, &input)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to update parcel tracking", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Parcel tracking updated successfully", data)
}

func (h *ParcelTrackingHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid UUID", err.Error())
		return
	}

	if err := h.usecase.DeleteTracking(id); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to delete parcel tracking", err.Error())
		return
	}
	response.SuccessResponse(c.Writer, "Parcel tracking deleted successfully", nil)
}
