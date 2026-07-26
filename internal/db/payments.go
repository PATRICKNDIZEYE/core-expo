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

type PaymentRepo struct {
	Pool *pgxpool.Pool
}

func NewPaymentRepo(pool *pgxpool.Pool) *PaymentRepo { return &PaymentRepo{Pool: pool} }

const paymentCols = `id, user_id, expo_id, exhibitor_id, amount, package_code, currency, method, msisdn,
	refid, tid, customer_ref, status, created_at, updated_at`

func scanPayment(row pgx.Row, p *domain.Payment) error {
	return row.Scan(&p.ID, &p.UserID, &p.ExpoID, &p.ExhibitorID, &p.Amount, &p.PackageCode, &p.Currency, &p.Method,
		&p.MSISDN, &p.RefID, &p.TID, &p.CustomerRef, &p.Status, &p.CreatedAt, &p.UpdatedAt)
}

// Create inserts a PENDING attempt; gateway refs are attached after initiation.
func (r *PaymentRepo) Create(ctx context.Context, p domain.Payment) (domain.Payment, error) {
	var out domain.Payment
	err := scanPayment(r.Pool.QueryRow(ctx,
		`INSERT INTO payments (user_id, expo_id, exhibitor_id, amount, package_code, currency, method, msisdn, customer_ref)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING `+paymentCols,
		p.UserID, p.ExpoID, p.ExhibitorID, p.Amount, p.PackageCode, p.Currency, p.Method, p.MSISDN, p.CustomerRef), &out)
	return out, err
}

func (r *PaymentRepo) SetGatewayRefs(ctx context.Context, id uuid.UUID, refid, tid string) error {
	_, err := r.Pool.Exec(ctx,
		`UPDATE payments SET refid = $2, tid = $3, updated_at = now() WHERE id = $1`, id, refid, tid)
	return err
}

func (r *PaymentRepo) SetStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := r.Pool.Exec(ctx,
		`UPDATE payments SET status = $2, updated_at = now() WHERE id = $1`, id, status)
	return err
}

