package db

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type OnboardingRepo struct{ Pool *pgxpool.Pool }

func NewOnboardingRepo(pool *pgxpool.Pool) *OnboardingRepo {
	return &OnboardingRepo{Pool: pool}
}

// State creates a durable progress row on first use, then returns it.
func (r *OnboardingRepo) State(ctx context.Context, exhibitorID uuid.UUID) (domain.OnboardingState, error) {
	var state domain.OnboardingState
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO exhibitor_onboarding (exhibitor_id)
		VALUES ($1)
		ON CONFLICT (exhibitor_id) DO NOTHING`, exhibitorID)
	if err != nil {
		return state, err
	}
	err = r.Pool.QueryRow(ctx, `
		SELECT exhibitor_id, current_step, logo_skipped, product_skipped,
		       selected_package_code, completed_at, created_at, updated_at
		FROM exhibitor_onboarding
		WHERE exhibitor_id = $1`, exhibitorID,
	).Scan(
		&state.ExhibitorID, &state.CurrentStep, &state.LogoSkipped,
		&state.ProductSkipped, &state.SelectedPackageCode, &state.CompletedAt,
		&state.CreatedAt, &state.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return state, ErrNotFound
	}
	return state, err
}

func (r *OnboardingRepo) SetSelectedPackage(ctx context.Context, exhibitorID uuid.UUID, code string) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE exhibitor_onboarding
		SET selected_package_code = $2, updated_at = now()
		WHERE exhibitor_id = $1`, exhibitorID, code)
	return err
}

// Advance only moves forwards, so duplicate submissions and back-button posts
// can never erase progress.
func (r *OnboardingRepo) Advance(ctx context.Context, exhibitorID uuid.UUID, step int) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE exhibitor_onboarding
		SET current_step = GREATEST(current_step, $2), updated_at = now()
		WHERE exhibitor_id = $1`, exhibitorID, step)
	return err
}

func (r *OnboardingRepo) SkipLogo(ctx context.Context, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE exhibitor_onboarding
		SET logo_skipped = true, current_step = GREATEST(current_step, 4), updated_at = now()
		WHERE exhibitor_id = $1`, exhibitorID)
	return err
}

func (r *OnboardingRepo) SkipProduct(ctx context.Context, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE exhibitor_onboarding
		SET product_skipped = true, current_step = 5, updated_at = now()
		WHERE exhibitor_id = $1`, exhibitorID)
	return err
}

func (r *OnboardingRepo) Complete(ctx context.Context, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE exhibitor_onboarding
		SET current_step = 5, completed_at = COALESCE(completed_at, now()), updated_at = now()
		WHERE exhibitor_id = $1`, exhibitorID)
	return err
}

// CompleteFree publishes an exhibitor and closes onboarding without creating a
// payment. Registration is free; paid products such as the Digital Business
// Card remain separate, optional purchases.
func (r *OnboardingRepo) CompleteFree(ctx context.Context, exhibitorID uuid.UUID) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE exhibitors
		SET approved_at = COALESCE(approved_at, now()), updated_at = now()
		WHERE id = $1`, exhibitorID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE exhibitor_onboarding
		SET current_step = 5, completed_at = COALESCE(completed_at, now()), updated_at = now()
		WHERE exhibitor_id = $1`, exhibitorID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
