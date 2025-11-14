package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"
)

func ToShipmentResponse(e *entities.ShipmentEntity) *dtos.ShipmentResponse {
	if e == nil {
		return nil
	}

	res := &dtos.ShipmentResponse{
		ID:              e.ID,
		Code:            e.Code,
		Status:          e.Status,
		DepartureTime:   e.DepartureTime,
		ArrivalEstimate: e.ArrivalEstimate,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}

	if e.OriginWH != nil {
		res.OriginWarehouse = &dtos.WarehouseSummary{
			ID:   e.OriginWH.ID,
			Name: e.OriginWH.Name,
			Code: e.OriginWH.Code,
		}
	}

	if e.DestinationWH != nil {
		res.DestWarehouse = &dtos.WarehouseSummary{
			ID:   e.DestinationWH.ID,
			Name: e.DestinationWH.Name,
			Code: e.DestinationWH.Code,
		}
	}

	if e.Courier != nil {
		res.Courier = &dtos.CourierSummary{
			ID:   e.Courier.ID,
			Name: e.Courier.Name,
		}
	}

	if e.Vehicle != nil {
		res.Vehicle = &dtos.VehicleSummary{
			ID:          e.Vehicle.ID,
			PlateNumber: e.Vehicle.PlateNumber,
		}
	}

	if len(e.Parcels) > 0 {
		parcels := make([]dtos.ParcelSummary, 0, len(e.Parcels))
		for _, p := range e.Parcels {
			parcels = append(parcels, dtos.ParcelSummary{
				ID:             p.ID,
				TrackingNumber: p.TrackingNumber,
				Status:         p.Status,
			})
		}
		res.Parcels = parcels
	}

	return res
}

func ToShipmentResponses(entities []entities.ShipmentEntity) []dtos.ShipmentResponse {
	responses := make([]dtos.ShipmentResponse, 0, len(entities))
	for _, e := range entities {
		r := ToShipmentResponse(&e)
		if r != nil {
			responses = append(responses, *r)
		}
	}
	return responses
}
