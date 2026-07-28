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
	ExpoID               string
	Business             string
	Body                 string
	Details              string
	ImageURL             string
	Badge                string
	Accent               string
	ValidUntil           *time.Time
	BoostChannels        []string
	BoostSubtotalRWF     int64
	BoostDiscountPercent int
	BoostDiscountRWF     int64
	BoostTotalRWF        int64
	SubscriberUserID     *uuid.UUID
}

func (r *DealDraftRepo) Create(ctx context.Context, in DealDraftInput) (domain.DealDraft, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return domain.DealDraft{}, err
	}
	defer tx.Rollback(ctx)

	var d domain.DealDraft
	err = tx.QueryRow(ctx, `
	INSERT INTO deal_drafts (expo_id, business_name, body, details, image_url, badge, accent, valid_until, boost_channels)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	RETURNING token, expo_id, business_name, body, details, image_url, badge, accent,
	          valid_until, claimed_exhibitor_id, claimed_at, created_at, expires_at, boost_channels`,
		in.ExpoID, in.Business, in.Body, in.Details, in.ImageURL, in.Badge, in.Accent, in.ValidUntil, in.BoostChannels,
	).Scan(&d.Token, &d.ExpoID, &d.BusinessName, &d.Body, &d.Details, &d.ImageURL, &d.Badge,
		&d.Accent, &d.ValidUntil, &d.ClaimedExhibitorID, &d.ClaimedAt, &d.CreatedAt, &d.ExpiresAt, &d.BoostChannels)
	if err != nil {
		return d, err
	}
	if len(in.BoostChannels) > 0 {
		_, err = tx.Exec(ctx, `
			INSERT INTO deal_boost_orders
			       (draft_token, expo_id, subscriber_user_id, channels, subtotal_rwf,
			        discount_percent, discount_rwf, total_rwf)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			d.Token, in.ExpoID, in.SubscriberUserID, in.BoostChannels, in.BoostSubtotalRWF,
			in.BoostDiscountPercent, in.BoostDiscountRWF, in.BoostTotalRWF)
		if err != nil {
			return d, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return d, err
	}
	return d, nil
}

// OpenByToken returns a live, unclaimed draft. Claimed and expired tokens are
// deliberately indistinguishable from missing tokens at the HTTP boundary.
func (r *DealDraftRepo) OpenByToken(ctx context.Context, token uuid.UUID) (domain.DealDraft, error) {
	var d domain.DealDraft
	err := r.Pool.QueryRow(ctx, `
		SELECT token, expo_id, business_name, body, details, image_url, badge, accent,
		       valid_until, claimed_exhibitor_id, claimed_at, created_at, expires_at, boost_channels
		FROM deal_drafts
		WHERE token = $1 AND claimed_at IS NULL AND expires_at > now()`, token,
	).Scan(&d.Token, &d.ExpoID, &d.BusinessName, &d.Body, &d.Details, &d.ImageURL, &d.Badge,
		&d.Accent, &d.ValidUntil, &d.ClaimedExhibitorID, &d.ClaimedAt, &d.CreatedAt, &d.ExpiresAt, &d.BoostChannels)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrNotFound
	}
	return d, err
}

// ListPaidUnclaimed returns the public content of drafts whose distribution
// was paid for but whose author has not yet completed account registration.
// Payment is the publication decision for this public funnel: a later claim
// converts the draft into an offer, at which point this query stops returning
// it and the normal published-offer query takes over.
//
// Draft expiry only limits how long a token can be claimed. It must not make a
// paid promotion disappear from the visitor feed; the selected valid-until
// date is the visitor-facing expiry instead.
func (r *DealDraftRepo) ListPaidUnclaimed(ctx context.Context, expoID string, limit int) ([]domain.PublicDealDraft, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT d.token, d.business_name, d.body, d.details, d.image_url, d.badge,
		       d.accent, d.valid_until, COALESCE(o.paid_at, o.created_at)
		FROM deal_drafts d
		JOIN deal_boost_orders o ON o.draft_token = d.token
		WHERE d.expo_id = $1
		  AND d.claimed_at IS NULL
		  AND o.payment_status = 'SUCCESS'
		  AND (d.valid_until IS NULL OR d.valid_until >= CURRENT_DATE)
		ORDER BY COALESCE(o.paid_at, o.created_at) DESC, d.token DESC
		LIMIT $2`, expoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.PublicDealDraft, 0)
	for rows.Next() {
		var d domain.PublicDealDraft
		if err := rows.Scan(&d.Token, &d.BusinessName, &d.Body, &d.Details, &d.ImageURL,
			&d.Badge, &d.Accent, &d.ValidUntil, &d.PublishedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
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
		SELECT token, expo_id, business_name, body, details, image_url, badge, accent,
		       valid_until, claimed_exhibitor_id, claimed_at, created_at, expires_at, boost_channels
		FROM deal_drafts
		WHERE token = $1 AND claimed_at IS NULL AND expires_at > now()
		FOR UPDATE`, token,
	).Scan(&d.Token, &d.ExpoID, &d.BusinessName, &d.Body, &d.Details, &d.ImageURL, &d.Badge,
		&d.Accent, &d.ValidUntil, &d.ClaimedExhibitorID, &d.ClaimedAt, &d.CreatedAt, &d.ExpiresAt, &d.BoostChannels)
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

	// A priced boost selection is never converted into a KT fulfilment request
	// until its frozen order has been paid. This protects against users jumping
	// directly to the registration URL and bypassing checkout.
	var boostOrderID *uuid.UUID
	boostRequestStatus := "requested"
	if len(d.BoostChannels) > 0 {
		var id uuid.UUID
		var paymentStatus, fulfilmentStatus string
		if err := tx.QueryRow(ctx, `
			SELECT id, payment_status, fulfilment_status
			FROM deal_boost_orders WHERE draft_token=$1 FOR UPDATE`, token,
		).Scan(&id, &paymentStatus, &fulfilmentStatus); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrConflict
			}
			return err
		}
		if paymentStatus != "SUCCESS" {
			return ErrConflict
		}
		boostOrderID = &id
		switch fulfilmentStatus {
		case "scheduled", "completed", "cancelled":
			boostRequestStatus = fulfilmentStatus
		}
	}

	var offerID int
	if err := tx.QueryRow(ctx, `
		INSERT INTO offers (exhibitor_id, body, details, image_url, badge, accent, valid_until, sort_order)
		VALUES ($1,$2,$3,$4,$5,$6,$7,0) RETURNING id`,
		exhibitorID, d.Body, d.Details, d.ImageURL, d.Badge, d.Accent, d.ValidUntil,
	).Scan(&offerID); err != nil {
		return err
	}
	if len(d.BoostChannels) > 0 {
		if _, err := tx.Exec(ctx, `INSERT INTO offer_boost_requests (offer_id, channels, status) VALUES ($1,$2,$3)`, offerID, d.BoostChannels, boostRequestStatus); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE deal_boost_orders SET offer_id=$2, updated_at=now() WHERE id=$1`, *boostOrderID, offerID); err != nil {
			return err
		}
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
