package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/erfan-goodarzi/booking-event-api/internal/messages"
	"github.com/erfan-goodarzi/booking-event-api/internal/models"
	"github.com/erfan-goodarzi/booking-event-api/internal/store"
	"github.com/erfan-goodarzi/booking-event-api/pkg/params"
	"github.com/erfan-goodarzi/booking-event-api/pkg/validation"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type EventHandler struct {
	eventStore store.EventStore
	validate   *validator.Validate
	logger     *log.Logger
	response   *APIResponse
}

func NewEventHandler(eventStore store.EventStore, validate *validator.Validate, logger *log.Logger, response *APIResponse) *EventHandler {
	return &EventHandler{
		eventStore: eventStore,
		validate:   validate,
		logger:     logger,
		response:   response,
	}
}

// GetAll godoc
// @Summary List events
// @Description Get all events
// @Tags Events
// @Produce json
// @Param search query string false "Search"
// @Param location query string false "Location"
// @Param from query string false "Start Date"
// @Param to query string false "End Date"
// @Success 200 {object} models.EventListResponse
// @Failure 500 {object} models.ErrorInternalServer
// @Router /events [get]
func (h *EventHandler) GetAll(c *gin.Context) {
	filter := models.EventFilter{
		Search:   c.Query("search"),
		Location: c.Query("location"),
	}

	from := c.Query("from")
	if from != "" {
		filter.From, _ = time.Parse(time.RFC3339, from)
	}

	to := c.Query("to")
	if to != "" {
		filter.To, _ = time.Parse(time.RFC3339, to)
	}

	events, err := h.eventStore.GetAll(filter)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondRetrievedSuccess(c, http.StatusOK, events)
}

// GetById godoc
// @Summary Get event by ID
// @Description Get an event by its ID
// @Tags Events
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {object} models.EventResponse
// @Failure 404 {object} models.ErrorNotFound
// @Failure 500 {object} models.ErrorInternalServer
// @Router /events/{id} [get]
func (h *EventHandler) GetByID(c *gin.Context) {
	id, err := params.ParseID(c)

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	event, err := h.eventStore.GetByID(id)

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "EVENT_NOT_FOUND")
		return
	}

	h.response.RespondRetrievedSuccess(c, http.StatusOK, event)
}

// Create godoc
// @Summary Create an event
// @Description Create a new event (authenticated)
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param event body models.CreateEventRequest true "Event payload"
// @Success 201 {object} models.Event
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 422 {object} models.ErrorBadRequest
// @Failure 500 {object} models.ErrorInternalServer
// @Router /events [post]
func (h *EventHandler) Create(c *gin.Context) {
	var payload models.CreateEventRequest
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "PAYLOAD_NOT_VALID")
		return
	}

	err = h.validate.Struct(payload)

	if err != nil {
		h.response.ValidationError(c, http.StatusUnprocessableEntity, "VALIDATION_FAILED", validation.FormatValidationErrors(err))
		return
	}

	event := models.Event{
		Title:       payload.Title,
		Description: payload.Description,
		Location:    payload.Location,
		DateTime:    payload.DateTime,
		UserID:      c.GetString("userId"),
		Duration:    payload.Duration,
	}

	createdEvent, err := h.eventStore.Create(&event)
	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondSuccess(c, http.StatusCreated, messages.CreateEventSuccess, createdEvent)
}

// Update godoc
// @Summary Update an event
// @Description Update an existing event (authenticated, owner only)
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param event body models.PatchEventRequest true "Patch payload"
// @Success 200 {object} models.Event
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 403 {object} models.ErrorForbidden
// @Failure 404 {object} models.ErrorNotFound
// @Failure 422 {object} models.ErrorBadRequest
// @Router /events/{id} [put]
func (h *EventHandler) Update(c *gin.Context) {
	id, err := params.ParseID(c)
	currentUserID := c.GetString("userId")

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	existingEvent, err := h.eventStore.GetByID(id)

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "EVENT_NOT_FOUND")
		return
	}

	if existingEvent == nil {
		h.response.RespondError(c, http.StatusNotFound, "EVENT_NOT_FOUND")
		return
	}

	var partialEvent models.PatchEventRequest

	err = c.ShouldBindJSON(&partialEvent)

	if err != nil {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "PAYLOAD_NOT_VALID")
		return
	}

	err = h.validate.Struct(partialEvent)

	if err != nil {
		h.response.ValidationError(c, http.StatusUnprocessableEntity, "VALIDATION_FAILED", validation.FormatValidationErrors(err))
		return
	}

	eventOwner, err := h.eventStore.GetOwner(id)

	if errors.Is(err, sql.ErrNoRows) {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "EVENT_NOT_EXIST")
		return
	}

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	if eventOwner != currentUserID {
		h.response.RespondError(c, http.StatusForbidden, "ACCESS_DENIED")
		return
	}

	store.ApplyEventPatch(existingEvent, partialEvent)

	updatedEvent, err := h.eventStore.Update(existingEvent)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondSuccess(c, http.StatusOK, messages.UpdateEventSuccess, updatedEvent)
}

// Delete godoc
// @Summary Delete an event
// @Description Delete an event by ID (authenticated, owner only)
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} models.EventDeleteSuccess
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 403 {object} models.ErrorForbidden
// @Failure 422 {object} models.ErrorBadRequest
// @Router /events/{id} [delete]
func (h *EventHandler) Delete(c *gin.Context) {
	id, err := params.ParseID(c)
	currentUserID := c.GetString("userId")

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	eventOwner, err := h.eventStore.GetOwner(id)

	if errors.Is(err, sql.ErrNoRows) {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "EVENT_NOT_EXIST")
		return
	}

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	if eventOwner != currentUserID {
		h.response.RespondError(c, http.StatusForbidden, "ACCESS_DENIED")
		return
	}

	err = h.eventStore.Delete(id)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondSuccess(c, http.StatusOK, messages.DeleteEventSuccess)
}
