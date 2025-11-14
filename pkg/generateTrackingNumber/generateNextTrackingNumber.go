package generateTrackingNumber

import (
	"encoding/base64"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func GenerateNextTrackingNumber(last string) string {
	prefix := "PL-TRX"
	start := 1

	if last != "" {
		re := regexp.MustCompile(`PL-TRX(\d+)`)
		matches := re.FindStringSubmatch(last)
		if len(matches) == 2 {
			num, _ := strconv.Atoi(matches[1])
			start = num + 1
		}
	}

	return fmt.Sprintf("%s%03d", prefix, start)
}

func EncodeFileToBase64(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(data)
}
