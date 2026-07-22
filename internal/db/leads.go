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
		INSERT INTO leads (expo_id, exhibitor_id, name, phone, email, note)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		l.ExpoID, l.ExhibitorID, l.Name, l.Phone, l.Email, l.Note)
	return err
}

func (r *LeadRepo) ListByExhibitor(ctx context.Context, exhibitorID uuid.UUID, limit int) ([]domain.Lead, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, expo_id, exhibitor_id, name, phone, email, note, created_at
		FROM leads
		WHERE exhibitor_id = $1
		ORDER BY created_at DESC
		LIMIT $2`, exhibitorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Lead
	for rows.Next() {
		var l domain.Lead
		if err := rows.Scan(&l.ID, &l.ExpoID, &l.ExhibitorID, &l.Name, &l.Phone, &l.Email, &l.Note, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
