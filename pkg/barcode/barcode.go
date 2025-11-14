package barcode

import (
	"fmt"
	"image/png"
	"math/rand"
	"os"
	"time"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
)

func GenerateBarcodeImage(barcodeText string) (string, error) {
	bar, err := code128.Encode(barcodeText)
	if err != nil {
		return "", fmt.Errorf("failed to encode barcode: %v", err)
	}

	barScaled, _ := barcode.Scale(bar, 400, 100)

	outputDir := "uploads/barcodes"
	if err := os.MkdirAll(outputDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create barcode directory: %v", err)
	}

	filename := fmt.Sprintf("%s/%s.png", outputDir, barcodeText)
	file, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("failed to create barcode file: %v", err)
	}
	defer file.Close()

	if err := png.Encode(file, barScaled); err != nil {
		return "", fmt.Errorf("failed to encode png: %v", err)
	}

	return filename, nil
}

func GenerateBarcodeText(prefix string) string {
	timestamp := time.Now().Format("20060102150405")
	randomPart := RandString(6)
	return fmt.Sprintf("%s-%s-%s", prefix, timestamp, randomPart)
}

func RandString(n int) string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
