package storage

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kstsm/wb-calendar/internal/apperrors"
	"github.com/kstsm/wb-calendar/internal/models"
)

func newTestStorage() *Storage {
	return &Storage{
		storage: make(map[uuid.UUID]*models.Event),
	}
}

func TestStorage_Create(t *testing.T) {
	s := newTestStorage()
	date := models.Date{Time: time.Now()}
	event := &models.Event{
		ID:     uuid.New(),
		UserID: 1,
		Date:   date,
		Text:   "Test Event",
	}

	if err := s.Create(event); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := s.Create(event); err != apperrors.ErrEventAlreadyExists {
		t.Errorf("expected ErrEventAlreadyExists, got %v", err)
	}
}

func TestStorage_Update(t *testing.T) {
	s := newTestStorage()
	date := models.Date{Time: time.Now()}
	event := &models.Event{ID: uuid.New(), UserID: 1, Date: date, Text: "Old"}

	if err := s.Update(event); err != apperrors.ErrEventNotFound {
		t.Errorf("expected ErrEventNotFound, got %v", err)
	}

	s.Create(event)
	event.Text = "Updated"
	if err := s.Update(event); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if s.storage[event.ID].Text != "Updated" {
		t.Errorf("update did not apply")
	}
}

func TestStorage_Delete(t *testing.T) {
	s := newTestStorage()
	event := &models.Event{ID: uuid.New(), UserID: 1, Date: models.Date{Time: time.Now()}, Text: "ToDelete"}

	if err := s.Delete(event.ID); err != apperrors.ErrEventNotFound {
		t.Errorf("expected ErrEventNotFound, got %v", err)
	}

	s.Create(event)
	if err := s.Delete(event.ID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if _, ok := s.storage[event.ID]; ok {
		t.Errorf("event was not deleted")
	}
}

func TestStorage_GetEventsForDay(t *testing.T) {
	s := newTestStorage()
	date := models.Date{Time: time.Date(2025, 9, 9, 0, 0, 0, 0, time.UTC)}
	event := &models.Event{ID: uuid.New(), UserID: 1, Date: date, Text: "Day Event"}
	s.Create(event)

	res, err := s.GetEventsForDay(1, date)
	if err != nil || len(res) != 1 {
		t.Errorf("expected 1 event, got %v, err %v", len(res), err)
	}

	_, err = s.GetEventsForDay(2, date)
	if err != apperrors.ErrEventNotFound {
		t.Errorf("expected ErrEventNotFound, got %v", err)
	}
}

func TestStorage_GetEventsForWeek(t *testing.T) {
	s := newTestStorage()
	date := models.Date{Time: time.Date(2025, 9, 9, 0, 0, 0, 0, time.UTC)}
	event := &models.Event{ID: uuid.New(), UserID: 1, Date: date, Text: "Week Event"}
	s.Create(event)

	res, err := s.GetEventsForWeek(1, date)
	if err != nil || len(res) != 1 {
		t.Errorf("expected 1 event, got %v, err %v", len(res), err)
	}

	_, err = s.GetEventsForWeek(2, date)
	if err != apperrors.ErrEventNotFound {
		t.Errorf("expected ErrEventNotFound, got %v", err)
	}
}

func TestStorage_GetEventsForMonth(t *testing.T) {
	s := newTestStorage()
	date := models.Date{Time: time.Date(2025, 9, 9, 0, 0, 0, 0, time.UTC)}
	event := &models.Event{ID: uuid.New(), UserID: 1, Date: date, Text: "Month Event"}
	s.Create(event)

	res, err := s.GetEventsForMonth(1, date)
	if err != nil || len(res) != 1 {
		t.Errorf("expected 1 event, got %v, err %v", len(res), err)
	}

	_, err = s.GetEventsForMonth(2, date)
	if err != apperrors.ErrEventNotFound {
		t.Errorf("expected ErrEventNotFound, got %v", err)
	}
}
