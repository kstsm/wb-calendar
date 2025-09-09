package models

// CreateEventRequest представляет структуру запроса для создания нового события.
type CreateEventRequest struct {
	UserID int    `json:"user_id" validate:"required,min=1"`
	Date   string `json:"date" validate:"required,datetime=2006-01-02"`
	Text   string `json:"text" validate:"required,min=1"`
}

// UpdateEventRequest представляет структуру запроса для обновления существующего события.
type UpdateEventRequest struct {
	ID     string `json:"id" validate:"required,uuid4"`
	UserID int    `json:"user_id" validate:"required,gt=0"`
	Date   string `json:"date" validate:"required"`
	Text   string `json:"text" validate:"required"`
}

// DeleteEventRequest представляет структуру запроса для удаления события.
type DeleteEventRequest struct {
	ID string `json:"id"`
}
