package db

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type ReferralRepo struct{ Pool *pgxpool.Pool }

const registrationCodeSuffix = "EXPO2026"

func NewReferralRepo(pool *pgxpool.Pool) *ReferralRepo {
	return &ReferralRepo{Pool: pool}
}

func registrationCode(id int64) string {
	return fmt.Sprintf("%03d%s", id, registrationCodeSuffix)
}

func parseRegistrationCode(raw string) (int64, bool) {
	raw = strings.ToUpper(strings.TrimSpace(raw))
	if raw == "" {
		return 0, false
	}
	// Numeric-only codes were issued before the Expo 2026 suffix was added.
	// Continue accepting them so existing printed or shared codes still work.
	if strings.HasSuffix(raw, registrationCodeSuffix) {
		raw = strings.TrimSuffix(raw, registrationCodeSuffix)
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

func (r *ReferralRepo) CreateAgent(ctx context.Context, expoID, name, phone string) (domain.RegistrationAgent, error) {
	var a domain.RegistrationAgent
	err := r.Pool.QueryRow(ctx, `
		INSERT INTO registration_agents (expo_id, name, phone)
		VALUES ($1,$2,$3)
		RETURNING id, expo_id, name, phone, active, created_at`,
		expoID, strings.TrimSpace(name), strings.TrimSpace(phone),
	).Scan(&a.ID, &a.ExpoID, &a.Name, &a.Phone, &a.Active, &a.CreatedAt)
	a.Code = registrationCode(a.ID)
	return a, err
}

func (r *ReferralRepo) ActiveByCode(ctx context.Context, expoID, code string) (domain.RegistrationAgent, error) {
	var a domain.RegistrationAgent
	id, ok := parseRegistrationCode(code)
	if !ok {
		return a, ErrNotFound
	}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, expo_id, name, phone, active, created_at
		FROM registration_agents
		WHERE expo_id=$1 AND id=$2 AND active=true`, expoID, id,
	).Scan(&a.ID, &a.ExpoID, &a.Name, &a.Phone, &a.Active, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrNotFound
	}
	a.Code = registrationCode(a.ID)
	return a, err
}

func (r *ReferralRepo) SetExhibitorAgent(ctx context.Context, exhibitorID uuid.UUID, agentID int64) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO exhibitor_referrals (exhibitor_id, agent_id)
		VALUES ($1,$2)
		ON CONFLICT (exhibitor_id) DO UPDATE
		SET agent_id=EXCLUDED.agent_id, submitted_at=now()`, exhibitorID, agentID)
	return err
}

func (r *ReferralRepo) CodeForExhibitor(ctx context.Context, exhibitorID uuid.UUID) (string, error) {
	var id int64
	err := r.Pool.QueryRow(ctx, `
		SELECT agent_id FROM exhibitor_referrals WHERE exhibitor_id=$1`, exhibitorID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return registrationCode(id), err
}

func (r *ReferralRepo) SetAgentActive(ctx context.Context, expoID string, id int64, active bool) error {
	tag, err := r.Pool.Exec(ctx, `
		UPDATE registration_agents
		SET active=$3, updated_at=now()
		WHERE expo_id=$1 AND id=$2`, expoID, id, active)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *ReferralRepo) Report(ctx context.Context, expoID string) ([]domain.RegistrationAgentReport, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT a.id, a.expo_id, a.name, a.phone, a.active, a.created_at,
		       COUNT(er.exhibitor_id)::bigint,
		       COUNT(p.id)::bigint,
		       COALESCE(SUM(p.amount),0)::bigint
		FROM registration_agents a
		LEFT JOIN exhibitor_referrals er ON er.agent_id=a.id
		LEFT JOIN exhibitors e ON e.id=er.exhibitor_id
		LEFT JOIN LATERAL (
			SELECT p.id, p.amount
			FROM payments p
			WHERE p.exhibitor_id=e.id
			  AND p.expo_id=a.expo_id
			  AND p.status='SUCCESS'
			  AND p.package_code <> 'boost_only'
			  AND (p.amount <> 20000 OR p.created_at > now() - interval '7 days')
			ORDER BY p.created_at
			LIMIT 1
		) p ON true
		WHERE a.expo_id=$1
		GROUP BY a.id
		ORDER BY a.id`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.RegistrationAgentReport
	for rows.Next() {
		var item domain.RegistrationAgentReport
		if err := rows.Scan(
			&item.ID, &item.ExpoID, &item.Name, &item.Phone, &item.Active, &item.CreatedAt,
			&item.Registrations, &item.Paid, &item.CollectedRWF,
		); err != nil {
			return nil, err
		}
		item.Code = registrationCode(item.ID)
		out = append(out, item)
	}
	return out, rows.Err()
}
