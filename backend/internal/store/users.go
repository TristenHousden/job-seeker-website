package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Store) EmailExists(ctx context.Context, email string) (bool, error) {
	var n int
	err := s.Pool.QueryRow(ctx, `SELECT 1 FROM users WHERE email = $1`, email).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) UserRole(ctx context.Context, userID uuid.UUID) (string, error) {
	var role string
	err := s.Pool.QueryRow(ctx, `SELECT role FROM users WHERE id = $1`, userID).Scan(&role)
	return role, err
}

// PremiumActive returns whether the user currently has an active premium membership.
// Expired premium is treated as free (inactive), even if is_premium is still true.
func (s *Store) PremiumActive(ctx context.Context, userID uuid.UUID) (bool, *time.Time, error) {
	var isPremium bool
	var expires sql.NullTime
	err := s.Pool.QueryRow(ctx,
		`SELECT is_premium, premium_expires_at FROM users WHERE id = $1`,
		userID,
	).Scan(&isPremium, &expires)
	if err != nil {
		return false, nil, err
	}

	now := time.Now().UTC()
	active := isPremium && (!expires.Valid || expires.Time.After(now))
	if !active {
		return false, nil, nil
	}

	if expires.Valid {
		t := expires.Time
		return true, &t, nil
	}
	return true, nil, nil
}

func (s *Store) ActivatePremium(ctx context.Context, userID uuid.UUID, expiresAt time.Time) error {
	res, err := s.Pool.Exec(ctx,
		`UPDATE users SET is_premium = TRUE, premium_expires_at = $2 WHERE id = $1`,
		userID, expiresAt.UTC(),
	)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) CancelPremium(ctx context.Context, userID uuid.UUID) error {
	res, err := s.Pool.Exec(ctx,
		`UPDATE users SET is_premium = FALSE, premium_expires_at = NULL WHERE id = $1`,
		userID,
	)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
