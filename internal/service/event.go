package service

import (
	"github.com/google/uuid"
	"github.com/kstsm/wb-calendar/internal/models"
)

// CreateEvent создаёт новое событие, генерируя UUID и сохраняет его через репозиторий. Возвращает созданное событие или ошибку.
func (s *Service) CreateEvent(userID int, date models.Date, text string) (*models.Event, error) {
	event := &models.Event{
		ID:     uuid.New(),
		UserID: userID,
		Date:   date,
		Text:   text,
	}
	if err := s.repo.Create(event); err != nil {
		return nil, err
	}

	return event, nil
}

// UpdateEvent обновляет существующее событие по id. Возвращает обновлённое событие или ошибку.
func (s *Service) UpdateEvent(id uuid.UUID, userID int, date models.Date, text string) (*models.Event, error) {
	event := &models.Event{
		ID:     id,
		UserID: userID,
		Date:   date,
		Text:   text,
	}
	if err := s.repo.Update(event); err != nil {
		return nil, err
	}

	return event, nil
}

// DeleteEvent удаляет событие по UUID.
func (s *Service) DeleteEvent(id uuid.UUID) error {
	return s.repo.Delete(id)
}

// GetEventsForDay возвращают список событий пользователя за день.
func (s *Service) GetEventsForDay(userID int, date models.Date) ([]*models.Event, error) {
	return s.repo.GetEventsForDay(userID, date)
}

// GetEventsForWeek возвращают список событий пользователя неделю.
func (s *Service) GetEventsForWeek(userID int, date models.Date) ([]*models.Event, error) {
	return s.repo.GetEventsForWeek(userID, date)
}

// GetEventsForMonth возвращают список событий пользователя за месяц.
func (s *Service) GetEventsForMonth(userID int, date models.Date) ([]*models.Event, error) {
	return s.repo.GetEventsForMonth(userID, date)
}
