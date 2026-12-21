package api

import (
	"log"
	"net/http"
	"os"

	"github.com/erfan-goodarzi/booking-event-api/internal/config"
	"github.com/erfan-goodarzi/booking-event-api/internal/db"
	"github.com/erfan-goodarzi/booking-event-api/internal/store"
	"github.com/erfan-goodarzi/booking-event-api/migrations"
	"github.com/erfan-goodarzi/booking-event-api/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	Event    *EventHandler
	Ticket   *TicketHandler
	User     *UserHandler
	Booking  *BookingHandler
	Playlist *PlaylistHandler
}

type Application struct {
	Config   *config.Config
	Logger   *log.Logger
	Response *APIResponse
	Handlers *Handler
	DB       db.DB
}

func NewApplication() (*Application, error) {
	cfg := config.Load()
	dsn := cfg.DB.DSN()

	dbConfig := db.DatabaseConfig{Driver: "pgx", DSN: dsn}

	pgDB, err := db.ConnectDB(dbConfig)
	if err != nil {
		return nil, err
	}

	err = db.MigrateFs(pgDB, migrations.FS, ".")
	if err != nil {
		return nil, err
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	apiResponse := &APIResponse{}
	validate := validation.New()

	eventStore := store.NewPostgresEventStore(pgDB)
	userStore := store.NewPostgresUserStore(pgDB)
	ticketStore := store.NewPostgresTicketStore(pgDB)
	bookingStore := store.NewPostgresBookingStore(pgDB)
	playlistStore := store.NewPostgresPlaylistStore(pgDB)

	eventHandler := NewEventHandler(eventStore, validate, logger, apiResponse)
	userHandler := NewUserHandler(userStore, cfg.JWTSecret, validate, logger, apiResponse)
	ticketHandler := NewTicketHandler(ticketStore, eventStore, validate, logger, apiResponse)
	bookingHandler := NewBookingHandler(bookingStore, eventStore, validate, logger, apiResponse)
	playlistHandler := NewPlaylistHandler(playlistStore, validate, logger, apiResponse)

	handlers := &Handler{
		Event:    eventHandler,
		User:     userHandler,
		Ticket:   ticketHandler,
		Booking:  bookingHandler,
		Playlist: playlistHandler,
	}

	app := &Application{
		Config:   cfg,
		Logger:   logger,
		Response: apiResponse,
		Handlers: handlers,
		DB:       pgDB,
	}

	return app, nil
}

// HealthCheck godoc
// @Tags Health
// @Produce json
// @Security BearerAuth
// @Success 200 {object} api.HealthCheckResponse
// @Failure 503 {object} api.HealthCheckErrorResponse
// @Router /health [get]
func (a *Application) HealthCheck(c *gin.Context) {
	if err := a.DB.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db unavailable"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
