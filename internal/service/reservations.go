package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/redis/go-redis/v9"
)

type ReservationService struct {
	repo           repository.Repository
	rdb            *redis.Client
	expiryDuration time.Duration
	nowFunc        func() time.Time
}

func NewReservationService(repo repository.Repository, rdb *redis.Client, cfg ReservationConfig) *ReservationService {
	return &ReservationService{
		repo:           repo,
		rdb:            rdb,
		expiryDuration: cfg.ExpiryDuration,
		nowFunc:        time.Now,
	}
}

func (s *ReservationService) Reserve(ctx context.Context, userID, itemID int64, quantity int) (*repository.Reservation, error) {

	reservation, err := s.repo.Reservation.Reserve(ctx, userID, itemID, quantity, s.expiryDuration)
	if err != nil {
		return nil, err
	}

	err = s.rdb.ZAdd(ctx, "reservations:expiry", redis.Z{
		Score:  float64(reservation.ExpiresAt.Unix()),
		Member: reservation.ID,
	}).Err()

	if err != nil {

		log.Printf("Failed to schedule expiry in Redis for reservation %d: %v. Initiating compensation...", reservation.ID, err)

		if compErr := s.repo.Reservation.CancelReservation(ctx, reservation.ID); compErr != nil {

			log.Printf("CRITICAL: Compensation failed for reservation %d: %v", reservation.ID, compErr)
			return nil, fmt.Errorf("reservation failed and compensation failed: %v", compErr)
		}

		return nil, fmt.Errorf("failed to schedule expiry: %v", err)
	}

	return reservation, nil
}

func (s *ReservationService) Checkout(ctx context.Context, reservationID, userID int64) (*repository.Reservation, error) {

	reservation, err := s.repo.Reservation.Checkout(ctx, reservationID, userID)
	if err != nil {
		return nil, err
	}

	if err := s.rdb.ZRem(ctx, "reservations:expiry", reservationID).Err(); err != nil {
		log.Printf("Failed to remove reservation %d from redis expiry set: %v", reservationID, err)
	}

	return reservation, nil
}

func (s *ReservationService) ListByUser(ctx context.Context, userID int64) ([]repository.Reservation, error) {
	return s.repo.Reservation.ListByUser(ctx, userID)
}

func (s *ReservationService) ListAll(ctx context.Context) ([]repository.Reservation, error) {
	return s.repo.Reservation.ListAll(ctx)
}

func (s *ReservationService) ExpireReservations(ctx context.Context) (int, error) {

	now := s.nowFunc().Unix()
	idsStr, err := s.rdb.ZRangeByScore(ctx, "reservations:expiry", &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%d", now),
	}).Result()
	if err != nil {
		return 0, err
	}

	if len(idsStr) == 0 {
		return 0, nil
	}

	var ids []int64
	for _, idStr := range idsStr {
		var id int64
		fmt.Sscanf(idStr, "%d", &id)
		ids = append(ids, id)
	}

	expiredCount, err := s.repo.Reservation.ExpireReservations(ctx, ids)
	if err != nil {
		return 0, err
	}

	members := make([]interface{}, len(idsStr))
	for i, v := range idsStr {
		members[i] = v
	}

	if err := s.rdb.ZRem(ctx, "reservations:expiry", members...).Err(); err != nil {
		log.Printf("failed to remove processed reservations from redis: %v", err)
	}

	return expiredCount, nil
}

func (s *ReservationService) StartExpiryScheduler(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("Starting expiry scheduler with interval %v", interval)

	for {
		select {
		case <-ctx.Done():
			log.Println("Expiry scheduler stopped")
			return
		case <-ticker.C:
			count, err := s.ExpireReservations(ctx)
			if err != nil {
				log.Printf("Error expiring reservations: %v", err)
			} else if count > 0 {
				log.Printf("Expired %d reservations", count)
			}
		}
	}
}
