package handler

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/kstsm/wb-calendar/internal/service"
	"github.com/kstsm/wb-calendar/internal/validatorx"
	"net/http"
)

// Router интерфейс для создания нового маршрутизатора.
type Router interface {
	NewRouter() http.Handler
}

// Handler структура с сервисом и валидатором для обработки запросов.
type Handler struct {
	Service  service.EventService
	Validate validatorx.ValidatorI
}

// NewHandler создает новый объект Handler.
func NewHandler(service service.EventService, validate validatorx.ValidatorI) *Handler {
	return &Handler{
		Service:  service,
		Validate: validate,
	}
}

// NewRouter создает и возвращает новый HTTP маршрутизатор с зарегистрированными маршрутами.
func (h *Handler) NewRouter() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)

	r.Post("/create_event", h.createEvent)
	r.Post("/update_event", h.updateEvent)
	r.Post("/delete_event", h.deleteEvent)

	r.Get("/events_for_day", h.eventsForDay)
	r.Get("/events_for_week", h.eventsForWeek)
	r.Get("/events_for_month", h.eventsForMonth)

	return r
}
