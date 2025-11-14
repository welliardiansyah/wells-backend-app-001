package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"
)

func ToParcelResponse(e *entities.ParcelEntity) dtos.ParcelResponseDTO {
	dto := dtos.ParcelResponseDTO{
		ID:               e.ID,
		TrackingNumber:   e.TrackingNumber,
		Barcode:          e.Barcode,
		QRCodeURL:        e.QRCodeURL,
		QRCodeBase64:     e.QRCodeBase64,
		SenderName:       e.SenderName,
		SenderPhone:      e.SenderPhone,
		ReceiverName:     e.ReceiverName,
		ReceiverPhone:    e.ReceiverPhone,
		ReceiverAddress:  e.ReceiverAddress,
		ReceiverCity:     e.City,
		ReceiverProvince: e.Province,
		ReceiverCountry:  e.Country,
		Status:           e.Status,
		IsDamaged:        e.IsDamaged,
		IsLost:           e.IsLost,
		WeightKg:         e.WeightKg,
		VolumeM3:         e.VolumeM3,
		ValueInsured:     e.ValueInsured,
		InsuranceFee:     e.InsuranceFee,
		ShipmentID:       e.ShipmentID,
		ShippingFeeID:    e.ShippingFeeID,
		ShippingFeeValue: e.ShippingFeeValue,
		TotalFee:         e.TotalFee,
		CreatedAt:        e.CreatedAt,
		UpdatedAt:        e.UpdatedAt,
		LabelPath:        e.LabelPath,
	}

	if e.SenderAddress != nil {
		dto.SenderAddress = *e.SenderAddress
	}

	if e.Shipment != nil {
		dto.Shipment = &dtos.ShipmentResponse{
			ID:        e.Shipment.ID,
			Code:      e.Shipment.Code,
			Status:    e.Shipment.Status,
			CreatedAt: e.Shipment.CreatedAt,
			UpdatedAt: e.Shipment.UpdatedAt,
		}
	}

	if e.ShippingFee != nil {
		dto.ShippingFee = &dtos.ShippingFeeRequestDTO{
			Name:       e.ShippingFee.Name,
			PricePerKg: e.ShippingFee.PricePerKg,
			PricePerM3: e.ShippingFee.PricePerM3,
		}
	}

	if len(e.ParcelTrackings) > 0 {
		for _, tracking := range e.ParcelTrackings {
			dto.ParcelTrackings = append(dto.ParcelTrackings, dtos.ParcelTrackingResponseDTO{
				ID:        tracking.ID,
				ParcelID:  tracking.ParcelID,
				Status:    tracking.Status,
				Latitude:  tracking.Latitude,
				Longitude: tracking.Longitude,
				Note:      tracking.Note,
				Timestamp: tracking.Timestamp,
			})
		}
	}

	if len(e.ScanLogs) > 0 {
		for _, log := range e.ScanLogs {
			dto.ScanLogs = append(dto.ScanLogs, dtos.ScanLogResponse{
				ID:          log.ID,
				ParcelID:    log.ParcelID,
				ScanType:    log.ScanType,
				ScannedByID: log.ScannedByID,
				WarehouseID: log.WarehouseID,
				Barcode:     log.Barcode,
				Remarks:     log.Remarks,
				ScannedAt:   log.ScannedAt,
			})
		}
	}

	return dto
}

func ToParcelResponses(entities []entities.ParcelEntity) []dtos.ParcelResponseDTO {
	responses := make([]dtos.ParcelResponseDTO, len(entities))
	for i, e := range entities {
		responses[i] = ToParcelResponse(&e)
	}
	return responses
}
