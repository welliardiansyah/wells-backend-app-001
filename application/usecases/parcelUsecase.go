package usecases

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
	"wells-backend/application/dtos"
	"wells-backend/application/mappers"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"
	"wells-backend/pkg/generateTrackingNumber"

	"github.com/google/uuid"
	"github.com/skip2/go-qrcode"
)

type ParcelUsecase struct {
	repo         repositories.ParcelRepository
	repoShipping repositories.ShippingFeeRepository
}

func NewParcelUsecase(repo repositories.ParcelRepository, repoShipping repositories.ShippingFeeRepository) *ParcelUsecase {
	return &ParcelUsecase{
		repo:         repo,
		repoShipping: repoShipping,
	}
}

func (u *ParcelUsecase) CreateParcel(req *dtos.ParcelRequestDTO) (*dtos.ParcelResponseDTO, error) {
	trackingNumber := req.TrackingNumber
	if trackingNumber == "" {
		last, err := u.repo.GetLastTrackingNumber()
		if err != nil {
			return nil, fmt.Errorf("failed to get last tracking number: %w", err)
		}
		trackingNumber = generateTrackingNumber.GenerateNextTrackingNumber(last)
	}

	qrText := req.Barcode
	if qrText == "" {
		qrText = trackingNumber
	}

	outputDir := "storage/qrcodes"
	if err := os.MkdirAll(outputDir, os.ModePerm); err != nil {
		return nil, fmt.Errorf("failed to create qr directory: %w", err)
	}

	qrFilename := fmt.Sprintf("%s.png", qrText)
	qrPath := filepath.Join(outputDir, qrFilename)
	if err := qrcode.WriteFile(qrText, qrcode.Medium, 256, qrPath); err != nil {
		return nil, fmt.Errorf("failed to generate qr code: %w", err)
	}

	qrURL := fmt.Sprintf("/%s", qrPath)
	qrBase64 := generateTrackingNumber.EncodeFileToBase64(qrPath)

	entity := entities.ParcelEntity{
		ID:              uuid.New(),
		TrackingNumber:  trackingNumber,
		Barcode:         qrText,
		QRCodeURL:       qrURL,
		QRCodeBase64:    qrBase64,
		ShipmentID:      req.ShipmentID,
		SenderName:      req.SenderName,
		SenderPhone:     req.SenderPhone,
		SenderAddress:   &req.SenderAddress,
		ReceiverName:    req.ReceiverName,
		ReceiverPhone:   req.ReceiverPhone,
		ReceiverAddress: req.ReceiverAddress,
		City:            req.ReceiverCity,
		Province:        req.ReceiverProvince,
		Country:         req.ReceiverCountry,
		OriginLat:       req.OriginLat,
		OriginLong:      req.OriginLong,
		DestLat:         req.DestLat,
		DestLong:        req.DestLong,
		WeightKg:        req.WeightKg,
		VolumeM3:        req.VolumeM3,
		ValueInsured:    req.ValueInsured,
		ShippingFeeID:   req.ShippingFeeID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		Status:          "CREATED",
	}

	if req.ShippingFeeID != nil {
		fee, err := u.repoShipping.FindByID(*req.ShippingFeeID)
		if err != nil {
			return nil, fmt.Errorf("shipping fee not found: %w", err)
		}

		shippingFee := (entity.WeightKg * fee.PricePerKg) + (entity.VolumeM3 * fee.PricePerM3)
		insuranceFee := shippingFee * 0.02
		totalFee := shippingFee + insuranceFee

		entity.ShippingFeeValue = shippingFee
		entity.InsuranceFee = insuranceFee
		entity.TotalFee = totalFee
	} else {
		entity.ShippingFeeValue = 0.0
		entity.InsuranceFee = 0.0
		entity.TotalFee = 0.0
	}

	if err := u.repo.Create(&entity); err != nil {
		return nil, fmt.Errorf("failed to create parcel: %w", err)
	}

	baseURL := os.Getenv("APP_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080/api/v1/parcel"
	}

	labelAPIURL := fmt.Sprintf("%s/%s/label", baseURL, entity.ID.String())

	labelPath, err := GenerateParcelLabelPDF(&entity)
	if err != nil {
		fmt.Println("Failed to generate label PDF:", err)
	} else {
		fmt.Println("Label generated:", labelPath)
		entity.LabelPath = labelAPIURL
		if err := u.repo.Update(&entity); err != nil {
			fmt.Println("Failed to update label path:", err)
		}
	}

	resp := mappers.ToParcelResponse(&entity)
	resp.QRCodeURL = qrURL
	resp.QRCodeBase64 = qrBase64
	resp.LabelPath = labelAPIURL

	if entity.ShippingFeeID != nil {
		fee, _ := u.repoShipping.FindByID(*entity.ShippingFeeID)
		if fee != nil {
			shippingFee := (entity.WeightKg * fee.PricePerKg) + (entity.VolumeM3 * fee.PricePerM3)
			insuranceFee := shippingFee * 0.02
			resp.ShippingFeeValue = shippingFee
			resp.InsuranceFee = insuranceFee
			resp.TotalFee = shippingFee + insuranceFee
		}
	}

	return &resp, nil
}

