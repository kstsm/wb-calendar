package handler

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/gookit/slog"
	"github.com/kstsm/wb-calendar/internal/apperrors"
	"github.com/kstsm/wb-calendar/internal/models"
	"github.com/kstsm/wb-calendar/internal/utils"
	"net/http"
	"strconv"
)

// createEvent обрабатывает POST-запрос на создание нового события.
func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	var req models.CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("Failed to decode create request", "error", err)
		utils.WriteError(w, http.StatusBadRequest, "Invalid request payload: "+err.Error())
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		slog.Warn("Validation failed for create request", "error", err)
		utils.WriteError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	date, ok := utils.ParseDateOrWriteError(w, req.Date)
	if !ok {
		return
	}

	resp, err := h.Service.CreateEvent(req.UserID, date, req.Text)
	if err != nil {
		slog.Warn("Failed to create event", "user_id", req.UserID, "date", req.Date, "error", err)
		switch {
		case errors.Is(err, apperrors.ErrEventAlreadyExists):
			utils.WriteError(w, http.StatusConflict, "Event already exists")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "Failed to create event")
		}
		return
	}

	slog.Info("Event created successfully", "user_id", req.UserID, "date", req.Date)
	utils.SendJSON(w, http.StatusCreated, resp)
}

// updateEvent обрабатывает POST-запрос на обновление существующего события.
func (h *Handler) updateEvent(w http.ResponseWriter, r *http.Request) {
	var req models.UpdateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("Failed to decode update request", "error", err)
		utils.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		slog.Warn("Validation failed for update request", "error", err)
		utils.WriteError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	id, err := uuid.Parse(req.ID)
	if err != nil {
		slog.Warn("Invalid event ID", "id", req.ID, "error", err)
		utils.WriteError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	date, ok := utils.ParseDateOrWriteError(w, req.Date)
	if !ok {
		return
	}

	resp, err := h.Service.UpdateEvent(id, req.UserID, date, req.Text)
	if err != nil {
		slog.Warn("Failed to update event", "id", req.ID, "user_id", req.UserID, "error", err)
		switch {
		case errors.Is(err, apperrors.ErrEventNotFound):
			utils.WriteError(w, http.StatusServiceUnavailable, "Event not found")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "Failed to update event")
		}
		return
	}

	slog.Info("Event updated successfully", "id", req.ID, "user_id", req.UserID)
	utils.SendJSON(w, http.StatusOK, resp)
}

// deleteEvent обрабатывает POST-запрос на удаление события.
func (h *Handler) deleteEvent(w http.ResponseWriter, r *http.Request) {
	var req models.DeleteEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("Failed to decode delete request", "error", err)
		utils.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	id, err := uuid.Parse(req.ID)
	if err != nil {
		slog.Warn("Invalid event ID", "id", req.ID, "error", err)
		utils.WriteError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.Service.DeleteEvent(id); err != nil {
		slog.Warn("Failed to delete event", "id", req.ID, "error", err)
		switch {
		case errors.Is(err, apperrors.ErrEventNotFound):
			utils.WriteError(w, http.StatusServiceUnavailable, "Event not found")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "Failed to delete event")
		}
		return
	}

	slog.Info("Event deleted successfully", "id", req.ID)
	utils.SendJSON(w, http.StatusOK, "result:event deleted successfully")
}

// eventsForDay обрабатывает GET-запрос на получение событий для конкретного дня.
func (h *Handler) eventsForDay(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.URL.Query().Get("user_id"))
	if err != nil || userID <= 0 {
		utils.WriteError(w, http.StatusBadRequest, "Invalid or missing user_id")
		return
	}

	date, ok := utils.ParseDateOrWriteError(w, r.URL.Query().Get("date"))
	if !ok {
		return
	}

	events, err := h.Service.GetEventsForDay(userID, date)
	if err != nil {
		slog.Warn("Failed to get events for day", "user_id", userID, "date", date, "error", err)
		switch {
		case errors.Is(err, apperrors.ErrEventNotFound):
			utils.WriteError(w, http.StatusServiceUnavailable, "Events not found")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "Failed to get events")
		}
		return
	}

	slog.Info("Fetched events for day", "user_id", userID, "date", date, "count", len(events))
	utils.SendJSON(w, http.StatusOK, events)
}

// eventsForWeek обрабатывает GET-запрос на получение событий для недели.
func (h *Handler) eventsForWeek(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.URL.Query().Get("user_id"))
	if err != nil || userID <= 0 {
		utils.WriteError(w, http.StatusBadRequest, "Invalid or missing user_id")
		return
	}

	date, ok := utils.ParseDateOrWriteError(w, r.URL.Query().Get("date"))
	if !ok {
		return
	}

	events, err := h.Service.GetEventsForWeek(userID, date)
	if err != nil {
		slog.Warn("Failed to get events for week", "user_id", userID, "date", date, "error", err)
		switch {
		case errors.Is(err, apperrors.ErrEventNotFound):
			utils.WriteError(w, http.StatusServiceUnavailable, "No events found for this week")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "Failed to get events")
		}
		return
	}

	slog.Info("Fetched events for week", "user_id", userID, "date", date, "count", len(events))
	utils.SendJSON(w, http.StatusOK, events)
}

// eventsForMonth обрабатывает GET-запрос на получение событий для месяца.
func (h *Handler) eventsForMonth(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.URL.Query().Get("user_id"))
	if err != nil || userID <= 0 {
		utils.WriteError(w, http.StatusBadRequest, "Invalid or missing user_id")
		return
	}

	date, ok := utils.ParseYearMonthOrWriteError(w, r.URL.Query().Get("date"))
	if !ok {
		return
	}

	events, err := h.Service.GetEventsForMonth(userID, date)
	if err != nil {
		slog.Warn("Failed to get events for month", "user_id", userID, "date", date, "error", err)
		switch {
		case errors.Is(err, apperrors.ErrEventNotFound):
			utils.WriteError(w, http.StatusServiceUnavailable, "No events found for this month")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "Failed to get events")
		}

		return
	}

	slog.Info("Fetched events for month", "user_id", userID, "date", date, "count", len(events))
	utils.SendJSON(w, http.StatusOK, events)
}
