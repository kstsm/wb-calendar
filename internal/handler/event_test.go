package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/kstsm/wb-calendar/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockService struct{}

func (m *mockService) CreateEvent(userID int, date models.Date, text string) (*models.Event, error) {
	if text == "exists" {
		return nil, errors.New("event exists")
	}
	return &models.Event{
		ID:     uuid.New(),
		UserID: userID,
		Date:   date,
		Text:   text,
	}, nil
}

func (m *mockService) UpdateEvent(id uuid.UUID, userID int, date models.Date, text string) (*models.Event, error) {
	if text == "notfound" {
		return nil, errors.New("event not found")
	}
	return &models.Event{ID: id, UserID: userID, Date: date, Text: text}, nil
}

func (m *mockService) DeleteEvent(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("event not found")
	}
	return nil
}

func (m *mockService) GetEventsForDay(userID int, date models.Date) ([]*models.Event, error) {
	if userID == 0 {
		return nil, errors.New("not found")
	}
	return []*models.Event{{ID: uuid.New(), UserID: userID, Date: date, Text: "event"}}, nil
}

func (m *mockService) GetEventsForWeek(userID int, date models.Date) ([]*models.Event, error) {
	if userID == 0 {
		return nil, errors.New("not found")
	}
	return []*models.Event{{ID: uuid.New(), UserID: userID, Date: date, Text: "event"}}, nil
}

func (m *mockService) GetEventsForMonth(userID int, date models.Date) ([]*models.Event, error) {
	if userID == 0 {
		return nil, errors.New("not found")
	}
	return []*models.Event{{ID: uuid.New(), UserID: userID, Date: date, Text: "event"}}, nil
}

type mockValidator struct{}

func (v *mockValidator) Struct(s interface{}) error { return nil }

func TestHandler_UpdateEvent(t *testing.T) {
	h := NewHandler(&mockService{}, &mockValidator{})
	validID := uuid.New().String()

	testCases := []struct {
		name           string
		payload        models.UpdateEventRequest
		expectedStatus int
	}{
		{"valid request", models.UpdateEventRequest{ID: validID, UserID: 1, Date: "2025-09-09", Text: "Updated Event"}, http.StatusOK},
		{"invalid ID", models.UpdateEventRequest{ID: "invalid-uuid", UserID: 1, Date: "2025-09-09", Text: "Updated Event"}, http.StatusBadRequest},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.payload)
			req := httptest.NewRequest(http.MethodPost, "/update_event", bytes.NewReader(body))
			w := httptest.NewRecorder()

			h.updateEvent(w, req)

			if w.Result().StatusCode != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, w.Result().StatusCode)
			}
		})
	}
}

func TestHandler_DeleteEvent(t *testing.T) {
	h := NewHandler(&mockService{}, &mockValidator{})
	validID := uuid.New().String()

	testCases := []struct {
		name           string
		payload        models.DeleteEventRequest
		expectedStatus int
	}{
		{"valid request", models.DeleteEventRequest{ID: validID}, http.StatusOK},
		{"invalid ID", models.DeleteEventRequest{ID: "bad-id"}, http.StatusBadRequest},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.payload)
			req := httptest.NewRequest(http.MethodPost, "/delete_event", bytes.NewReader(body))
			w := httptest.NewRecorder()

			h.deleteEvent(w, req)

			if w.Result().StatusCode != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, w.Result().StatusCode)
			}
		})
	}
}

func TestHandler_EventsForDay(t *testing.T) {
	h := NewHandler(&mockService{}, &mockValidator{})

	testCases := []struct {
		name           string
		userID         string
		date           string
		expectedStatus int
	}{
		{"valid request", "1", "2025-09-09", http.StatusOK},
		{"invalid user_id", "abc", "2025-09-09", http.StatusBadRequest},
		{"invalid date", "1", "2025-13-99", http.StatusBadRequest},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/events_for_day?user_id="+tc.userID+"&date="+tc.date, nil)
			w := httptest.NewRecorder()

			h.eventsForDay(w, req)

			if w.Result().StatusCode != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, w.Result().StatusCode)
			}
		})
	}
}

func TestHandler_EventsForWeek(t *testing.T) {
	h := NewHandler(&mockService{}, &mockValidator{})

	testCases := []struct {
		name           string
		userID         string
		date           string
		expectedStatus int
	}{
		{"valid request", "1", "2025-09-09", http.StatusOK},
		{"invalid user_id", "abc", "2025-09-09", http.StatusBadRequest},
		{"invalid date", "1", "2025-13-99", http.StatusBadRequest},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/events_for_week?user_id="+tc.userID+"&date="+tc.date, nil)
			w := httptest.NewRecorder()

			h.eventsForWeek(w, req)

			if w.Result().StatusCode != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, w.Result().StatusCode)
			}
		})
	}
}

func TestHandler_EventsForMonth(t *testing.T) {
	h := NewHandler(&mockService{}, &mockValidator{})

	testCases := []struct {
		name           string
		userID         string
		date           string
		expectedStatus int
	}{
		{"valid request", "1", "2025-09", http.StatusOK},
		{"invalid user_id", "abc", "2025-09", http.StatusBadRequest},
		{"invalid date", "1", "2025-13", http.StatusBadRequest},
		{"wrong format", "1", "2025-09-09", http.StatusBadRequest},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				"/events_for_month?user_id="+tc.userID+"&date="+tc.date,
				nil,
			)
			w := httptest.NewRecorder()

			h.eventsForMonth(w, req)

			if w.Result().StatusCode != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, w.Result().StatusCode)
			}
		})
	}
}
