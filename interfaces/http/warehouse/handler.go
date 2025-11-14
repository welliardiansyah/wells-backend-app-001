package warehouse

import (
	"net/http"
	"strconv"
	"wells-backend/application/dtos"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WarehouseHandler struct {
	usecase *usecases.WarehouseUsecase
}

func NewWarehouseHandler(usecase *usecases.WarehouseUsecase) *WarehouseHandler {
	return &WarehouseHandler{
		usecase: usecase,
	}
}

func (h *WarehouseHandler) CreateWarehouse(c *gin.Context) {
	var req dtos.CreateWarehouseRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	warehouse, err := h.usecase.CreateWarehouse(req)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to create warehouse", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Warehouse created successfully", warehouse)
}

func (h *WarehouseHandler) GetAllWarehouses(c *gin.Context) {
	warehouses, err := h.usecase.GetAllWarehouses()
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to retrieve warehouses", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Warehouses retrieved successfully", warehouses)
}

func (h *WarehouseHandler) GetWarehouseByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid warehouse ID", err.Error())
		return
	}

	warehouse, err := h.usecase.GetWarehouseByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "Warehouse not found", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Warehouse retrieved successfully", warehouse)
}

func (h *WarehouseHandler) UpdateWarehouse(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid warehouse ID", err.Error())
		return
	}

	var req dtos.UpdateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	warehouse, err := h.usecase.UpdateWarehouse(id, req)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to update warehouse", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Warehouse updated successfully", warehouse)
}

func (h *WarehouseHandler) DeleteWarehouse(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid warehouse ID", err.Error())
		return
	}

	err = h.usecase.DeleteWarehouse(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to delete warehouse", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Warehouse deleted successfully", nil)
}

func (h *WarehouseHandler) GetWarehousesWithPagination(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	result, err := h.usecase.GetAllWarehousesWithPagination(search, page, limit)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to retrieve warehouses", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Warehouses retrieved successfully", result)
}
