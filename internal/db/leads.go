package db

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type LeadRepo struct {
	pool *pgxpool.Pool
}

func NewLeadRepo(pool *pgxpool.Pool) *LeadRepo {
	return &LeadRepo{pool: pool}
}

func (r *LeadRepo) Create(ctx context.Context, l domain.Lead) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO leads (expo_id, exhibitor_id, name, phone, email, intent, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		l.ExpoID, l.ExhibitorID, l.Name, l.Phone, l.Email, l.Intent, l.Note)
	return err
}

type LeadFilter struct {
	Intent string
	Sort   string
	Limit  int
}

func (r *LeadRepo) ListByExhibitor(ctx context.Context, exhibitorID uuid.UUID, f LeadFilter) ([]domain.Lead, error) {
	if f.Limit <= 0 {
		f.Limit = 500
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, expo_id, exhibitor_id, name, phone, email, intent, note, created_at
		FROM leads
		WHERE exhibitor_id = $1 AND ($2 = '' OR intent = $2)
		ORDER BY
			CASE WHEN $3 = 'oldest' THEN created_at END ASC,
			CASE WHEN $3 = 'intent' THEN intent END ASC,
			created_at DESC
		LIMIT $4`, exhibitorID, f.Intent, f.Sort, f.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Lead
	for rows.Next() {
		var l domain.Lead
		if err := rows.Scan(&l.ID, &l.ExpoID, &l.ExhibitorID, &l.Name, &l.Phone, &l.Email, &l.Intent, &l.Note, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

type LeadStats struct {
	Total   int64
	Last30d int64
}

func (r *LeadRepo) Stats(ctx context.Context, exhibitorID uuid.UUID) (LeadStats, error) {
	var s LeadStats
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::bigint,
		       COUNT(*) FILTER (WHERE created_at >= now() - interval '30 days')::bigint
		FROM leads WHERE exhibitor_id = $1`, exhibitorID).Scan(&s.Total, &s.Last30d)
	return s, err
}

func (r *LeadRepo) Count(ctx context.Context, exhibitorID uuid.UUID, intent string) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::bigint FROM leads
		WHERE exhibitor_id = $1 AND ($2 = '' OR intent = $2)`, exhibitorID, intent).Scan(&n)
	return n, err
}
