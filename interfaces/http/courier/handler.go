package courier

import (
	"net/http"
	"wells-backend/application/dtos"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CourierHandler struct {
	usecase *usecases.CourierUsecase
}

func NewCourierHandler(usecase *usecases.CourierUsecase) *CourierHandler {
	return &CourierHandler{usecase: usecase}
}

func (h *CourierHandler) CreateCourier(c *gin.Context) {
	var dto dtos.CourierCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	courier, err := h.usecase.CreateCourier(dto)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to create courier", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Courier created successfully", courier)
}

func (h *CourierHandler) GetAllCouriers(c *gin.Context) {
	couriers, err := h.usecase.GetAllCouriers()
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to fetch couriers", err.Error())
		return
	}
	response.SuccessResponse(c.Writer, "List of couriers", couriers)
}

func (h *CourierHandler) GetCourierByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid courier ID", err.Error())
		return
	}

	courier, err := h.usecase.GetCourierByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "Courier not found", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Courier detail", courier)
}

func (h *CourierHandler) UpdateCourier(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid courier ID", err.Error())
		return
	}

	var dto dtos.CourierUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	courier, err := h.usecase.UpdateCourier(id, dto)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to update courier", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Courier updated successfully", courier)
}

func (h *CourierHandler) DeleteCourier(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid courier ID", err.Error())
		return
	}

	if err := h.usecase.DeleteCourier(id); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to delete courier", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Courier deleted successfully", nil)
}
