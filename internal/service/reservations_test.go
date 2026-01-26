package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/go-redis/redismock/v9"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

// --- TESTS ---

func TestReserve_Success(t *testing.T) {
	// Setup
	db, mock := redismock.NewClientMock()
	repo := repository.NewMockRepository()
	mockRepo := repo.Reservation.(*repository.MockReservationRepository)

	cfg := ReservationConfig{ExpiryDuration: 15 * time.Minute}
	svc := NewReservationService(repo, db, cfg)

	ctx := context.Background()
	userID := int64(1)
	itemID := int64(100)
	quantity := 1

	// The repo returns a reservation with a known expiry time
	expectedExpiry := time.Now().Add(15 * time.Minute)
	expectedRes := &repository.Reservation{
		ID:        123,
		UserID:    userID,
		ItemID:    itemID,
		Quantity:  quantity,
		ExpiresAt: expectedExpiry,
	}

	// Mock Expectations
	mockRepo.ReserveFunc = func(ctx context.Context, u, i int64, q int, d time.Duration) (*repository.Reservation, error) {
		assert.Equal(t, userID, u)
		assert.Equal(t, itemID, i)
		assert.Equal(t, quantity, q)
		return expectedRes, nil
	}

	// We expect ZAdd with specific Score and Member
	mock.ExpectZAdd("reservations:expiry", redis.Z{
		Score:  float64(expectedExpiry.Unix()),
		Member: expectedRes.ID,
	}).SetVal(1)

	// Execute
	res, err := svc.Reserve(ctx, userID, itemID, quantity)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, expectedRes.ID, res.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestReserve_RepoError(t *testing.T) {
	db, _ := redismock.NewClientMock()
	repo := repository.NewMockRepository()
	mockRepo := repo.Reservation.(*repository.MockReservationRepository)
	svc := NewReservationService(repo, db, ReservationConfig{})

	mockRepo.ReserveFunc = func(ctx context.Context, u, i int64, q int, d time.Duration) (*repository.Reservation, error) {
		return nil, errors.New("db error")
	}

	res, err := svc.Reserve(context.Background(), 1, 1, 1)

	assert.Error(t, err)
	assert.Nil(t, res)
	assert.Equal(t, "db error", err.Error())
}

func TestReserve_RedisError_CompensationSuccess(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := repository.NewMockRepository()
	mockRepo := repo.Reservation.(*repository.MockReservationRepository)
	svc := NewReservationService(repo, db, ReservationConfig{})

	createdRes := &repository.Reservation{ID: 999, ExpiresAt: time.Now()}

	mockRepo.ReserveFunc = func(ctx context.Context, u, i int64, q int, d time.Duration) (*repository.Reservation, error) {
		return createdRes, nil
	}

	// Redis fail -> trigger compensation
	mock.ExpectZAdd("reservations:expiry", redis.Z{
		Score:  float64(createdRes.ExpiresAt.Unix()),
		Member: createdRes.ID,
	}).SetErr(errors.New("redis connection failed"))

	mockRepo.CancelReservationFunc = func(ctx context.Context, id int64) error {
		assert.Equal(t, createdRes.ID, id)
		return nil // compensation success
	}

	res, err := svc.Reserve(context.Background(), 1, 1, 1)

	assert.Error(t, err)
	assert.Nil(t, res)
	assert.Contains(t, err.Error(), "failed to schedule expiry")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestReserve_RedisError_CompensationFail(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := repository.NewMockRepository()
	mockRepo := repo.Reservation.(*repository.MockReservationRepository)
	svc := NewReservationService(repo, db, ReservationConfig{})

	createdRes := &repository.Reservation{ID: 999, ExpiresAt: time.Now()}

	mockRepo.ReserveFunc = func(ctx context.Context, u, i int64, q int, d time.Duration) (*repository.Reservation, error) {
		return createdRes, nil
	}

	mock.ExpectZAdd("reservations:expiry", redis.Z{
		Score:  float64(createdRes.ExpiresAt.Unix()),
		Member: createdRes.ID,
	}).SetErr(errors.New("redis fail"))

	mockRepo.CancelReservationFunc = func(ctx context.Context, id int64) error {
		return errors.New("compensation fail")
	}

	res, err := svc.Reserve(context.Background(), 1, 1, 1)

	assert.Error(t, err)
	assert.Nil(t, res)
	assert.Contains(t, err.Error(), "compensation failed")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCheckout_Success(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := repository.NewMockRepository()
	mockRepo := repo.Reservation.(*repository.MockReservationRepository)
	svc := NewReservationService(repo, db, ReservationConfig{})

	resID := int64(123)
	userID := int64(456)

	mockRepo.CheckoutFunc = func(ctx context.Context, rID, uID int64) (*repository.Reservation, error) {
		return &repository.Reservation{ID: resID, Status: "completed"}, nil
	}

	// ZRem mock
	mock.ExpectZRem("reservations:expiry", resID).SetVal(1)

	res, err := svc.Checkout(context.Background(), resID, userID)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "completed", res.Status)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestExpireReservations_Success(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := repository.NewMockRepository()
	mockRepo := repo.Reservation.(*repository.MockReservationRepository)
	svc := NewReservationService(repo, db, ReservationConfig{})

	// Override time
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	svc.nowFunc = func() time.Time { return fixedTime }

	// Redis returns 2 expired ID strings
	mock.ExpectZRangeByScore("reservations:expiry", &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%d", fixedTime.Unix()),
	}).SetVal([]string{"100", "200"})

	mockRepo.ExpireReservationsFunc = func(ctx context.Context, ids []int64) (int, error) {
		// assert that ids contains 100 and 200
		if len(ids) != 2 {
			return 0, fmt.Errorf("expected 2 ids")
		}
		return 2, nil
	}

	// Expect ZRem for the processed IDs
	mock.ExpectZRem("reservations:expiry", "100", "200").SetVal(2)

	count, err := svc.ExpireReservations(context.Background())

	assert.NoError(t, err)
	assert.Equal(t, 2, count)
	assert.NoError(t, mock.ExpectationsWereMet())
}
