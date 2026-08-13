package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type ExpoRepo struct{ pool *pgxpool.Pool }

func NewExpoRepo(pool *pgxpool.Pool) *ExpoRepo { return &ExpoRepo{pool: pool} }

const expoCols = `id, name, short_name, tagline, venue, maps_query,
       starts_on, ends_on, fee_rwf, ref_prefix, active, display_order,
       widget_enabled, widget_intro_mode, widget_target_url,
       widget_label_rw, widget_label_en, widget_label_fr`

func scanExpo(row pgx.Row) (domain.Expo, error) {
	var e domain.Expo
	err := row.Scan(&e.ID, &e.Name, &e.ShortName, &e.Tagline, &e.Venue, &e.MapsQuery,
		&e.StartsOn, &e.EndsOn, &e.FeeRWF, &e.RefPrefix, &e.Active, &e.DisplayOrder,
		&e.WidgetEnabled, &e.WidgetIntroMode, &e.WidgetTargetURL,
		&e.WidgetLabelRW, &e.WidgetLabelEN, &e.WidgetLabelFR)
	return e, err
}

// UpdateWidget changes the campaign served to every partner embed. Keeping
// this on the expo row makes the script URL stable while KT rotates creatives.
func (r *ExpoRepo) UpdateWidget(ctx context.Context, e domain.Expo) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE expos SET widget_enabled=$2, widget_intro_mode=$3,
		       widget_target_url=$4, widget_label_rw=$5, widget_label_en=$6,
		       widget_label_fr=$7, updated_at=now()
		 WHERE id=$1`,
		e.ID, e.WidgetEnabled, e.WidgetIntroMode, e.WidgetTargetURL,
		e.WidgetLabelRW, e.WidgetLabelEN, e.WidgetLabelFR)
	return err
}

// List returns the single public fair. Historical expo rows stay in the
// database, but only RITF is available to visitors and account workflows.
func (r *ExpoRepo) List(ctx context.Context) ([]domain.Expo, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+expoCols+` FROM expos WHERE active AND id = 'ritf' ORDER BY display_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Expo
	for rows.Next() {
		e, err := scanExpo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *ExpoRepo) ByID(ctx context.Context, id string) (domain.Expo, error) {
	e, err := scanExpo(r.pool.QueryRow(ctx, `SELECT `+expoCols+` FROM expos WHERE id = $1`, id))
	if err == pgx.ErrNoRows {
		return e, ErrNotFound
	}
	return e, err
}

// Update edits the organiser-facing settings of an expo.
func (r *ExpoRepo) Update(ctx context.Context, e domain.Expo) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE expos SET name=$2, short_name=$3, tagline=$4, venue=$5, maps_query=$6,
		       starts_on=$7, ends_on=$8, fee_rwf=$9, updated_at=now()
		 WHERE id=$1`,
		e.ID, e.Name, e.ShortName, e.Tagline, e.Venue, e.MapsQuery,
		e.StartsOn, e.EndsOn, e.FeeRWF)
	return err
}
