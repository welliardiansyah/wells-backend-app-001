package vechile

import (
	"net/http"
	"wells-backend/application/dtos"
	"wells-backend/application/mappers"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type VehicleHandler struct {
	usecase *usecases.VehicleUsecase
}

func NewVehicleHandler(usecase *usecases.VehicleUsecase) *VehicleHandler {
	return &VehicleHandler{usecase: usecase}
}

func (h *VehicleHandler) CreateVehicle(c *gin.Context) {
	var req dtos.VehicleRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	entity := mappers.ToVehicleEntity(req)
	if err := h.usecase.CreateVehicle(&entity); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Failed to create vehicle", err.Error())
		return
	}

	resp := mappers.ToVehicleResponseDTO(entity)
	response.SuccessResponse(c.Writer, "Kendaraan berhasil dibuat", resp)
}

func (h *VehicleHandler) GetAllVehicles(c *gin.Context) {
	data, err := h.usecase.GetAllVehicles()
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to fetch vehicles", err.Error())
		return
	}

	var list []dtos.VehicleResponseDTO
	for _, v := range data {
		list = append(list, mappers.ToVehicleResponseDTO(v))
	}

	response.SuccessResponse(c.Writer, "Daftar kendaraan berhasil diambil", list)
}

func (h *VehicleHandler) GetVehicleByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid vehicle ID", err.Error())
		return
	}

	data, err := h.usecase.GetVehicleByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "Kendaraan tidak ditemukan", err.Error())
		return
	}

	resp := mappers.ToVehicleResponseDTO(*data)
	response.SuccessResponse(c.Writer, "Detail kendaraan berhasil diambil", resp)
}

func (h *VehicleHandler) UpdateVehicle(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid vehicle ID", err.Error())
		return
	}

	var req dtos.VehicleRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	entity := mappers.ToVehicleEntity(req)
	entity.ID = id

	if err := h.usecase.UpdateVehicle(&entity); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Failed to update vehicle", err.Error())
		return
	}

	resp := mappers.ToVehicleResponseDTO(entity)
	response.SuccessResponse(c.Writer, "Kendaraan berhasil diperbarui", resp)
}

func (h *VehicleHandler) DeleteVehicle(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid vehicle ID", err.Error())
		return
	}

	if err := h.usecase.DeleteVehicle(id); err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "Failed to delete vehicle", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "Kendaraan berhasil dihapus", nil)
}
