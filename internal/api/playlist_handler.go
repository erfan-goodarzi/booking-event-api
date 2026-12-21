package api

import (
	"database/sql"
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

type PlaylistHandler struct {
	playlistStore store.PlaylistStore
	validate      *validator.Validate
	logger        *log.Logger
	response      *APIResponse
}

func NewPlaylistHandler(playlistStore store.PlaylistStore, validate *validator.Validate, logger *log.Logger, response *APIResponse) *PlaylistHandler {
	return &PlaylistHandler{
		playlistStore: playlistStore,
		validate:      validate,
		logger:        logger,
		response:      response,
	}
}

// GetAll godoc
// @Summary Playlists
// @Description Get all Playlists
// @Tags Playlist
// @Produce json
// @Success 200 {object} models.PlaylistListResponse
// @Failure 500 {object} models.ErrorInternalServer
// @Router /playlist [get]
func (h *PlaylistHandler) GetAll(c *gin.Context) {
	playlists, err := h.playlistStore.GetAllByUser(c.GetString("userId"))

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondRetrievedSuccess(c, http.StatusOK, playlists)
}

// GetById godoc
// @Summary Get playlist by ID
// @Description Get an playlist by its ID
// @Tags Playlist
// @Produce json
// @Param id path string true "Playlist ID"
// @Success 200 {object} models.PlaylistResponse
// @Failure 404 {object} models.ErrorNotFound
// @Failure 500 {object} models.ErrorInternalServer
// @Router /playlist/{id} [get]
func (h *PlaylistHandler) GetByID(c *gin.Context) {
	id, err := params.ParseID(c)

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	if !h.requireOwner(c, id) {
		return
	}

	playlist, err := h.playlistStore.GetByID(id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.response.RespondError(c, http.StatusNotFound, "PLAYLIST_NOT_FOUND")
			return
		}
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondRetrievedSuccess(c, http.StatusOK, playlist)
}

func (h *PlaylistHandler) requireOwner(c *gin.Context, playlistID string) bool {
	owner, err := h.playlistStore.GetOwner(playlistID)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		h.response.RespondError(c, http.StatusNotFound, "PLAYLIST_NOT_FOUND")
		return false
	case err != nil:
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return false
	case owner != c.GetString("userId"):
		h.response.RespondError(c, http.StatusForbidden, "ACCESS_DENIED")
		return false
	}

	return true
}

// CreatePlaylist godoc
// @Summary Create a Playlist
// @Description Create a new Playlist (authenticated)
// @Tags Playlist
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param playlist body models.CreatePlaylistRequest true "Playlist payload"
// @Success 201 {object} models.PlaylistResponse
// @Failure 422 {object} models.ErrorBadRequest
// @Failure 404 {object} models.ErrorNotFound
// @Failure 500 {object} models.ErrorInternalServer
// @Router /playlist [post]
func (h *PlaylistHandler) Create(c *gin.Context) {
	var payload models.CreatePlaylistRequest

	err := c.ShouldBindJSON(&payload)

	if err != nil {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "PAYLOAD_NOT_VALID")
		return
	}

	playlist := &models.Playlist{
		Name:   payload.Name,
		Color:  payload.Color,
		UserID: c.GetString("userId"),
	}

	err = h.validate.Struct(payload)

	if err != nil {
		h.response.ValidationError(c, http.StatusUnprocessableEntity, "VALIDATION_FAILED", validation.FormatValidationErrors(err))
		return
	}

	createdPlaylist, err := h.playlistStore.Create(playlist)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "FAILED_TO_REGISTER")
		return
	}

	h.response.RespondSuccess(c, http.StatusCreated, messages.CreatePlaylistSuccess, createdPlaylist)
}

// Update godoc
// @Summary Update an playlist
// @Description Update an existing playlist (authenticated, owner only)
// @Tags Playlist
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Param playlist body models.PatchPlaylistRequest true "Patch payload"
// @Success 200 {object} models.Playlist
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 403 {object} models.ErrorForbidden
// @Failure 404 {object} models.ErrorNotFound
// @Failure 422 {object} models.ErrorBadRequest
// @Router /playlist/{id} [put]
func (h *PlaylistHandler) Update(c *gin.Context) {
	id, err := params.ParseID(c)

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	if !h.requireOwner(c, id) {
		return
	}

	existingPlaylist, err := h.playlistStore.GetByID(id)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	var partialPlaylist models.PatchPlaylistRequest

	err = c.ShouldBindJSON(&partialPlaylist)

	if err != nil {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "PAYLOAD_NOT_VALID")
		return
	}

	err = h.validate.Struct(partialPlaylist)

	if err != nil {
		h.response.ValidationError(c, http.StatusUnprocessableEntity, "VALIDATION_FAILED", validation.FormatValidationErrors(err))
		return
	}

	store.ApplyPlaylistPatch(existingPlaylist, partialPlaylist)

	updatedPlaylist, err := h.playlistStore.Update(existingPlaylist)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondSuccess(c, http.StatusOK, messages.UpdatePlaylistSuccess, updatedPlaylist)
}

// Delete godoc
// @Summary Delete an playlist
// @Description Delete an playlist by ID (authenticated, owner only)
// @Tags Playlist
// @Produce json
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Success 200 {object} models.PlaylistDeleteSuccess
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 403 {object} models.ErrorForbidden
// @Failure 422 {object} models.ErrorBadRequest
// @Router /playlist/{id} [delete]
func (h *PlaylistHandler) Delete(c *gin.Context) {
	id, err := params.ParseID(c)

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	if !h.requireOwner(c, id) {
		return
	}

	err = h.playlistStore.Delete(id)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondSuccess(c, http.StatusOK, messages.DeletePlaylistSuccess)
}

// AddEventToPlaylist godoc
// @Summary Add an event to playlist
// @Description Add an event to playlist
// @Tags Playlist
// @Accept json
// @Produce json
// @Param eventId path string true "Event ID"
// @Param playlistId path string true "Playlist ID"
// @Param playlist body models.PlaylistPublicStatus true "payload"
// @Success 201 {object} models.PlaylistEventSuccess
// @Failure 404 {object} models.ErrorNotFound
// @Failure 500 {object} models.ErrorInternalServer
// @Failure 409 {object} models.BookingErrConflict
// @Router /playlist/{playlistId}/events/{eventId} [post]
func (h *PlaylistHandler) AddEvent(c *gin.Context) {
	eventID, err := params.ParseParam(c, "eventId")

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	playlistID, err := params.ParseParam(c, "playlistId")

	if err != nil {
		h.response.RespondError(c, http.StatusNotFound, "ID_NOT_FOUND")
		return
	}

	if !h.requireOwner(c, playlistID) {
		return
	}

	var publicStatus models.PlaylistPublicStatus

	err = c.ShouldBindJSON(&publicStatus)

	if err != nil {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "PAYLOAD_NOT_VALID")
		return
	}

	err = h.validate.Struct(publicStatus)

	if err != nil {
		h.response.ValidationError(c, http.StatusUnprocessableEntity, "VALIDATION_FAILED", validation.FormatValidationErrors(err))
		return
	}

	err = h.playlistStore.AddEvent(playlistID, eventID, publicStatus.Public)

	if err != nil {
		if errors.Is(err, store.ErrEventAlreadyInPlaylist) {
			h.response.RespondError(c, http.StatusConflict, "EVENT_ALREADY_IN_PLAYLIST")
			return
		}
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	h.response.RespondSuccess(c, http.StatusCreated, messages.PlaylistEventSuccess)
}
