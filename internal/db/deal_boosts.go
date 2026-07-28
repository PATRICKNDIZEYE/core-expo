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

type DealBoostRepo struct{ Pool *pgxpool.Pool }

func NewDealBoostRepo(pool *pgxpool.Pool) *DealBoostRepo { return &DealBoostRepo{Pool: pool} }

// WidgetOfferIDs returns paid widget placements whose scheduled publication
// time has arrived. Ready/future work stays private to the KT workspace.
func (r *DealBoostRepo) WidgetOfferIDs(ctx context.Context, expoID string) (map[int]bool, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT DISTINCT offer_id
		FROM deal_boost_orders
		WHERE expo_id=$1
		  AND offer_id IS NOT NULL
		  AND payment_status='SUCCESS'
		  AND 'kt_press'=ANY(channels)
		  AND (fulfilment_status='completed'
		       OR (fulfilment_status='scheduled' AND scheduled_for <= now()))`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]bool)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

const boostOrderCols = `id, draft_token, expo_id, subscriber_user_id, offer_id, channels,
	subtotal_rwf, discount_percent, discount_rwf, total_rwf, payment_status,
	fulfilment_status, created_at, updated_at, paid_at, scheduled_for, internal_note,
	publication_url, last_handled_by`

func scanBoostOrder(row pgx.Row, o *domain.DealBoostOrder) error {
	return row.Scan(&o.ID, &o.DraftToken, &o.ExpoID, &o.SubscriberUserID, &o.OfferID,
		&o.Channels, &o.SubtotalRWF, &o.DiscountPercent, &o.DiscountRWF, &o.TotalRWF,
		&o.PaymentStatus, &o.FulfilmentStatus, &o.CreatedAt, &o.UpdatedAt, &o.PaidAt,
		&o.ScheduledFor, &o.InternalNote, &o.PublicationURL, &o.LastHandledBy)
}

func (r *DealBoostRepo) ByDraft(ctx context.Context, token uuid.UUID) (domain.DealBoostOrder, error) {
	var o domain.DealBoostOrder
	err := scanBoostOrder(r.Pool.QueryRow(ctx,
		`SELECT `+boostOrderCols+` FROM deal_boost_orders WHERE draft_token = $1`, token), &o)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

// ByOffer lets an exhibitor see the fulfilment state after the anonymous
// draft token has been claimed and is no longer a valid public credential.
func (r *DealBoostRepo) ByOffer(ctx context.Context, offerID int) (domain.DealBoostOrder, error) {
	var o domain.DealBoostOrder
	err := scanBoostOrder(r.Pool.QueryRow(ctx,
		`SELECT `+boostOrderCols+` FROM deal_boost_orders WHERE offer_id = $1`, offerID), &o)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

// UnpaidByExhibitor returns the newest promotion order attached to one of the
// exhibitor's offers that still belongs in checkout. Direct legacy payments
// already being processed are deliberately excluded to avoid collecting the
// same promotion twice.
func (r *DealBoostRepo) UnpaidByExhibitor(ctx context.Context, exhibitorID uuid.UUID) (domain.DealBoostOrder, error) {
	var o domain.DealBoostOrder
	err := scanBoostOrder(r.Pool.QueryRow(ctx, `
		SELECT `+boostOrderCols+`
		FROM deal_boost_orders bo
		JOIN offers o ON o.id = bo.offer_id
		WHERE o.exhibitor_id = $1
		  AND bo.payment_status IN ('UNPAID', 'FAILED')
		ORDER BY bo.created_at DESC
		LIMIT 1`, exhibitorID), &o)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

const boostPaymentCols = `id, order_id, amount_rwf, currency, method, payer_name, payer_email,
	msisdn, refid, tid, customer_ref, status, created_at, updated_at`

func scanBoostPayment(row pgx.Row, p *domain.DealBoostPayment) error {
	return row.Scan(&p.ID, &p.OrderID, &p.AmountRWF, &p.Currency, &p.Method, &p.PayerName,
		&p.PayerEmail, &p.MSISDN, &p.RefID, &p.TID, &p.CustomerRef, &p.Status,
		&p.CreatedAt, &p.UpdatedAt)
}

func (r *DealBoostRepo) CreatePayment(ctx context.Context, p domain.DealBoostPayment) (domain.DealBoostPayment, error) {
	var out domain.DealBoostPayment
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)

	var total int64
	var status string
	if err := tx.QueryRow(ctx,
		`SELECT total_rwf, payment_status FROM deal_boost_orders WHERE id=$1 FOR UPDATE`, p.OrderID,
	).Scan(&total, &status); err != nil {
		return out, err
	}
	if status == "SUCCESS" || p.AmountRWF != total {
		return out, ErrConflict
	}
	err = scanBoostPayment(tx.QueryRow(ctx, `
		INSERT INTO deal_boost_payments
		       (order_id, amount_rwf, currency, method, payer_name, payer_email, msisdn, customer_ref)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING `+boostPaymentCols,
		p.OrderID, p.AmountRWF, p.Currency, p.Method, p.PayerName, p.PayerEmail, p.MSISDN, p.CustomerRef), &out)
	if err != nil {
		return out, err
	}
	if _, err := tx.Exec(ctx, `UPDATE deal_boost_orders SET payment_status='PENDING', updated_at=now() WHERE id=$1`, p.OrderID); err != nil {
		return out, err
	}
	if err := tx.Commit(ctx); err != nil {
		return out, err
	}
	return out, nil
}

func (r *DealBoostRepo) SetPaymentRefs(ctx context.Context, id uuid.UUID, refid, tid string) error {
	_, err := r.Pool.Exec(ctx,
		`UPDATE deal_boost_payments SET refid=$2, tid=$3, updated_at=now() WHERE id=$1`, id, refid, tid)
	return err
}

func (r *DealBoostRepo) SetPaymentStatus(ctx context.Context, id uuid.UUID, status string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var orderID uuid.UUID
	if err := tx.QueryRow(ctx, `
		UPDATE deal_boost_payments SET status=$2, updated_at=now()
		WHERE id=$1 AND status='PENDING' RETURNING order_id`, id, status,
	).Scan(&orderID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	if status == "SUCCESS" {
		_, err = tx.Exec(ctx, `
			UPDATE deal_boost_orders
			SET payment_status='SUCCESS', fulfilment_status='ready', paid_at=now(), updated_at=now()
			WHERE id=$1 AND payment_status <> 'SUCCESS'`, orderID)
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE deal_boost_orders SET payment_status='FAILED', updated_at=now()
			WHERE id=$1 AND payment_status <> 'SUCCESS'`, orderID)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *DealBoostRepo) LatestPayment(ctx context.Context, orderID uuid.UUID) (domain.DealBoostPayment, error) {
	var p domain.DealBoostPayment
	err := scanBoostPayment(r.Pool.QueryRow(ctx,
		`SELECT `+boostPaymentCols+` FROM deal_boost_payments WHERE order_id=$1 ORDER BY created_at DESC LIMIT 1`, orderID), &p)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (r *DealBoostRepo) ExpireSilentPending(ctx context.Context, age time.Duration) (int64, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id FROM deal_boost_payments
		WHERE status='PENDING' AND created_at < now() - $1::interval`, age.String())
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, id := range ids {
		if err := r.SetPaymentStatus(ctx, id, "FAILED"); err != nil {
			return int64(len(ids)), err
		}
	}
	return int64(len(ids)), nil
}

func (r *DealBoostRepo) ListPending(ctx context.Context, limit int) ([]domain.DealBoostPayment, error) {
	rows, err := r.Pool.Query(ctx, `SELECT `+boostPaymentCols+` FROM deal_boost_payments
		WHERE status='PENDING' AND (refid <> '' OR tid LIKE 'cs_%') AND created_at > now() - interval '48 hours'
		ORDER BY created_at LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.DealBoostPayment
	for rows.Next() {
		var p domain.DealBoostPayment
		if err := rows.Scan(&p.ID, &p.OrderID, &p.AmountRWF, &p.Currency, &p.Method,
			&p.PayerName, &p.PayerEmail, &p.MSISDN, &p.RefID, &p.TID, &p.CustomerRef,
			&p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type AdminBoostOrderRow struct {
	ID               uuid.UUID
	DraftToken       uuid.UUID
	BusinessName     string
	Body             string
	Details          string
	ImageURL         string
	Channels         []string
	SubtotalRWF      int64
	DiscountPercent  int
	DiscountRWF      int64
	TotalRWF         int64
	PaymentStatus    string
	FulfilmentStatus string
	OfferID          *int
	PayerName        string
	PayerEmail       string
	MSISDN           string
	Method           string
	RefID            string
	CustomerRef      string
	CreatedAt        time.Time
	PaidAt           *time.Time
	ScheduledFor     *time.Time
	InternalNote     string
	PublicationURL   string
	LastHandledBy    *uuid.UUID
	WidgetViews      int64
	WidgetUniques    int64
	WidgetClicks     int64
	WidgetEngaged    int64
	WidgetAvgDwellS  int64
}

type AdminBoostTotals struct {
	CollectedRWF int64
	Paid         int64
	Pending      int64
	Failed       int64
	Unpaid       int64
	Ready        int64
	Scheduled    int64
	Completed    int64
}

func (r *DealBoostRepo) AdminTotals(ctx context.Context, expoID string) (AdminBoostTotals, error) {
	var t AdminBoostTotals
	err := r.Pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(total_rwf) FILTER (WHERE payment_status='SUCCESS'), 0)::bigint,
		       COUNT(*) FILTER (WHERE payment_status='SUCCESS')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='PENDING')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='FAILED')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='UNPAID')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='SUCCESS' AND fulfilment_status='ready')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='SUCCESS' AND fulfilment_status='scheduled')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='SUCCESS' AND fulfilment_status='completed')::bigint
		FROM deal_boost_orders WHERE expo_id=$1`, expoID,
	).Scan(&t.CollectedRWF, &t.Paid, &t.Pending, &t.Failed, &t.Unpaid, &t.Ready, &t.Scheduled, &t.Completed)
	return t, err
}

func (r *DealBoostRepo) AdminList(ctx context.Context, expoID, paymentStatus, fulfilmentStatus, channel, query string, limit int) ([]AdminBoostOrderRow, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT o.id, o.draft_token, d.business_name, d.body, d.details, d.image_url, o.channels,
		       o.subtotal_rwf, o.discount_percent, o.discount_rwf, o.total_rwf,
		       o.payment_status, o.fulfilment_status, o.offer_id,
		       COALESCE(p.payer_name,''), COALESCE(p.payer_email,''), COALESCE(p.msisdn,''),
		       COALESCE(p.method,''), COALESCE(p.refid,''), COALESCE(p.customer_ref,''),
		       o.created_at, o.paid_at, o.scheduled_for, o.internal_note,
		       o.publication_url, o.last_handled_by,
		       COALESCE(wm.views,0), COALESCE(wm.uniques,0), COALESCE(wm.clicks,0),
		       COALESCE(wm.engaged,0), COALESCE(wm.avg_dwell_s,0)
		FROM deal_boost_orders o
		JOIN deal_drafts d ON d.token=o.draft_token
		LEFT JOIN LATERAL (
			SELECT payer_name, payer_email, msisdn, method, refid, customer_ref
			FROM deal_boost_payments
			WHERE order_id=o.id
			ORDER BY (status='SUCCESS') DESC, created_at DESC
			LIMIT 1
		) p ON true
		LEFT JOIN LATERAL (
			SELECT COUNT(*) FILTER (WHERE ev.kind='widget_item_view')::bigint AS views,
			       COUNT(DISTINCT ev.session_hash) FILTER (WHERE ev.kind='widget_item_view')::bigint AS uniques,
			       COUNT(*) FILTER (WHERE ev.kind='widget_click')::bigint AS clicks,
			       COUNT(*) FILTER (WHERE ev.kind='widget_item_engage')::bigint AS engaged,
			       COALESCE(ROUND(AVG(CASE WHEN ev.kind='widget_item_engage'
			         AND ev.meta->>'dwellMs' ~ '^[0-9]+$'
			         THEN (ev.meta->>'dwellMs')::numeric / 1000 END)),0)::bigint AS avg_dwell_s
			FROM events ev
			WHERE o.offer_id IS NOT NULL
			  AND ev.expo_id=o.expo_id
			  AND ev.meta->>'id'='offer-'||o.expo_id||'-'||o.offer_id::text
			  AND ev.occurred_at >= COALESCE(o.scheduled_for,o.paid_at,o.created_at)
		) wm ON true
		WHERE o.expo_id=$1
		  AND ($2='' OR o.payment_status=$2)
		  AND ($3='' OR o.fulfilment_status=$3)
		  AND ($4='' OR $4=ANY(o.channels))
		  AND ($5='' OR d.business_name ILIKE '%'||$5||'%' OR d.body ILIKE '%'||$5||'%'
		       OR p.payer_name ILIKE '%'||$5||'%' OR p.msisdn ILIKE '%'||$5||'%')
		ORDER BY CASE o.fulfilment_status WHEN 'ready' THEN 0 WHEN 'scheduled' THEN 1 WHEN 'completed' THEN 2 ELSE 3 END,
		         o.paid_at DESC NULLS LAST, o.created_at DESC
		LIMIT $6`, expoID, paymentStatus, fulfilmentStatus, channel, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminBoostOrderRow
	for rows.Next() {
		var row AdminBoostOrderRow
		if err := rows.Scan(&row.ID, &row.DraftToken, &row.BusinessName, &row.Body, &row.Details,
			&row.ImageURL, &row.Channels, &row.SubtotalRWF, &row.DiscountPercent, &row.DiscountRWF,
			&row.TotalRWF, &row.PaymentStatus, &row.FulfilmentStatus, &row.OfferID,
			&row.PayerName, &row.PayerEmail, &row.MSISDN, &row.Method, &row.RefID,
			&row.CustomerRef, &row.CreatedAt, &row.PaidAt, &row.ScheduledFor, &row.InternalNote,
			&row.PublicationURL, &row.LastHandledBy, &row.WidgetViews, &row.WidgetUniques,
			&row.WidgetClicks, &row.WidgetEngaged, &row.WidgetAvgDwellS); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type BoostFulfilmentUpdate struct {
	Status                   string
	ScheduledFor             *time.Time
	InternalNote             string
	PublicationURL           string
	ActorUserID              uuid.UUID
	UpdateOperationalDetails bool
}

func (r *DealBoostRepo) UpdateFulfilment(ctx context.Context, expoID string, id uuid.UUID, in BoostFulfilmentUpdate) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var offerID *int
	var previous string
	if err := tx.QueryRow(ctx, `SELECT offer_id, fulfilment_status FROM deal_boost_orders
		WHERE id=$1 AND expo_id=$2 AND payment_status='SUCCESS' FOR UPDATE`, id, expoID,
	).Scan(&offerID, &previous); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE deal_boost_orders
		SET fulfilment_status=$3,
		    scheduled_for=CASE WHEN $8 THEN $4 ELSE scheduled_for END,
		    internal_note=CASE WHEN $8 THEN $5 ELSE internal_note END,
		    publication_url=CASE WHEN $8 THEN $6 ELSE publication_url END,
		    last_handled_by=$7, updated_at=now()
		WHERE id=$1 AND expo_id=$2`, id, expoID, in.Status, in.ScheduledFor,
		in.InternalNote, in.PublicationURL, in.ActorUserID, in.UpdateOperationalDetails); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO deal_boost_events
		       (order_id, actor_user_id, from_status, to_status, note, publication_url)
		VALUES ($1,$2,$3,$4,$5,$6)`, id, in.ActorUserID, previous, in.Status,
		in.InternalNote, in.PublicationURL); err != nil {
		return err
	}
	if offerID != nil {
		requestStatus := in.Status
		if in.Status == "ready" {
			requestStatus = "requested"
		}
		if _, err := tx.Exec(ctx, `UPDATE offer_boost_requests SET status=$2, updated_at=now() WHERE offer_id=$1`, *offerID, requestStatus); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
