package repository

import (
	"context"
	"database/sql"
	"time"
)

const (
	ReservationStatusReserved   = "reserved"
	ReservationStatusCheckedOut = "checked_out"
	ReservationStatusExpired    = "expired"
)

type Reservation struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ItemID    int64     `json:"item_id"`
	Quantity  int       `json:"quantity"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ReservationStore struct {
	db *sql.DB
}

func (s *ReservationStore) Reserve(ctx context.Context, userID, itemID int64, quantity int, expiry time.Duration) (*Reservation, error) {
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	result, err := tx.ExecContext(
		ctx,
		`UPDATE items SET stock = stock - $1, updated_at = NOW()
		WHERE id = $2 AND stock >= $1`,
		quantity,
		itemID,
	)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if affected == 0 {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM items WHERE id = $1)`, itemID).Scan(&exists); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
		_ = tx.Rollback()
		if !exists {
			return nil, ErrNotFound
		}
		return nil, ErrInsufficientStock
	}

	reservation := &Reservation{}
	err = tx.QueryRowContext(
		ctx,
		`INSERT INTO reservations (user_id, item_id, quantity, status, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, user_id, item_id, quantity, status, expires_at, created_at, updated_at`,
		userID,
		itemID,
		quantity,
		ReservationStatusReserved,
		time.Now().Add(expiry),
	).Scan(
		&reservation.ID,
		&reservation.UserID,
		&reservation.ItemID,
		&reservation.Quantity,
		&reservation.Status,
		&reservation.ExpiresAt,
		&reservation.CreatedAt,
		&reservation.UpdatedAt,
	)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return reservation, nil
}

func (s *ReservationStore) GetByID(ctx context.Context, id int64) (*Reservation, error) {
	query := `
		SELECT id, user_id, item_id, quantity, status, expires_at, created_at, updated_at
		FROM reservations
		WHERE id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	reservation := &Reservation{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&reservation.ID,
		&reservation.UserID,
		&reservation.ItemID,
		&reservation.Quantity,
		&reservation.Status,
		&reservation.ExpiresAt,
		&reservation.CreatedAt,
		&reservation.UpdatedAt,
	)
	if err != nil {
		switch err {
		case sql.ErrNoRows:
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}

	return reservation, nil
}

func (s *ReservationStore) Checkout(ctx context.Context, reservationID, userID int64) (*Reservation, error) {
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	reservation := &Reservation{}
	err := s.db.QueryRowContext(
		ctx,
		`UPDATE reservations
		SET status = $1, updated_at = NOW()
		WHERE id = $2 AND user_id = $3 AND status = $4 AND expires_at > NOW()
		RETURNING id, user_id, item_id, quantity, status, expires_at, created_at, updated_at`,
		ReservationStatusCheckedOut,
		reservationID,
		userID,
		ReservationStatusReserved,
	).Scan(
		&reservation.ID,
		&reservation.UserID,
		&reservation.ItemID,
		&reservation.Quantity,
		&reservation.Status,
		&reservation.ExpiresAt,
		&reservation.CreatedAt,
		&reservation.UpdatedAt,
	)
	if err == nil {
		return reservation, nil
	}

	if err != sql.ErrNoRows {
		return nil, err
	}

	// Determine why the update failed for better error reporting.
	check := &Reservation{}
	err = s.db.QueryRowContext(
		ctx,
		`SELECT id, user_id, item_id, quantity, status, expires_at, created_at, updated_at
		FROM reservations
		WHERE id = $1 AND user_id = $2`,
		reservationID,
		userID,
	).Scan(
		&check.ID,
		&check.UserID,
		&check.ItemID,
		&check.Quantity,
		&check.Status,
		&check.ExpiresAt,
		&check.CreatedAt,
		&check.UpdatedAt,
	)
	if err != nil {
		switch err {
		case sql.ErrNoRows:
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}

	if check.ExpiresAt.Before(time.Now()) {
		return nil, ErrReservationExpired
	}

	if check.Status != ReservationStatusReserved {
		return nil, ErrReservationNotReserved
	}

	return nil, ErrConflict
}

func (s *ReservationStore) ListByUser(ctx context.Context, userID int64) ([]Reservation, error) {
	query := `
		SELECT id, user_id, item_id, quantity, status, expires_at, created_at, updated_at
		FROM reservations
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reservations := []Reservation{}
	for rows.Next() {
		var reservation Reservation
		if err := rows.Scan(
			&reservation.ID,
			&reservation.UserID,
			&reservation.ItemID,
			&reservation.Quantity,
			&reservation.Status,
			&reservation.ExpiresAt,
			&reservation.CreatedAt,
			&reservation.UpdatedAt,
		); err != nil {
			return nil, err
		}
		reservations = append(reservations, reservation)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reservations, nil
}

func (s *ReservationStore) ListAll(ctx context.Context) ([]Reservation, error) {
	query := `
		SELECT id, user_id, item_id, quantity, status, expires_at, created_at, updated_at
		FROM reservations
		ORDER BY created_at DESC
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reservations := []Reservation{}
	for rows.Next() {
		var reservation Reservation
		if err := rows.Scan(
			&reservation.ID,
			&reservation.UserID,
			&reservation.ItemID,
			&reservation.Quantity,
			&reservation.Status,
			&reservation.ExpiresAt,
			&reservation.CreatedAt,
			&reservation.UpdatedAt,
		); err != nil {
			return nil, err
		}
		reservations = append(reservations, reservation)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reservations, nil
}

func (s *ReservationStore) ExpireReservations(ctx context.Context, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // Safety

	expiredCount := 0
	for _, id := range ids {
		var (
			itemID   int64
			quantity int
		)

		err = tx.QueryRowContext(
			ctx,
			`UPDATE reservations
			SET status = $1, updated_at = NOW()
			WHERE id = $2 AND status = $3
			RETURNING item_id, quantity`,
			ReservationStatusExpired,
			id,
			ReservationStatusReserved,
		).Scan(&itemID, &quantity)

		if err != nil {
			if err == sql.ErrNoRows {
				// Already processed or invalid status
				continue
			}
			return 0, err
		}

		// Restore stock
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE items SET stock = stock + $1, updated_at = NOW() WHERE id = $2`,
			quantity,
			itemID,
		); err != nil {
			return 0, err
		}

		expiredCount++
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return expiredCount, nil
}

// CancelReservation used for compensation (Saga pattern)
func (s *ReservationStore) CancelReservation(ctx context.Context, reservationID int64) error {
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var (
		itemID   int64
		quantity int
	)

	// Update status to cancelled (or just delete if you prefer hardcore rollback)
	// Here we use 'expired' or hard delete. Let's hard delete to make it as if it never happened
	// or update to 'expired' to keep history. Ideally 'cancelled'.
	// But since 'expired' logic restores stock, let's use logic similar to expiry but immediate.
	// But wait, if we use 'expired', user sees 'expired'.
	// Let's use 'expired' for simplicity as we don't have 'cancelled' enum in migration yet.

	err = tx.QueryRowContext(
		ctx,
		`UPDATE reservations 
		SET status = $1, updated_at = NOW() 
		WHERE id = $2 AND status = $3
		RETURNING item_id, quantity`,
		ReservationStatusExpired,
		reservationID,
		ReservationStatusReserved,
	).Scan(&itemID, &quantity)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}

	// Restore stock
	if _, err := tx.ExecContext(
		ctx,
		`UPDATE items SET stock = stock + $1, updated_at = NOW() WHERE id = $2`,
		quantity,
		itemID,
	); err != nil {
		return err
	}

	return tx.Commit()
}
