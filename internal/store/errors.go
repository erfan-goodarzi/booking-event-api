package store

import (
	"errors"

	"github.com/jackc/pgconn"
)

var (
	ErrEmailTaken             = errors.New("email is already registered")
	ErrUsernameTaken          = errors.New("username is already taken")
	ErrInvalidCredentials     = errors.New("email or password is incorrect")
	ErrRefreshTokenInvalid    = errors.New("refresh token is invalid or expired")
	ErrTicketSoldOut          = errors.New("ticket is sold out or does not exist")
	ErrAlreadyBooked          = errors.New("user has already booked this ticket")
	ErrEventAlreadyInPlaylist = errors.New("event is already in the playlist")
)

const uniqueViolationCode = "23505"

func uniqueViolation(err error) (constraint string, ok bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
		return pgErr.ConstraintName, true
	}
	return "", false
}
