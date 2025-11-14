package scanLog

import (
	"encoding/json"
	"net/http"
	"wells-backend/application/dtos"
	"wells-backend/application/mappers"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ScanLogHandler struct {
	usecase *usecases.ScanLogUsecase
}

func NewScanLogHandler(usecase *usecases.ScanLogUsecase) *ScanLogHandler {
	return &ScanLogHandler{usecase: usecase}
}

func (h *ScanLogHandler) Create(c *gin.Context) {
	var req dtos.ScanLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid request", err.Error())
		return
	}

	entity := mappers.ToScanLogEntity(&req)
	if err := h.usecase.CreateScanLog(entity); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to create scan log", err.Error())
		return
	}

	resp := mappers.ToScanLogResponse(entity)
	response.SuccessResponse(c.Writer, "Scan log created successfully", resp)
}

func (h *ScanLogHandler) GetAll(c *gin.Context) {
	data, err := h.usecase.GetAllScanLogs()
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to fetch scan logs", err.Error())
		return
	}
	resp := mappers.ToScanLogResponseList(data)
	response.SuccessResponse(c.Writer, "Scan logs retrieved successfully", resp)
}

func (h *ScanLogHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid ID format", err.Error())
		return
	}

	data, err := h.usecase.GetScanLogByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "scan log not found", err.Error())
		return
	}

	resp := mappers.ToScanLogResponse(data)
	response.SuccessResponse(c.Writer, "Scan log retrieved successfully", resp)
}

func (h *ScanLogHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid ID format", err.Error())
		return
	}

	var req dtos.ScanLogRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	entity := mappers.ToScanLogEntity(&req)
	entity.ID = id

	if err := h.usecase.UpdateScanLog(entity); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to update scan log", err.Error())
		return
	}

	resp := mappers.ToScanLogResponse(entity)
	response.SuccessResponse(c.Writer, "Scan log updated successfully", resp)
}

func (h *ScanLogHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid ID format", err.Error())
		return
	}

	if err := h.usecase.DeleteScanLog(id); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to delete scan log", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Scan log deleted successfully", nil)
}
