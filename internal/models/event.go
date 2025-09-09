package models

import (
	"github.com/google/uuid"
)

// Event представляет структуру события в календаре.
type Event struct {
	ID     uuid.UUID `json:"id"`
	UserID int       `json:"user_id"`
	Date   Date      `json:"date"`
	Text   string    `json:"text"`
}
