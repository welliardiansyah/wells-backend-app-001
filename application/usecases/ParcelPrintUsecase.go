package usecases

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"wells-backend/domain/entities"
	repositories "wells-backend/domain/repository"

	"github.com/jung-kurt/gofpdf"
)

type ParcelPrintUsecase struct {
	repos repositories.ShippingFeeRepository
}

func NewParcelPrintUsecase(repos repositories.ShippingFeeRepository) *ParcelPrintUsecase {
	return &ParcelPrintUsecase{
		repos: repos,
	}
}

func GenerateParcelLabelPDF(parcel *entities.ParcelEntity) (string, error) {
	outputDir := "storage/labels"
	if err := os.MkdirAll(outputDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create label directory: %w", err)
	}

	filename := fmt.Sprintf("label_%s.pdf", parcel.TrackingNumber)
	outputPath := filepath.Join(outputDir, filename)

	pdf := gofpdf.New("P", "mm", "A6", "")
	pdf.SetMargins(5, 5, 5)
	pdf.SetAutoPageBreak(false, 5)
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 16)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetXY(5, 5)
	pdf.Cell(0, 6, "WELLS LOGISTICS")

	pdf.SetFont("Arial", "", 8)
	pdf.SetXY(5, 11)
	pdf.Cell(0, 4, "Professional Shipping & Delivery Service")

	qrSize := 20.0
	qrX := 105 - qrSize - 3
	qrY := 3.0

	if parcel.QRCodeURL != "" {
		if _, err := os.Stat("." + parcel.QRCodeURL); err == nil {
			pdf.Image("."+parcel.QRCodeURL, qrX, qrY, qrSize, qrSize, false, "", 0, "")
		}
	} else if parcel.QRCodeBase64 != "" {
		qrBytes, err := base64.StdEncoding.DecodeString(parcel.QRCodeBase64)
		if err == nil {
			tmpQR := filepath.Join(os.TempDir(), fmt.Sprintf("%s_qr.png", parcel.TrackingNumber))
			if err := os.WriteFile(tmpQR, qrBytes, 0644); err == nil {
				pdf.Image(tmpQR, qrX, qrY, qrSize, qrSize, false, "", 0, "")
				defer os.Remove(tmpQR)
			}
		}
	}

	pdf.SetFont("Arial", "", 4)
	pdf.SetXY(qrX, qrY+qrSize-3)
	pdf.CellFormat(qrSize, 3, "Scan (Petugas / Officer)", "", 0, "C", false, 0, "")

	pdf.SetLineWidth(0.8)
	pdf.Rect(5, 25, 95, 10, "D")
	pdf.SetFont("Arial", "B", 12)
	pdf.SetXY(8, 27)
	pdf.CellFormat(0, 5, fmt.Sprintf("NUMBER TRACKING: %s", parcel.TrackingNumber), "", 0, "C", false, 0, "")

	blockWidth := 45.0
	blockStartY := 38.0
	marginX := 5.0

	calculateBlockHeight := func(address string) float64 {
		pdf.SetFont("Arial", "", 8)
		lines := pdf.SplitText(address, blockWidth-4)
		addressHeight := float64(len(lines)) * 3.5
		totalHeight := 14.0 + addressHeight + 8.0
		return totalHeight
	}

	fromHeight := calculateBlockHeight(*parcel.SenderAddress)
	toHeight := calculateBlockHeight(parcel.ReceiverAddress)
	blockHeight := fromHeight
	if toHeight > blockHeight {
		blockHeight = toHeight
	}

	drawPersonBlock := func(x, y float64, title, name, address, phone string) {
		pdf.SetLineWidth(0.3)
		pdf.Rect(x, y, blockWidth, blockHeight, "D")
		pdf.SetFont("Arial", "B", 10)
		pdf.SetXY(x+2, y+2)
		pdf.Cell(0, 5, title)
		pdf.Line(x+2, y+6.5, x+15, y+6.5)
		pdf.SetFont("Arial", "B", 10)
		pdf.SetXY(x+2, y+8)
		pdf.Cell(0, 5, name)
		pdf.SetFont("Arial", "", 8)
		pdf.SetXY(x+2, y+14)
		pdf.MultiCell(blockWidth-4, 3.5, address, "", "L", false)
		phoneY := y + blockHeight - 6
		pdf.SetXY(x+2, phoneY)
		pdf.CellFormat(0, 4, fmt.Sprintf("Tel: %s", phone), "", 0, "L", false, 0, "")
	}

	drawPersonBlock(marginX, blockStartY, "FROM", parcel.SenderName, *parcel.SenderAddress, parcel.SenderPhone)
	drawPersonBlock(marginX+blockWidth+5, blockStartY, "TO", parcel.ReceiverName, parcel.ReceiverAddress, parcel.ReceiverPhone)

	tableStartY := blockStartY + blockHeight + 8

	pdf.SetLineWidth(0.2)
	pdf.Line(5, tableStartY, 100, tableStartY)
	pdf.SetFont("Arial", "B", 10)
	pdf.SetXY(5, tableStartY+1)
	pdf.CellFormat(95, 6, "PACKAGE DETAILS", "", 1, "L", false, 0, "")

	details := []struct {
		label string
		value string
	}{
		{"Weight:", fmt.Sprintf("%.2f kg", parcel.WeightKg)},
		{"Shipping Fee:", fmt.Sprintf("Rp %.2f", parcel.ShippingFeeValue)},
		{"Insured Value:", fmt.Sprintf("Rp %.2f", parcel.ValueInsured)},
	}

	for i, detail := range details {
		yPos := tableStartY + 8 + float64(i)*5
		if i%2 == 0 {
			pdf.SetFillColor(245, 245, 245)
			pdf.Rect(5, yPos-1, 95, 5, "F")
		}
		pdf.SetFont("Arial", "B", 9)
		pdf.SetXY(8, yPos)
		pdf.CellFormat(30, 4, detail.label, "", 0, "L", false, 0, "")
		pdf.SetFont("Arial", "", 9)
		pdf.SetXY(38, yPos)
		pdf.CellFormat(0, 4, detail.value, "", 0, "L", false, 0, "")
	}

	pdf.SetDrawColor(0, 0, 0)

	if err := pdf.OutputFileAndClose(outputPath); err != nil {
		return "", fmt.Errorf("failed to save PDF: %w", err)
	}

	return "/" + outputPath, nil
}
