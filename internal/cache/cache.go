package storage

import (
	"sync"

	"github.com/google/uuid"
	"github.com/kstsm/wb-calendar/internal/models"
)

// RepositoryI описывает интерфейс для работы с хранилищем событий.
type RepositoryI interface {
	Create(event *models.Event) error
	Update(event *models.Event) error
	Delete(id uuid.UUID) error
	GetEventsForDay(userID int, date models.Date) ([]*models.Event, error)
	GetEventsForWeek(userID int, date models.Date) ([]*models.Event, error)
	GetEventsForMonth(userID int, date models.Date) ([]*models.Event, error)
}

// Storage представляет собой реализацию интерфейса RepositoryI.
type Storage struct {
	mu      sync.RWMutex
	storage map[uuid.UUID]*models.Event
}

// NewStorage создает новое хранилище событий в памяти.
func NewStorage() RepositoryI {
	return &Storage{
		storage: make(map[uuid.UUID]*models.Event),
	}
}
