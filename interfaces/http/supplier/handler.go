package supplier

import (
	"net/http"
	"strconv"
	"wells-backend/application/dtos"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SupplierHandler struct {
	usecase *usecases.SupplierUsecase
}

func NewSupplierHandler(usecase *usecases.SupplierUsecase) *SupplierHandler {
	return &SupplierHandler{usecase: usecase}

}

func (h *SupplierHandler) CreateSupplier(c *gin.Context) {
	var dto dtos.RequestSupplierDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	if err := h.usecase.Create(dto); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to create supplier", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Supplier created successfully", dto)
}

func (h *SupplierHandler) GetSuppliers(c *gin.Context) {
	suppliers, err := h.usecase.FindAll()
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to fetch suppliers", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Suppliers fetched successfully", suppliers)
}

func (h *SupplierHandler) GetSupplierByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid UUID", err.Error())
		return
	}

	supplier, err := h.usecase.FindByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "Supplier not found", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Supplier fetched successfully", supplier)
}

func (h *SupplierHandler) UpdateSupplier(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid UUID", err.Error())
		return
	}

	var dto dtos.RequestSupplierDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	if err := h.usecase.Update(dto, id); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to update supplier", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Supplier updated successfully", dto)
}

func (h *SupplierHandler) DeleteSupplier(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid UUID", err.Error())
		return
	}

	if err := h.usecase.Delete(id); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to delete supplier", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Supplier deleted successfully", nil)
}

func (h *SupplierHandler) ListSuppliers(c *gin.Context) {
	search := c.Query("search")
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		offset = 0
	}

	suppliers, total, err := h.usecase.ListSuppliers(search, limit, offset)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to fetch suppliers", err.Error())
		return
	}

	paging := dtos.PagingResponseFlat[dtos.ResponseSupplierDto]{
		Total: total,
		Limit: limit,
		Page:  offset,
		Data:  suppliers,
	}

	response.SuccessResponsePaging(c.Writer, "Suppliers fetched successfully", paging)
}
