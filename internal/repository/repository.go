package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrNotFound               = errors.New("resource not found")
	ErrConflict               = errors.New("resource already exists")
	ErrInsufficientStock      = errors.New("insufficient stock")
	ErrReservationExpired     = errors.New("reservation expired")
	ErrReservationNotReserved = errors.New("reservation is not reserved")
	QueryTimeoutDuration      = time.Second * 5
)

type Repository struct {
	User interface {
		GetByID(context.Context, int64) (*User, error)
		GetByEmail(context.Context, string) (*User, error)
		Create(context.Context, *User) error
		//Delete(context.Context, int64) error
	}
	Item interface {
		Create(context.Context, *Item) error
		GetByID(context.Context, int64) (*Item, error)
		List(context.Context) ([]Item, error)
	}
	Reservation interface {
		Reserve(context.Context, int64, int64, int, time.Duration) (*Reservation, error)
		GetByID(context.Context, int64) (*Reservation, error)
		Checkout(context.Context, int64, int64) (*Reservation, error)
		ListByUser(context.Context, int64) ([]Reservation, error)
		ListAll(context.Context) ([]Reservation, error)
		ExpireReservations(context.Context, []int64) (int, error)
		CancelReservation(context.Context, int64) error
	}
	Role interface {
		GetByName(context.Context, string) (*Role, error)
	}
}

func NewRepository(db *sql.DB) Repository {
	return Repository{
		User:        &UserStore{db},
		Item:        &ItemStore{db},
		Reservation: &ReservationStore{db},
		Role:        &RoleStore{db},
	}
}
