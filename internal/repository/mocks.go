package repository

import (
	"context"
	"time"
)

func NewMockRepository() Repository {
	return Repository{
		Reservation: &ReservationStore{},
	}
}

type mockReservationStore struct{}

func (m *mockReservationStore) Reserve(context.Context, int64, int64, int, time.Duration) (*Reservation, error) {
	return nil, nil
}

func (m *mockReservationStore) GetByID(context.Context, int64) (*Reservation, error) {
	return &Reservation{}, nil
}
func (m *mockReservationStore) Checkout(ctx context.Context, reservationID, userID int64) (*Reservation, error) {
	return nil, nil
}

func (m *mockReservationStore) ListByUser(ctx context.Context, userID int64) ([]Reservation, error) {
	return nil, nil
}

func (m *mockReservationStore) ListAll(ctx context.Context) ([]Reservation, error) {
	return nil, nil
}
