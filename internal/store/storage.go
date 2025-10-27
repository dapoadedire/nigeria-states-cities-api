package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrDuplicateEmail    = errors.New("a record with this email already exists")
	ErrDuplicateResource = errors.New("this resource already exists")
	ErrInvalidReference  = errors.New("invalid reference to related resource")
	ErrMissingField      = errors.New("required field is missing")
	ErrConflict          = errors.New("resource was modified by another request")
	ErrSelfFollow        = errors.New("users cannot follow themselves")

	QueryTimeoutDuration = time.Second * 5
)

type Storage struct {
	States interface {
		GetAll(context.Context) ([]State, error)
		GetByID(context.Context, int64) (*State, error)
		GetByName(context.Context, string) ([]State, error)
		Create(context.Context, *State) error
	}
	Cities interface {
		GetAll(context.Context) ([]City, error)
		GetByID(context.Context, int64) (*City, error)
		GetByStateID(context.Context, int64) ([]City, error)
		Create(context.Context, *City) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		States: &StateStore{db: db},
		Cities: &CityStore{db: db},
	}
}
