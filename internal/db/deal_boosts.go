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

const boostOrderCols = `id, draft_token, expo_id, subscriber_user_id, offer_id, channels,
	subtotal_rwf, discount_percent, discount_rwf, total_rwf, payment_status,
	fulfilment_status, created_at, updated_at, paid_at`

func scanBoostOrder(row pgx.Row, o *domain.DealBoostOrder) error {
	return row.Scan(&o.ID, &o.DraftToken, &o.ExpoID, &o.SubscriberUserID, &o.OfferID,
		&o.Channels, &o.SubtotalRWF, &o.DiscountPercent, &o.DiscountRWF, &o.TotalRWF,
		&o.PaymentStatus, &o.FulfilmentStatus, &o.CreatedAt, &o.UpdatedAt, &o.PaidAt)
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
}

type AdminBoostTotals struct {
	CollectedRWF int64
	Paid         int64
	Pending      int64
	Failed       int64
	Unpaid       int64
	Ready        int64
}

func (r *DealBoostRepo) AdminTotals(ctx context.Context, expoID string) (AdminBoostTotals, error) {
	var t AdminBoostTotals
	err := r.Pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(total_rwf) FILTER (WHERE payment_status='SUCCESS'), 0)::bigint,
		       COUNT(*) FILTER (WHERE payment_status='SUCCESS')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='PENDING')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='FAILED')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='UNPAID')::bigint,
		       COUNT(*) FILTER (WHERE payment_status='SUCCESS' AND fulfilment_status='ready')::bigint
		FROM deal_boost_orders WHERE expo_id=$1`, expoID,
	).Scan(&t.CollectedRWF, &t.Paid, &t.Pending, &t.Failed, &t.Unpaid, &t.Ready)
	return t, err
}

func (r *DealBoostRepo) AdminList(ctx context.Context, expoID, paymentStatus, fulfilmentStatus, channel string, limit int) ([]AdminBoostOrderRow, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT o.id, o.draft_token, d.business_name, d.body, d.details, o.channels,
		       o.subtotal_rwf, o.discount_percent, o.discount_rwf, o.total_rwf,
		       o.payment_status, o.fulfilment_status, o.offer_id,
		       COALESCE(p.payer_name,''), COALESCE(p.payer_email,''), COALESCE(p.msisdn,''),
		       COALESCE(p.method,''), COALESCE(p.refid,''), COALESCE(p.customer_ref,''),
		       o.created_at, o.paid_at
		FROM deal_boost_orders o
		JOIN deal_drafts d ON d.token=o.draft_token
		LEFT JOIN LATERAL (
			SELECT payer_name, payer_email, msisdn, method, refid, customer_ref
			FROM deal_boost_payments
			WHERE order_id=o.id
			ORDER BY (status='SUCCESS') DESC, created_at DESC
			LIMIT 1
		) p ON true
		WHERE o.expo_id=$1
		  AND ($2='' OR o.payment_status=$2)
		  AND ($3='' OR o.fulfilment_status=$3)
		  AND ($4='' OR $4=ANY(o.channels))
		ORDER BY o.paid_at DESC NULLS LAST, o.created_at DESC
		LIMIT $5`, expoID, paymentStatus, fulfilmentStatus, channel, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminBoostOrderRow
	for rows.Next() {
		var row AdminBoostOrderRow
		if err := rows.Scan(&row.ID, &row.DraftToken, &row.BusinessName, &row.Body, &row.Details,
			&row.Channels, &row.SubtotalRWF, &row.DiscountPercent, &row.DiscountRWF,
			&row.TotalRWF, &row.PaymentStatus, &row.FulfilmentStatus, &row.OfferID,
			&row.PayerName, &row.PayerEmail, &row.MSISDN, &row.Method, &row.RefID,
			&row.CustomerRef, &row.CreatedAt, &row.PaidAt); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *DealBoostRepo) UpdateFulfilment(ctx context.Context, expoID string, id uuid.UUID, status string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var offerID *int
	err = tx.QueryRow(ctx, `
		UPDATE deal_boost_orders SET fulfilment_status=$3, updated_at=now()
		WHERE id=$1 AND expo_id=$2 AND payment_status='SUCCESS'
		RETURNING offer_id`, id, expoID, status).Scan(&offerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if offerID != nil {
		requestStatus := status
		if status == "ready" {
			requestStatus = "requested"
		}
		if _, err := tx.Exec(ctx, `UPDATE offer_boost_requests SET status=$2, updated_at=now() WHERE offer_id=$1`, *offerID, requestStatus); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
