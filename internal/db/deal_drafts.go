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

// DealDraftRepo stores the offer a QR visitor composes before they create an
// exhibitor account. Drafts are short-lived and can only be claimed once.
type DealDraftRepo struct{ Pool *pgxpool.Pool }

func NewDealDraftRepo(pool *pgxpool.Pool) *DealDraftRepo { return &DealDraftRepo{Pool: pool} }

type DealDraftInput struct {
	ExpoID     string
	Business   string
	Body       string
	Details    string
	Badge      string
	Accent     string
	ValidUntil *time.Time
}

func (r *DealDraftRepo) Create(ctx context.Context, in DealDraftInput) (domain.DealDraft, error) {
	var d domain.DealDraft
	err := r.Pool.QueryRow(ctx, `
		INSERT INTO deal_drafts (expo_id, business_name, body, details, badge, accent, valid_until)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING token, expo_id, business_name, body, details, badge, accent,
		          valid_until, claimed_exhibitor_id, claimed_at, created_at, expires_at`,
		in.ExpoID, in.Business, in.Body, in.Details, in.Badge, in.Accent, in.ValidUntil,
	).Scan(&d.Token, &d.ExpoID, &d.BusinessName, &d.Body, &d.Details, &d.Badge,
		&d.Accent, &d.ValidUntil, &d.ClaimedExhibitorID, &d.ClaimedAt, &d.CreatedAt, &d.ExpiresAt)
	return d, err
}

// OpenByToken returns a live, unclaimed draft. Claimed and expired tokens are
// deliberately indistinguishable from missing tokens at the HTTP boundary.
func (r *DealDraftRepo) OpenByToken(ctx context.Context, token uuid.UUID) (domain.DealDraft, error) {
	var d domain.DealDraft
	err := r.Pool.QueryRow(ctx, `
		SELECT token, expo_id, business_name, body, details, badge, accent,
		       valid_until, claimed_exhibitor_id, claimed_at, created_at, expires_at
		FROM deal_drafts
		WHERE token = $1 AND claimed_at IS NULL AND expires_at > now()`, token,
	).Scan(&d.Token, &d.ExpoID, &d.BusinessName, &d.Body, &d.Details, &d.Badge,
		&d.Accent, &d.ValidUntil, &d.ClaimedExhibitorID, &d.ClaimedAt, &d.CreatedAt, &d.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrNotFound
	}
	return d, err
}

// Claim converts a live draft into an offer for exhibitorID in one
// transaction. SELECT FOR UPDATE makes scanning the same QR/token twice safe:
// exactly one account can receive the offer.
func (r *DealDraftRepo) Claim(ctx context.Context, token, exhibitorID uuid.UUID) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // no-op after Commit

	var d domain.DealDraft
	err = tx.QueryRow(ctx, `
		SELECT token, expo_id, business_name, body, details, badge, accent,
		       valid_until, claimed_exhibitor_id, claimed_at, created_at, expires_at
		FROM deal_drafts
		WHERE token = $1 AND claimed_at IS NULL AND expires_at > now()
		FOR UPDATE`, token,
	).Scan(&d.Token, &d.ExpoID, &d.BusinessName, &d.Body, &d.Details, &d.Badge,
		&d.Accent, &d.ValidUntil, &d.ClaimedExhibitorID, &d.ClaimedAt, &d.CreatedAt, &d.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	var expoID string
	if err := tx.QueryRow(ctx, `SELECT expo_id FROM exhibitors WHERE id = $1`, exhibitorID).Scan(&expoID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if expoID != d.ExpoID {
		return ErrNotFound
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO offers (exhibitor_id, body, details, image_url, badge, accent, valid_until, sort_order)
		VALUES ($1,$2,$3,'',$4,$5,$6,0)`,
		exhibitorID, d.Body, d.Details, d.Badge, d.Accent, d.ValidUntil,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE deal_drafts
		SET claimed_exhibitor_id = $2, claimed_at = now()
		WHERE token = $1`, token, exhibitorID,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
