package utils

import (
	"os"
	"strings"
)

// GetBaseURL возвращает базовый URL API, например: https://testboard.avito.com/api/v1
func GetBaseURL() string {
	base := strings.TrimSpace(os.Getenv("API_URL"))
	return strings.TrimRight(base, "/")
}