// ExpireSilentPending records MoMo prompts that received no customer response.
func (r *PaymentRepo) ExpireSilentPending(ctx context.Context, age time.Duration) (int64, error) {
	tag, err := r.Pool.Exec(ctx, `UPDATE payments SET status='FAILED', updated_at=now()
		WHERE status='PENDING' AND created_at < now() - $1::interval`, age.String())
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// MarkSuccess settles a payment and, in the same statement, publishes the
// exhibitor it belongs to: payment is the activation gate for the digital
// catalogue listing, so a successful payment auto-approves the profile and
// closes its onboarding journey. COALESCE preserves an earlier approval; a
// NULL exhibitor_id just settles the payment.
func (r *PaymentRepo) MarkSuccess(ctx context.Context, id uuid.UUID) error {
	_, err := r.Pool.Exec(ctx,
		`WITH pay AS (
		     UPDATE payments SET status = 'SUCCESS', updated_at = now()
		     WHERE id = $1
		     RETURNING exhibitor_id
		 ), published AS (
		 UPDATE exhibitors e
		    SET approved_at = COALESCE(e.approved_at, now()), updated_at = now()
		   FROM pay
		  WHERE pay.exhibitor_id IS NOT NULL AND e.id = pay.exhibitor_id
		  RETURNING e.id
		 )
		 UPDATE exhibitor_onboarding o
		    SET current_step = 5, completed_at = COALESCE(o.completed_at, now()), updated_at = now()
		   FROM published
		  WHERE o.exhibitor_id = published.id`, id)
	return err
}

// LatestByUser returns the user's most recent attempt for one expo,
// regardless of status.
func (r *PaymentRepo) LatestByUser(ctx context.Context, userID uuid.UUID, expoID string) (domain.Payment, error) {
	var p domain.Payment
	err := scanPayment(r.Pool.QueryRow(ctx,
		`SELECT `+paymentCols+` FROM payments
		 WHERE user_id = $1 AND expo_id = $2 ORDER BY created_at DESC LIMIT 1`, userID, expoID), &p)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

// SuccessByUser returns the user's successful payment for one expo, if any.
func (r *PaymentRepo) SuccessByUser(ctx context.Context, userID uuid.UUID, expoID string) (domain.Payment, error) {
	var p domain.Payment
	err := scanPayment(r.Pool.QueryRow(ctx,
		`SELECT `+paymentCols+` FROM payments
		 WHERE user_id = $1 AND expo_id = $2 AND status = 'SUCCESS'
		   AND (amount <> 20000 OR created_at > now() - interval '7 days')
		 ORDER BY created_at DESC LIMIT 1`, userID, expoID), &p)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

// ListPending returns reconcilable attempts: initiated at the gateway
// (refid set) and younger than 48h — older ones are dead by then.
func (r *PaymentRepo) ListPending(ctx context.Context, limit int) ([]domain.Payment, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT `+paymentCols+` FROM payments
		 WHERE status = 'PENDING' AND (refid <> '' OR tid LIKE 'cs_%')
		   AND created_at > now() - interval '48 hours'
		 ORDER BY created_at
		 LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Payment
	for rows.Next() {
		var p domain.Payment
		if err := scanPayment(rows, &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ---- Admin listing ----

// AdminPaymentRow is a lean projection for the admin payments table.
type AdminPaymentRow struct {
	ID          uuid.UUID
	Business    string
	DisplayName string
	Email       string
	MSISDN      string
	AmountFmt   string // "147,000"
	PackageCode string
	Currency    string
	Method      string
	RefID       string
	Status      string
	CreatedAt   string
}

type PaymentTotals struct {
	CollectedRWF int64 // sum of SUCCESS amounts
	Succeeded    int64
	Pending      int64
	Failed       int64
	Total        int64
}

func (r *PaymentRepo) Totals(ctx context.Context, expoID string) (PaymentTotals, error) {
	var t PaymentTotals
	err := r.Pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount) FILTER (WHERE status = 'SUCCESS'), 0)::bigint,
		        COUNT(*) FILTER (WHERE status = 'SUCCESS')::bigint,
		        COUNT(*) FILTER (WHERE status = 'PENDING')::bigint,
		        COUNT(*) FILTER (WHERE status = 'FAILED')::bigint,
		        COUNT(*)::bigint
		 FROM payments WHERE expo_id = $1`, expoID).Scan(&t.CollectedRWF, &t.Succeeded, &t.Pending, &t.Failed, &t.Total)
	return t, err
}

// CountFiltered counts rows for one status ("" = all).
func (r *PaymentRepo) CountFiltered(ctx context.Context, expoID, status string) (int64, error) {
	var n int64
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint FROM payments WHERE expo_id = $1 AND ($2 = '' OR status = $2)`,
		expoID, status).Scan(&n)
	return n, err
}

func (r *PaymentRepo) ListAdmin(ctx context.Context, expoID, status string, limit, offset int) ([]AdminPaymentRow, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT p.id,
		        COALESCE(e.name, u.display_name),
		        u.display_name, u.email,
		        p.msisdn,
		        to_char(p.amount, 'FM999,999,999'),
		        p.package_code, p.currency, p.method, p.refid, p.status,
		        to_char(p.created_at, 'YYYY-MM-DD HH24:MI')
		 FROM payments p
		 JOIN users u ON u.id = p.user_id
		 LEFT JOIN exhibitors e ON e.id = p.exhibitor_id
		 WHERE p.expo_id = $1 AND ($2 = '' OR p.status = $2)
		 ORDER BY p.created_at DESC
		 LIMIT $3 OFFSET $4`, expoID, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminPaymentRow
	for rows.Next() {
		var r AdminPaymentRow
		if err := rows.Scan(&r.ID, &r.Business, &r.DisplayName, &r.Email, &r.MSISDN,
			&r.AmountFmt, &r.PackageCode, &r.Currency, &r.Method, &r.RefID, &r.Status, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
