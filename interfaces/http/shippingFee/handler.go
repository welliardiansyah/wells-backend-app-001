package shippingfee

import (
	"net/http"
	"wells-backend/application/dtos"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ShippingFeeHandler struct {
	usecase *usecases.ShippingFeeUsecase
}

func NewShippingFeeHandler(usecase *usecases.ShippingFeeUsecase) *ShippingFeeHandler {
	return &ShippingFeeHandler{usecase: usecase}
}

func (h *ShippingFeeHandler) Create(c *gin.Context) {
	var req dtos.ShippingFeeRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid request", err.Error())
		return
	}

	data, err := h.usecase.CreateShippingFee(&req)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to create shipping fee", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "shipping fee created successfully", data)
}

func (h *ShippingFeeHandler) GetAll(c *gin.Context) {
	data, err := h.usecase.GetAllShippingFees()
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to get shipping fees", err.Error())
		return
	}
	response.SuccessResponse(c.Writer, "shipping fees retrieved", data)
}

func (h *ShippingFeeHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid id", err.Error())
		return
	}

	data, err := h.usecase.GetShippingFeeByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "shipping fee not found", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "shipping fee retrieved", data)
}

func (h *ShippingFeeHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid id", err.Error())
		return
	}

	var req dtos.ShippingFeeRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid request", err.Error())
		return
	}

	data, err := h.usecase.UpdateShippingFee(id, &req)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to update shipping fee", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "shipping fee updated successfully", data)
}

func (h *ShippingFeeHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid id", err.Error())
		return
	}

	if err := h.usecase.DeleteShippingFee(id); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to delete shipping fee", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "shipping fee deleted successfully", nil)
}
