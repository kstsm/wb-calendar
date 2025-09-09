package utils

import (
	"encoding/json"
	"github.com/kstsm/wb-calendar/internal/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendJSON(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"foo": "bar"}

	SendJSON(w, http.StatusOK, data)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var body map[string]map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["result"]["foo"] != "bar" {
		t.Errorf("expected result foo=bar, got %v", body)
	}
}

func TestSendJSON_NilData(t *testing.T) {
	w := httptest.NewRecorder()
	SendJSON(w, http.StatusOK, nil)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
}

func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()
	message := "something went wrong"

	WriteError(w, http.StatusBadRequest, message)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var body models.Error
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Error != message {
		t.Errorf("expected error message %q, got %q", message, body.Error)
	}
}

func TestParseDateOrWriteError_ValidDate(t *testing.T) {
	w := httptest.NewRecorder()
	dateStr := "2025-09-09"

	date, ok := ParseDateOrWriteError(w, dateStr)
	if !ok {
		t.Errorf("expected ok=true for valid date")
	}
	if date.Format("2006-01-02") != dateStr {
		t.Errorf("expected date %s, got %s", dateStr, date.Format("2006-01-02"))
	}
}

func TestParseDateOrWriteError_InvalidDate(t *testing.T) {
	w := httptest.NewRecorder()
	dateStr := "2025-13-40"

	_, ok := ParseDateOrWriteError(w, dateStr)
	if ok {
		t.Errorf("expected ok=false for invalid date")
	}

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	var body models.Error
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !strings.Contains(body.Error, "Invalid date format") {
		t.Errorf("expected error message to contain 'Invalid date format', got %q", body.Error)
	}
}

func TestParseYearMonthOrWriteError_InvalidMonth(t *testing.T) {
	w := httptest.NewRecorder()
	ym := "2025-13"

	_, ok := ParseYearMonthOrWriteError(w, ym)
	if ok {
		t.Errorf("expected ok=false for invalid year-month")
	}

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	var body models.Error
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !strings.Contains(body.Error, "Invalid date format, use YYYY-MM") {
		t.Errorf("expected error message to contain 'Invalid date format, use YYYY-MM', got %q", body.Error)
	}
}

func TestParseYearMonthOrWriteError_ValidMonth(t *testing.T) {
	w := httptest.NewRecorder()
	ym := "2025-09"

	date, ok := ParseYearMonthOrWriteError(w, ym)
	if !ok {
		t.Errorf("expected ok=true for valid year-month")
	}

	if date.Year() != 2025 || int(date.Month()) != 9 {
		t.Errorf("expected year=2025, month=9, got year=%d, month=%d", date.Year(), date.Month())
	}
}
