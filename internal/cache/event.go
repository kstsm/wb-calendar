package storage

import (
	"github.com/google/uuid"
	"github.com/kstsm/wb-calendar/internal/apperrors"
	"github.com/kstsm/wb-calendar/internal/models"
)

// Create добавляет новое событие в хранилище.
func (s *Storage) Create(event *models.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.storage[event.ID]; ok {
		return apperrors.ErrEventAlreadyExists
	}
	s.storage[event.ID] = event

	return nil
}

// Update обновляет существующее событие в хранилище.
func (s *Storage) Update(event *models.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.storage[event.ID]; !ok {
		return apperrors.ErrEventNotFound
	}
	s.storage[event.ID] = event

	return nil
}

// Delete удаляет событие из хранилища по ID.
func (s *Storage) Delete(id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.storage[id]; !ok {
		return apperrors.ErrEventNotFound
	}
	delete(s.storage, id)

	return nil
}

// GetEventsForDay возвращает все события пользователя за указанный день.
func (s *Storage) GetEventsForDay(userID int, date models.Date) ([]*models.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*models.Event
	for _, e := range s.storage {
		if e.UserID == userID && e.Date == date {
			result = append(result, e)
		}
	}
	if len(result) == 0 {
		return nil, apperrors.ErrEventNotFound
	}

	return result, nil
}

// GetEventsForWeek возвращает все события пользователя за указанную неделю.
func (s *Storage) GetEventsForWeek(userID int, date models.Date) ([]*models.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	year, week := date.ISOWeek()
	var result []*models.Event
	for _, e := range s.storage {
		eYear, eWeek := e.Date.ISOWeek()
		if e.UserID == userID && year == eYear && week == eWeek {
			result = append(result, e)
		}
	}
	if len(result) == 0 {
		return nil, apperrors.ErrEventNotFound
	}

	return result, nil
}

// GetEventsForMonth возвращает все события пользователя за указанный месяц.
func (s *Storage) GetEventsForMonth(userID int, date models.Date) ([]*models.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	year, month := date.Year(), date.Month()
	var result []*models.Event
	for _, e := range s.storage {
		if e.UserID == userID && e.Date.Year() == year && e.Date.Month() == month {
			result = append(result, e)
		}
	}
	if len(result) == 0 {
		return nil, apperrors.ErrEventNotFound
	}

	return result, nil
}
