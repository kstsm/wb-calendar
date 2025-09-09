package service

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kstsm/wb-calendar/internal/models"
)

type mockRepo struct {
	createErr, updateErr, deleteErr error
	events                          []*models.Event
}

func (m *mockRepo) Create(e *models.Event) error {
	return m.createErr
}

func (m *mockRepo) Update(e *models.Event) error {
	return m.updateErr
}

func (m *mockRepo) Delete(id uuid.UUID) error {
	return m.deleteErr
}

func (m *mockRepo) GetEventsForDay(userID int, date models.Date) ([]*models.Event, error) {
	if m.events == nil {
		return nil, errors.New("not found")
	}
	return m.events, nil
}

func (m *mockRepo) GetEventsForWeek(userID int, date models.Date) ([]*models.Event, error) {
	if m.events == nil {
		return nil, errors.New("not found")
	}
	return m.events, nil
}

func (m *mockRepo) GetEventsForMonth(userID int, date models.Date) ([]*models.Event, error) {
	if m.events == nil {
		return nil, errors.New("not found")
	}
	return m.events, nil
}

func TestService_CreateEvent(t *testing.T) {
	repo := &mockRepo{}
	s := &Service{repo: repo}

	date := models.Date{Time: time.Now()}
	text := "Test Event"
	userID := 1

	event, err := s.CreateEvent(userID, date, text)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if event.Text != text || event.UserID != userID || !event.Date.Time.Equal(date.Time) {
		t.Errorf("event data mismatch")
	}

	repo.createErr = errors.New("create error")
	_, err = s.CreateEvent(userID, date, text)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestService_UpdateEvent(t *testing.T) {
	repo := &mockRepo{}
	s := &Service{repo: repo}

	date := models.Date{Time: time.Now()}
	text := "Updated Event"
	userID := 1
	id := uuid.New()

	event, err := s.UpdateEvent(id, userID, date, text)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if event.ID != id || event.Text != text || event.UserID != userID {
		t.Errorf("event data mismatch")
	}

	repo.updateErr = errors.New("update error")
	_, err = s.UpdateEvent(id, userID, date, text)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestService_DeleteEvent(t *testing.T) {
	repo := &mockRepo{}
	s := &Service{repo: repo}

	id := uuid.New()
	err := s.DeleteEvent(id)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	repo.deleteErr = errors.New("delete error")
	err = s.DeleteEvent(id)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestService_GetEvents(t *testing.T) {
	date := models.Date{Time: time.Now()}
	events := []*models.Event{
		{ID: uuid.New(), UserID: 1, Date: date, Text: "E1"},
	}

	repo := &mockRepo{events: events}
	s := &Service{repo: repo}

	res, err := s.GetEventsForDay(1, date)
	if err != nil || len(res) != 1 {
		t.Errorf("expected events, got error %v", err)
	}

	res, err = s.GetEventsForWeek(1, date)
	if err != nil || len(res) != 1 {
		t.Errorf("expected events, got error %v", err)
	}

	res, err = s.GetEventsForMonth(1, date)
	if err != nil || len(res) != 1 {
		t.Errorf("expected events, got error %v", err)
	}
}
