package store

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/erfan-goodarzi/booking-event-api/internal/db"
	"github.com/erfan-goodarzi/booking-event-api/internal/models"
)

type EventStore interface {
	GetAll(filter models.EventFilter) ([]models.Event, error)
	GetRegisteredByUser(userID string) ([]models.Event, error)
	GetByID(id string) (*models.Event, error)
	Create(*models.Event) (*models.Event, error)
	Update(*models.Event) (*models.Event, error)
	Delete(id string) error
	GetOwner(eventID string) (string, error)
}

type PostgresEventStore struct {
	db db.DB
}

func NewPostgresEventStore(db db.DB) *PostgresEventStore {
	return &PostgresEventStore{db: db}
}

func (pg *PostgresEventStore) GetAll(filter models.EventFilter) ([]models.Event, error) {
	var events []models.Event

	args := []any{}
	argIndex := 1
	where := []string{}

	if filter.Search != "" {
		where = append(where, fmt.Sprintf("e.title ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Search+"%")
		argIndex++
	}

	if filter.Location != "" {
		where = append(where, fmt.Sprintf("e.location ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Location+"%")
		argIndex++
	}

	if !filter.From.IsZero() {
		where = append(where, fmt.Sprintf("e.date_time >= $%d", argIndex))
		args = append(args, filter.From)
		argIndex++
	}

	if !filter.To.IsZero() {
		where = append(where, fmt.Sprintf("e.date_time <= $%d", argIndex))
		args = append(args, filter.To)
		argIndex++
	}

	baseQuery := `
    SELECT
        e.id, e.title, e.description, e.location,
        e.date_time, e.user_id, e.duration, e.version,
        e.created_at, e.updated_at,
        u.id, u.username, u.email
    FROM events e
    JOIN users u ON u.id = e.user_id
    `

	if len(where) > 0 {
		baseQuery += " WHERE " + strings.Join(where, " AND ")
	}

	baseQuery += " ORDER BY e.created_at DESC"

	rows, err := pg.db.Query(baseQuery, args...)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	eventsMap := make(map[string]*models.Event)
	var order []string

	for rows.Next() {
		var e models.Event

		err := rows.Scan(
			&e.ID,
			&e.Title,
			&e.Description,
			&e.Location,
			&e.DateTime,
			&e.UserID,
			&e.Duration,
			&e.Version,
			&e.CreatedAt,
			&e.UpdatedAt,
			&e.Host.ID,
			&e.Host.Username,
			&e.Host.Email,
		)

		if err != nil {
			return nil, err
		}

		e.Tickets = make([]models.Ticket, 0)
		eventsMap[e.ID] = &e
		order = append(order, e.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	ticketsQuery := `
		SELECT
			id,
			user_id,
			event_id,
			type,
			price,
			quantity,
			created_at,
			updated_at
		FROM tickets
	`

	hRow, err := pg.db.Query(ticketsQuery)
	if err != nil {
		return nil, err
	}
	defer hRow.Close()

	for hRow.Next() {
		var t models.Ticket

		err := hRow.Scan(
			&t.ID, &t.UserID, &t.EventID, &t.Type, &t.Price, &t.Quantity, &t.CreatedAt, &t.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		if event, exists := eventsMap[t.EventID]; exists {
			event.Tickets = append(event.Tickets, t)
		}
	}

	if err := hRow.Err(); err != nil {
		return nil, err
	}

	events = make([]models.Event, 0, len(order))
	for _, id := range order {
		events = append(events, *eventsMap[id])
	}

	return events, nil
}

func (pg *PostgresEventStore) GetRegisteredByUser(userID string) ([]models.Event, error) {
	query := `
	SELECT
		e.id, e.title, e.description, e.location,
		e.date_time, e.user_id, e.duration, e.version,
		e.created_at, e.updated_at,
		u.id, u.username, u.email,
		t.id, t.user_id, t.event_id, t.type, t.price, t.quantity,
		t.created_at, t.updated_at,
		b.id, b.user_id, b.ticket_id, b.status, b.created_at, b.updated_at
	FROM bookings b
	JOIN tickets t ON t.id = b.ticket_id
	JOIN events e ON e.id = t.event_id
	JOIN users u ON u.id = e.user_id
	WHERE b.user_id = $1
		AND b.status <> $2
	ORDER BY e.date_time, e.id, b.created_at
	`

	rows, err := pg.db.Query(query, userID, models.BookingStatusCancelled)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]models.Event, 0)

	for rows.Next() {
		var e models.Event
		var t models.Ticket
		var b models.Booking

		err := rows.Scan(
			&e.ID,
			&e.Title,
			&e.Description,
			&e.Location,
			&e.DateTime,
			&e.UserID,
			&e.Duration,
			&e.Version,
			&e.CreatedAt,
			&e.UpdatedAt,
			&e.Host.ID,
			&e.Host.Username,
			&e.Host.Email,
			&t.ID,
			&t.UserID,
			&t.EventID,
			&t.Type,
			&t.Price,
			&t.Quantity,
			&t.CreatedAt,
			&t.UpdatedAt,
			&b.ID,
			&b.UserID,
			&b.TicketID,
			&b.Status,
			&b.CreatedAt,
			&b.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		t.Bookings = []models.Booking{b}

		if len(events) == 0 || events[len(events)-1].ID != e.ID {
			events = append(events, e)
		}

		last := &events[len(events)-1]
		last.Tickets = append(last.Tickets, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (pg *PostgresEventStore) GetByID(id string) (*models.Event, error) {
	var event models.Event

	query := `
	SELECT
    e.id,
    e.title,
    e.description,
    e.location,
    e.date_time,
    e.user_id,
    e.duration,
		e.version,
    e.created_at,
    e.updated_at,
    u.id as host_id,
    u.username as host_username,
    u.email as host_email
		FROM events e
		JOIN users u ON u.id = e.user_id
		WHERE e.id = $1
	`

	row := pg.db.QueryRow(query, id)

	err := row.Scan(
		&event.ID,
		&event.Title,
		&event.Description,
		&event.Location,
		&event.DateTime,
		&event.UserID,
		&event.Duration,
		&event.Version,
		&event.CreatedAt,
		&event.UpdatedAt,
		&event.Host.ID,
		&event.Host.Username,
		&event.Host.Email,
	)

	if err != nil {
		return nil, err
	}

	ticketsQuery := `
		SELECT
			id,
			user_id,
			event_id,
			type,
			price,
			quantity,
			created_at,
			updated_at
		FROM tickets
		WHERE event_id = $1
	`

	tRows, err := pg.db.Query(ticketsQuery, id)
	if err != nil {
		return nil, err
	}
	defer tRows.Close()

	for tRows.Next() {
		var t models.Ticket

		err := tRows.Scan(
			&t.ID, &t.UserID, &t.EventID, &t.Type, &t.Price, &t.Quantity, &t.CreatedAt, &t.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		event.Tickets = append(event.Tickets, t)
	}

	if err := tRows.Err(); err != nil {
		return nil, err
	}

	return &event, nil
}

func (pg *PostgresEventStore) Create(e *models.Event) (*models.Event, error) {
	tx, err := pg.db.Begin()

	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `
	INSERT INTO events(title, description, location, date_time, user_id, duration)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, created_at, updated_at`

	err = tx.QueryRow(query, e.Title, e.Description, e.Location, e.DateTime, e.UserID, e.Duration).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)

	if err != nil {
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (pg *PostgresEventStore) Update(e *models.Event) (*models.Event, error) {
	tx, err := pg.db.Begin()

	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `
	UPDATE events
	SET title = $1, description = $2, location = $3, duration = $4, updated_at = NOW(), version = version + 1
	WHERE id = $5
	RETURNING updated_at, version
	`

	err = tx.QueryRow(query, e.Title, e.Description, e.Location, e.Duration, e.ID).Scan(&e.UpdatedAt, &e.Version)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return e, nil
}

func ApplyEventPatch(e *models.Event, p models.PatchEventRequest) error {
	if p.Title != nil {
		e.Title = *p.Title
	}
	if p.Description != nil {
		e.Description = *p.Description
	}
	if p.Location != nil {
		e.Location = *p.Location
	}
	if p.DateTime != nil {
		e.DateTime = *p.DateTime
	}
	if p.Duration != nil {
		e.Duration = *p.Duration
	}
	return nil
}

func (pg *PostgresEventStore) Delete(id string) error {
	query := `DELETE FROM events WHERE id = $1`

	stmt, err := pg.db.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	res, err := stmt.Exec(id)

	rowsAffected, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (pg *PostgresEventStore) GetOwner(eventID string) (string, error) {
	var userID string

	query := `
  SELECT user_id
  FROM events
  WHERE id = $1
  `

	err := pg.db.QueryRow(query, eventID).Scan(&userID)
	if err != nil {
		return "", err
	}

	return userID, nil
}
