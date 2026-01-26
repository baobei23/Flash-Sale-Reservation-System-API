package repository

import (
	"context"
	"time"
)

func NewMockRepository() Repository {
	return Repository{
		Reservation: &MockReservationRepository{},
	}
}

type MockReservationRepository struct {
	ReserveFunc            func(ctx context.Context, userID, itemID int64, quantity int, expiry time.Duration) (*Reservation, error)
	GetByIDFunc            func(ctx context.Context, id int64) (*Reservation, error)
	CheckoutFunc           func(ctx context.Context, reservationID, userID int64) (*Reservation, error)
	ListByUserFunc         func(ctx context.Context, userID int64) ([]Reservation, error)
	ListAllFunc            func(ctx context.Context) ([]Reservation, error)
	ExpireReservationsFunc func(ctx context.Context, ids []int64) (int, error)
	CancelReservationFunc  func(ctx context.Context, reservationID int64) error
}

func (m *MockReservationRepository) Reserve(ctx context.Context, userID, itemID int64, quantity int, expiry time.Duration) (*Reservation, error) {
	if m.ReserveFunc != nil {
		return m.ReserveFunc(ctx, userID, itemID, quantity, expiry)
	}
	return nil, nil
}

func (m *MockReservationRepository) GetByID(ctx context.Context, id int64) (*Reservation, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockReservationRepository) Checkout(ctx context.Context, reservationID, userID int64) (*Reservation, error) {
	if m.CheckoutFunc != nil {
		return m.CheckoutFunc(ctx, reservationID, userID)
	}
	return nil, nil
}

func (m *MockReservationRepository) ListByUser(ctx context.Context, userID int64) ([]Reservation, error) {
	if m.ListByUserFunc != nil {
		return m.ListByUserFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockReservationRepository) ListAll(ctx context.Context) ([]Reservation, error) {
	if m.ListAllFunc != nil {
		return m.ListAllFunc(ctx)
	}
	return nil, nil
}

func (m *MockReservationRepository) ExpireReservations(ctx context.Context, ids []int64) (int, error) {
	if m.ExpireReservationsFunc != nil {
		return m.ExpireReservationsFunc(ctx, ids)
	}
	return 0, nil
}

func (m *MockReservationRepository) CancelReservation(ctx context.Context, reservationID int64) error {
	if m.CancelReservationFunc != nil {
		return m.CancelReservationFunc(ctx, reservationID)
	}
	return nil
}
