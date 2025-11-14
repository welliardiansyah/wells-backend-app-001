package parcel

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"wells-backend/domain/entities"

	"wells-backend/application/dtos"
	"wells-backend/application/usecases"
	"wells-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ParcelHandler struct {
	usecase *usecases.ParcelUsecase
}

func NewParcelHandler(usecase *usecases.ParcelUsecase) *ParcelHandler {
	return &ParcelHandler{usecase: usecase}
}

func (h *ParcelHandler) CreateParcel(c *gin.Context) {
	var req dtos.ParcelRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid request", err.Error())
		return
	}

	data, err := h.usecase.CreateParcel(&req)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to create parcel", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "parcel created successfully", data)
}

func (h *ParcelHandler) GetAllParcels(c *gin.Context) {
	data, err := h.usecase.GetAllParcels()
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to get parcels", err.Error())
		return
	}
	response.SuccessResponse(c.Writer, "parcel list retrieved", data)
}

func (h *ParcelHandler) GetParcelByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid id", err.Error())
		return
	}

	data, err := h.usecase.GetParcelByID(id)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "parcel not found", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "parcel retrieved", data)
}

func (h *ParcelHandler) GetByTracking(c *gin.Context) {
	trackingNumber := c.Param("tracking_number")
	if trackingNumber == "" {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "tracking number is required", "")
		return
	}

	data, err := h.usecase.GetParcelByTracking(trackingNumber)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "parcel not found", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "parcel retrieved", data)
}

func (h *ParcelHandler) UpdateParcel(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid id", err.Error())
		return
	}

	var req dtos.ParcelRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid request", err.Error())
		return
	}

	data, err := h.usecase.UpdateParcel(id, &req)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to update parcel", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "parcel updated successfully", data)
}

func (h *ParcelHandler) DeleteParcel(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "invalid id", err.Error())
		return
	}

	if err := h.usecase.DeleteParcel(id); err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "failed to delete parcel", err.Error())
		return
	}

	response.SuccessResponse(c.Writer, "parcel deleted successfully", nil)
}

func (h *ParcelHandler) GenerateParcelLabel(c *gin.Context) {
	idParam := c.Param("id")
	parcelID, err := uuid.Parse(idParam)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusBadRequest, "Invalid parcel ID (must be UUID)", err.Error())
		return
	}

	parcelDTO, err := h.usecase.GetParcelByID(parcelID)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusNotFound, "Parcel not found", err.Error())
		return
	}

	parcelEntity := &entities.ParcelEntity{
		ID:               parcelDTO.ID,
		TrackingNumber:   parcelDTO.TrackingNumber,
		Barcode:          parcelDTO.Barcode,
		QRCodeURL:        parcelDTO.QRCodeURL,
		QRCodeBase64:     parcelDTO.QRCodeBase64,
		SenderName:       parcelDTO.SenderName,
		SenderPhone:      parcelDTO.SenderPhone,
		SenderAddress:    &parcelDTO.SenderAddress,
		ReceiverName:     parcelDTO.ReceiverName,
		ReceiverPhone:    parcelDTO.ReceiverPhone,
		ReceiverAddress:  parcelDTO.ReceiverAddress,
		WeightKg:         parcelDTO.WeightKg,
		VolumeM3:         parcelDTO.VolumeM3,
		ValueInsured:     parcelDTO.ValueInsured,
		ShippingFeeValue: parcelDTO.ShippingFeeValue,
	}

	pdfPath, err := usecases.GenerateParcelLabelPDF(parcelEntity)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to generate parcel label PDF", err.Error())
		return
	}

	if filepath.IsAbs(pdfPath) {
		pdfPath = "." + pdfPath
	}

	cwd, _ := os.Getwd()
	fullPath := filepath.Join(cwd, pdfPath)
	fmt.Println("📄 PDF Path:", fullPath)

	pdfFile, err := os.Open(fullPath)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to open PDF file", err.Error())
		return
	}
	defer pdfFile.Close()

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", filepath.Base(pdfPath)))
	c.Header("Content-Length", fmt.Sprintf("%d", getFileSize(fullPath)))

	_, err = io.Copy(c.Writer, pdfFile)
	if err != nil {
		response.ErrorResponse(c.Writer, http.StatusInternalServerError, "Failed to send PDF file", err.Error())
		return
	}
}

func getFileSize(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.Size()
}
