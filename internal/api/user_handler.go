package api

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/erfan-goodarzi/booking-event-api/internal/messages"
	"github.com/erfan-goodarzi/booking-event-api/internal/models"
	"github.com/erfan-goodarzi/booking-event-api/internal/store"
	"github.com/erfan-goodarzi/booking-event-api/pkg/auth"
	"github.com/erfan-goodarzi/booking-event-api/pkg/validation"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	user      store.UserStore
	jwtSecret string
	validate  *validator.Validate
	logger    *log.Logger
	response  *APIResponse
}

func NewUserHandler(user store.UserStore, jwtSecret string, validate *validator.Validate, logger *log.Logger, response *APIResponse) *UserHandler {
	return &UserHandler{
		user:      user,
		jwtSecret: jwtSecret,
		validate:  validate,
		logger:    logger,
		response:  response,
	}
}

// Signup godoc
// @Summary Register a new user
// @Description Create a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body models.User true "User signup payload"
// @Success 201 {object} models.SignupResponse
// @Failure 409 {object} models.ErrorConflict
// @Failure 422 {object} models.ErrorValidation
// @Failure 500 {object} models.ErrorInternalServer
// @Router /auth/signup [post]
func (h *UserHandler) Signup(c *gin.Context) {
	var user models.User
	err := c.ShouldBindJSON(&user)

	if err != nil {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "PAYLOAD_NOT_VALID")
		return
	}

	err = h.validate.Struct(user)

	if err != nil {
		h.response.ValidationError(c, http.StatusUnprocessableEntity, "VALIDATION_FAILED", validation.FormatValidationErrors(err))
		return
	}

	err = h.user.Create(&user)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrEmailTaken):
			h.response.RespondError(c, http.StatusConflict, "EMAIL_ALREADY_EXISTS")
		case errors.Is(err, store.ErrUsernameTaken):
			h.response.RespondError(c, http.StatusConflict, "USERNAME_ALREADY_EXISTS")
		default:
			h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		}
		return
	}

	h.response.RespondSuccess(c, http.StatusCreated, messages.SignupSuccess, models.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	})
}

// Login godoc
// @Summary Authenticate user
// @Description Login with email and password, returns access token
// @Tags Auth
// @Accept json
// @Produce json
// @Param credentials body models.User true "Login credentials (email and password)"
// @Success 200 {object} models.LoginResponse
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 500 {object} models.ErrorInternalServer
// @Failure 422 {object} models.ErrorValidation
// @Router /auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var user models.User
	err := c.ShouldBindJSON(&user)

	if err != nil {
		h.response.RespondError(c, http.StatusUnprocessableEntity, "PAYLOAD_NOT_VALID")
		return
	}

	err = h.validate.Struct(user)

	if err != nil {
		h.response.ValidationError(c, http.StatusUnprocessableEntity, "VALIDATION_FAILED", validation.FormatValidationErrors(err))
		return
	}

	err = h.user.ValidateCredential(&user)

	if err != nil {
		if errors.Is(err, store.ErrInvalidCredentials) {
			h.response.RespondError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS")
			return
		}
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	tokens, err := auth.GenerateToken(h.jwtSecret, user.Email, user.ID)

	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	err = h.user.SaveRefreshToken(user.ID, tokens.RefreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	c.SetCookie("refresh_token", tokens.RefreshToken, 7*24*60*60, "/", "", false, true)

	h.response.RespondLogin(c, http.StatusOK, messages.LoginSuccess, tokens.AccessToken)
}

// Refresh godoc
// @Summary Refresh access token
// @Description Exchange refresh cookie for a new access token
// @Tags Auth
// @Produce json
// @Success 200 {object} models.LoginResponse
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 500 {object} models.ErrorInternalServer
// @Router /auth/refresh [post]
func (h *UserHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		h.response.RespondError(c, http.StatusUnauthorized, "MISSING_REFRESH_TOKEN")
		return
	}

	user, err := h.user.GetByRefreshToken(refreshToken)
	if err != nil {
		if errors.Is(err, store.ErrRefreshTokenInvalid) {
			h.response.RespondError(c, http.StatusUnauthorized, "INVALID_REFRESH_TOKEN")
			return
		}
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	err = h.user.DeleteRefreshToken(refreshToken)
	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	tokens, err := auth.GenerateToken(h.jwtSecret, user.Email, user.ID)
	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	err = h.user.SaveRefreshToken(user.ID, tokens.RefreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	c.SetCookie("refresh_token", tokens.RefreshToken, 7*24*60*60, "/", "", false, true)
	h.response.RespondLogin(c, http.StatusOK, messages.RefreshSuccess, tokens.AccessToken)
}

// Logout godoc
// @Summary Logout user
// @Description Invalidate refresh token and clear cookie
// @Tags Auth
// @Produce json
// @Success 200 {object} models.LogoutResponse
// @Failure 401 {object} models.ErrorUnauthorized
// @Failure 500 {object} models.ErrorInternalServer
// @Router /auth/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		h.response.RespondError(c, http.StatusUnauthorized, "MISSING_REFRESH_TOKEN")
		return
	}

	err = h.user.DeleteRefreshToken(refreshToken)
	if err != nil {
		h.response.RespondError(c, http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}

	c.SetCookie("refresh_token", "", -1, "/", "", true, true)
	h.response.RespondSuccess(c, http.StatusOK, messages.LogoutSuccess)
}