func (u *ParcelUsecase) GetAllParcels() ([]dtos.ParcelResponseDTO, error) {
	data, err := u.repo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]dtos.ParcelResponseDTO, 0, len(data))
	for _, e := range data {
		resp := mappers.ToParcelResponse(&e)
		resp.QRCodeURL = e.QRCodeURL
		resp.QRCodeBase64 = e.QRCodeBase64

		if e.ShippingFeeID != nil {
			fee, err := u.repoShipping.FindByID(*e.ShippingFeeID)
			if err == nil && fee != nil {
				resp.ShippingFeeValue = (e.WeightKg * fee.PricePerKg) + (e.VolumeM3 * fee.PricePerM3)
			}
		}

		responses = append(responses, resp)
	}
	return responses, nil
}

func (u *ParcelUsecase) GetParcelByID(id uuid.UUID) (*dtos.ParcelResponseDTO, error) {
	data, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	resp := mappers.ToParcelResponse(data)
	resp.QRCodeURL = data.QRCodeURL
	resp.QRCodeBase64 = data.QRCodeBase64

	if data.ShippingFeeID != nil {
		fee, err := u.repoShipping.FindByID(*data.ShippingFeeID)
		if err == nil && fee != nil {
			resp.ShippingFeeValue = (data.WeightKg * fee.PricePerKg) + (data.VolumeM3 * fee.PricePerM3)
		}
	}

	return &resp, nil
}

func (u *ParcelUsecase) GetParcelByTracking(trackingNumber string) (*dtos.ParcelResponseDTO, error) {
	data, err := u.repo.FindByTracking(trackingNumber)
	if err != nil {
		return nil, err
	}

	resp := mappers.ToParcelResponse(data)
	resp.QRCodeURL = data.QRCodeURL
	resp.QRCodeBase64 = data.QRCodeBase64

	if data.ShippingFeeID != nil {
		fee, err := u.repoShipping.FindByID(*data.ShippingFeeID)
		if err == nil && fee != nil {
			resp.ShippingFeeValue = (data.WeightKg * fee.PricePerKg) + (data.VolumeM3 * fee.PricePerM3)
		}
	}

	return &resp, nil
}

func (u *ParcelUsecase) UpdateParcel(id uuid.UUID, req *dtos.ParcelRequestDTO) (*dtos.ParcelResponseDTO, error) {
	entity, err := u.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("parcel not found: %w", err)
	}

	entity.ShipmentID = req.ShipmentID
	entity.SenderName = req.SenderName
	entity.SenderAddress = &req.SenderAddress
	entity.ReceiverName = req.ReceiverName
	entity.ReceiverPhone = req.ReceiverPhone
	entity.ReceiverAddress = req.ReceiverAddress
	entity.City = req.ReceiverCity
	entity.Province = req.ReceiverProvince
	entity.Country = req.ReceiverCountry
	entity.OriginLat = req.OriginLat
	entity.OriginLong = req.OriginLong
	entity.DestLat = req.DestLat
	entity.DestLong = req.DestLong
	entity.WeightKg = req.WeightKg
	entity.VolumeM3 = req.VolumeM3
	entity.ValueInsured = req.ValueInsured
	entity.InsuranceFee = req.InsuranceFee
	entity.ShippingFeeID = req.ShippingFeeID

	if req.ShippingFeeID != nil {
		fee, err := u.repoShipping.FindByID(*req.ShippingFeeID)
		if err != nil {
			return nil, fmt.Errorf("shipping fee not found: %w", err)
		}
		entity.ShippingFeeValue = (entity.WeightKg * fee.PricePerKg) + (entity.VolumeM3 * fee.PricePerM3)
	} else {
		entity.ShippingFeeValue = 0.0
	}

	if req.Barcode != "" && req.Barcode != entity.Barcode {
		entity.Barcode = req.Barcode
		outputDir := "storage/qrcodes"
		if err := os.MkdirAll(outputDir, os.ModePerm); err != nil {
			return nil, fmt.Errorf("failed to create qr directory: %w", err)
		}
		qrFilename := fmt.Sprintf("%s.png", req.Barcode)
		qrPath := filepath.Join(outputDir, qrFilename)
		if err := qrcode.WriteFile(req.Barcode, qrcode.Medium, 256, qrPath); err != nil {
			return nil, fmt.Errorf("failed to generate qr code: %w", err)
		}
		entity.QRCodeURL = fmt.Sprintf("/%s", qrPath)
		entity.QRCodeBase64 = generateTrackingNumber.EncodeFileToBase64(qrPath)
	}

	if err := u.repo.Update(entity); err != nil {
		return nil, fmt.Errorf("failed to update parcel: %w", err)
	}

	resp := mappers.ToParcelResponse(entity)
	resp.QRCodeURL = entity.QRCodeURL
	resp.QRCodeBase64 = entity.QRCodeBase64

	if entity.ShippingFeeID != nil {
		fee, _ := u.repoShipping.FindByID(*entity.ShippingFeeID)
		if fee != nil {
			resp.ShippingFeeValue = (entity.WeightKg * fee.PricePerKg) + (entity.VolumeM3 * fee.PricePerM3)
		}
	}

	return &resp, nil
}

func (u *ParcelUsecase) DeleteParcel(id uuid.UUID) error {
	if err := u.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete parcel: %w", err)
	}
	return nil
}
