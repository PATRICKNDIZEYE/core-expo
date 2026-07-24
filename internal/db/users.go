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

// ErrNotFound is returned by repository methods when a row is missing.
var ErrNotFound = errors.New("not found")

// ErrConflict is returned when the requested state transition is no longer
// valid (for example, attempting to pay an order that already succeeded).
var ErrConflict = errors.New("conflict")

type UserRepo struct{ Pool *pgxpool.Pool }

func NewUserRepo(p *pgxpool.Pool) *UserRepo { return &UserRepo{Pool: p} }

func (r *UserRepo) Create(ctx context.Context, email, hash, role, name, phone, country string) (domain.User, error) {
	var u domain.User
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role, display_name, phone, country)
		 VALUES (NULLIF($1, ''), $2, $3, $4, NULLIF($5, ''), $6)
		 RETURNING id, COALESCE(email, ''), password_hash, role, display_name, phone, country, verified_at, created_at, last_login_at`,
		email, hash, role, name, phone, country,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.DisplayName, &u.Phone, &u.Country, &u.VerifiedAt, &u.CreatedAt, &u.LastLoginAt)
	return u, err
}

func (r *UserRepo) ByEmail(ctx context.Context, email string) (domain.User, error) {
	var u domain.User
	err := r.Pool.QueryRow(ctx,
		`SELECT id, COALESCE(email, ''), password_hash, role, display_name, phone, country, verified_at, created_at, last_login_at
		 FROM users WHERE email = $1`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.DisplayName, &u.Phone, &u.Country, &u.VerifiedAt, &u.CreatedAt, &u.LastLoginAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

// ByPhone finds a user by the normalized international phone number.
func (r *UserRepo) ByPhone(ctx context.Context, phone string) (domain.User, error) {
	var u domain.User
	err := r.Pool.QueryRow(ctx,
		`SELECT id, COALESCE(email, ''), password_hash, role, display_name, phone, country, verified_at, created_at, last_login_at
		 FROM users WHERE phone = $1`, phone,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.DisplayName, &u.Phone, &u.Country, &u.VerifiedAt, &u.CreatedAt, &u.LastLoginAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func (r *UserRepo) ByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var u domain.User
	err := r.Pool.QueryRow(ctx,
		`SELECT id, COALESCE(email, ''), password_hash, role, display_name, phone, country, verified_at, created_at, last_login_at
		 FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.DisplayName, &u.Phone, &u.Country, &u.VerifiedAt, &u.CreatedAt, &u.LastLoginAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

// MarkVerified stamps the account as OTP-verified.
func (r *UserRepo) MarkVerified(ctx context.Context, id uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `UPDATE users SET verified_at = now() WHERE id = $1 AND verified_at IS NULL`, id)
	return err
}

// UpdatePassword replaces the stored hash for a user.
func (r *UserRepo) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, id, hash)
	return err
}

// UpdateDisplayName keeps the public contact person editable from the
// exhibitor profile instead of freezing it at registration time.
func (r *UserRepo) UpdateDisplayName(ctx context.Context, id uuid.UUID, name string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE users SET display_name = $2 WHERE id = $1`, id, name)
	return err
}

// Delete removes the account. Exhibitor rows, products, offers, images and
// sessions all cascade via FK; analytics events keep their rows with the
// exhibitor reference set to NULL (schema ON DELETE SET NULL).
func (r *UserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}

func (r *UserRepo) TouchLogin(ctx context.Context, id uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `UPDATE users SET last_login_at = now() WHERE id = $1`, id)
	return err
}

// -------- sessions --------

type SessionRepo struct{ Pool *pgxpool.Pool }

func NewSessionRepo(p *pgxpool.Pool) *SessionRepo { return &SessionRepo{Pool: p} }

func (r *SessionRepo) Create(ctx context.Context, tokenHash []byte, userID uuid.UUID, csrf string, exp time.Time, ua, ip string) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, csrf_token, expires_at, user_agent, ip)
		 VALUES ($1, $2, $3, $4, NULLIF($5,''), NULLIF($6,'')::inet)`,
		tokenHash, userID, csrf, exp, ua, ip,
	)
	return err
}

func (r *SessionRepo) Get(ctx context.Context, tokenHash []byte) (domain.Session, error) {
	var s domain.Session
	err := r.Pool.QueryRow(ctx,
		`SELECT s.token_hash, s.user_id, s.csrf_token, s.expires_at,
		        COALESCE(u.email, ''), u.role, u.display_name
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash,
	).Scan(&s.TokenHash, &s.UserID, &s.CSRF, &s.ExpiresAt, &s.Email, &s.Role, &s.DisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, err
}

func (r *SessionRepo) Delete(ctx context.Context, tokenHash []byte) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// PurgeExpired is safe to call periodically.
func (r *SessionRepo) PurgeExpired(ctx context.Context) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now()`)
	return err
}
