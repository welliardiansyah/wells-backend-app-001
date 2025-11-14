package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"
)

func ToScanLogEntity(req *dtos.ScanLogRequest) *entities.ScanLogEntity {
	return &entities.ScanLogEntity{
		ParcelID:    req.ParcelID,
		ScanType:    req.ScanType,
		Barcode:     req.Barcode,
		ScannedByID: req.ScannedByID,
		WarehouseID: req.WarehouseID,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		Remarks:     req.Remarks,
	}
}

func ToScanLogResponse(e *entities.ScanLogEntity) *dtos.ScanLogResponse {
	return &dtos.ScanLogResponse{
		ID:          e.ID,
		ParcelID:    e.ParcelID,
		ScanType:    e.ScanType,
		Barcode:     e.Barcode,
		ScannedByID: e.ScannedByID,
		WarehouseID: e.WarehouseID,
		Latitude:    e.Latitude,
		Longitude:   e.Longitude,
		Remarks:     e.Remarks,
		ScannedAt:   e.ScannedAt,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func ToScanLogResponseList(entities []entities.ScanLogEntity) []dtos.ScanLogResponse {
	res := make([]dtos.ScanLogResponse, len(entities))
	for i, e := range entities {
		res[i] = *ToScanLogResponse(&e)
	}
	return res
}
