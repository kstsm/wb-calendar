package utils

import (
	"encoding/json"
	"github.com/kstsm/wb-calendar/internal/models"
	"net/http"
	"time"
)

// SendJSON отправляет JSON-ответ с кодом статуса
func SendJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if data == nil {
		return
	}

	resp := map[string]interface{}{
		"result": data,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

// WriteError отправляет JSON-ошибку с кодом статуса и сообщением
func WriteError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	resp := models.Error{Error: message}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, `{"error":"failed to encode error response"}`, http.StatusInternalServerError)
	}
}

// ParseDateOrWriteError парсит строку в формат YYYY-MM-DD, возвращает models.Date.
func ParseDateOrWriteError(w http.ResponseWriter, dateStr string) (models.Date, bool) {
	parsedTime, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid date format, use YYYY-MM-DD")
		return models.Date{}, false
	}

	return models.Date{Time: parsedTime}, true
}

// ParseYearMonthOrWriteError парсит строку в формат YYYY-MM, возвращает models.Date.
func ParseYearMonthOrWriteError(w http.ResponseWriter, ym string) (models.Date, bool) {
	parsedTime, err := time.Parse("2006-01", ym)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid date format, use YYYY-MM")
		return models.Date{}, false
	}

	return models.Date{Time: parsedTime}, true
}
