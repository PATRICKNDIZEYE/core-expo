package db

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type OTPRepo struct{ Pool *pgxpool.Pool }

func NewOTPRepo(p *pgxpool.Pool) *OTPRepo { return &OTPRepo{Pool: p} }

// Create replaces any pending codes for the user with a fresh one.
func (r *OTPRepo) Create(ctx context.Context, userID uuid.UUID, codeHash []byte, channel, destination string, ttl time.Duration) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM otp_codes WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO otp_codes (user_id, code_hash, channel, destination, expires_at)
		 VALUES ($1, $2, $3, $4, now() + $5)`,
		userID, codeHash, channel, destination, ttl,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Latest returns the newest pending code for the user.
func (r *OTPRepo) Latest(ctx context.Context, userID uuid.UUID) (domain.OTPCode, error) {
	var c domain.OTPCode
	err := r.Pool.QueryRow(ctx,
		`SELECT id, user_id, code_hash, channel, destination, attempts, expires_at, created_at
		 FROM otp_codes WHERE user_id = $1
		 ORDER BY created_at DESC LIMIT 1`, userID,
	).Scan(&c.ID, &c.UserID, &c.CodeHash, &c.Channel, &c.Destination, &c.Attempts, &c.ExpiresAt, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

// BumpAttempts increments the failed-attempt counter and returns the new value.
func (r *OTPRepo) BumpAttempts(ctx context.Context, id uuid.UUID) (int, error) {
	var n int
	err := r.Pool.QueryRow(ctx,
		`UPDATE otp_codes SET attempts = attempts + 1 WHERE id = $1 RETURNING attempts`, id,
	).Scan(&n)
	return n, err
}

// DeleteForUser clears all codes (called after successful verification).
func (r *OTPRepo) DeleteForUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM otp_codes WHERE user_id = $1`, userID)
	return err
}
