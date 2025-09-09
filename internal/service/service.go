package service

import (
	"github.com/google/uuid"
	"github.com/kstsm/wb-calendar/internal/cache"
	"github.com/kstsm/wb-calendar/internal/models"
)

// EventService представляет интерфейс для работы с событиями календаря.
type EventService interface {
	CreateEvent(userID int, date models.Date, text string) (*models.Event, error)
	UpdateEvent(id uuid.UUID, userID int, date models.Date, text string) (*models.Event, error)
	GetEventsForDay(userID int, date models.Date) ([]*models.Event, error)
	GetEventsForWeek(userID int, date models.Date) ([]*models.Event, error)
	GetEventsForMonth(userID int, date models.Date) ([]*models.Event, error)
	DeleteEvent(id uuid.UUID) error
}

// Service реализует интерфейс EventService.
type Service struct {
	repo storage.RepositoryI
}

// NewService создаёт новый экземпляр Service с заданным репозиторием.
func NewService(repo storage.RepositoryI) *Service {
	return &Service{
		repo: repo,
	}
}
