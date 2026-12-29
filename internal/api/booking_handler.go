package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/erfan-goodarzi/booking-event-api/internal/messages"
	"github.com/erfan-goodarzi/booking-event-api/internal/models"
	"github.com/erfan-goodarzi/booking-event-api/internal/store"
	"github.com/erfan-goodarzi/booking-event-api/pkg/params"
	"github.com/erfan-goodarzi/booking-event-api/pkg/validation"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type BookingHandler struct {
	bookingStore store.BookingStore
	eventStore   store.EventStore
	validate     *validator.Validate
	logger       *log.Logger
	response     *APIResponse
}

func NewBookingHandler(bookingStore store.BookingStore, eventStore store.EventStore, validate *validator.Validate, logger *log.Logger, response *APIResponse) *BookingHandler {
	return &BookingHandler{
		bookingStore: bookingStore,
		eventStore:   eventStore,
		validate:     validate,
		logger:       logger,
		response:     response,
	}
}

// GetRegisteredEvents godoc
// @Summary Get registered events
// @Description Get the events the authenticated user has registered for, with their tickets and bookings (cancelled bookings are excluded)
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.EventListResponse
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 500 {object} models.ErrorInternalServer
// @Router /events/registered [get]
func (h *BookingHandler) GetRegisteredEvents(c *gin.Context) {
	events, err := h.eventStore.GetRegisteredByUser(c.GetString("userId"))

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondRetrievedSuccess(c, http.StatusOK, events)
}

// RegisterEvent godoc
// @Summary Book an event
// @Description Book a new ticket
// @Tags Events
// @Accept json
// @Produce json
// @Param id path string true "Ticket ID"
// @Success 201 {object} models.BookingResponse
// @Failure 404 {object} models.ErrorNotFound
// @Failure 500 {object} models.ErrorInternalServer
// @Failure 409 {object} models.BookingErrConflict
// @Router /events/tickets/{id}/register [post]
func (h *BookingHandler) RegisterEvent(c *gin.Context) {
	id, err := params.ParseID(c)

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	booking := &models.Booking{
		UserID:   c.GetString("userId"),
		TicketID: id,
		Status:   models.BookingStatusPending,
	}

	booking, err = h.bookingStore.Create(id, booking)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrAlreadyBooked):
			h.response.RespondError(c, http.StatusConflict, "TICKET_ALREADY_BOOKED")
		case errors.Is(err, store.ErrTicketSoldOut):
			h.response.RespondError(c, http.StatusConflict, "TICKET_SOLD_OUT")
		default:
			h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		}
		return
	}

	h.response.RespondSuccess(c, http.StatusCreated, messages.BookingSuccess, booking)
}

// UpdateRegistrationStatus godoc
// @Summary Update registration status
// @Description update the status of registered ticket
// @Tags Events
// @Accept json
// @Produce json
// @Param id path string true "registration ID"
// @Param status body models.PatchBookingRequest true "Patch payload"
// @Success 201 {object} models.BookingResponse
// @Failure 404 {object} models.ErrorNotFound
// @Failure 500 {object} models.ErrorInternalServer
// @Router /events/tickets/register/{id}/status [put]
func (h *BookingHandler) UpdateRegistrationStatus(c *gin.Context) {
	id, err := params.ParseID(c)

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	var partialBooking models.PatchBookingRequest

	err = c.ShouldBindJSON(&partialBooking)

	if err != nil {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "PAYLOAD_NOT_VALID")
		return
	}

	err = h.validate.Struct(partialBooking)

	if err != nil {
		h.response.ValidationError(c, http.StatusUnprocessableEntity, "VALIDATION_FAILED", validation.FormatValidationErrors(err))
		return
	}

	booking := &models.Booking{}

	store.ApplyRegistrationPatch(booking, partialBooking)

	booking, err = h.bookingStore.UpdateStatus(id, booking)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "FAILED_TO_UPDATE_STATUS")
		return
	}

	h.response.RespondSuccess(c, http.StatusCreated, messages.BookingStatusSuccess, booking)
}
