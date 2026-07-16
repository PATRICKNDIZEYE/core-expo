package db

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalyticsRepo struct{ Pool *pgxpool.Pool }

func NewAnalyticsRepo(p *pgxpool.Pool) *AnalyticsRepo { return &AnalyticsRepo{Pool: p} }

// InsertEvent inserts a single row. For high-throughput ingest use BatchInsert.
func (r *AnalyticsRepo) InsertEvent(ctx context.Context, kind string, sessionHash []byte, expoID *string, exhibitorID *uuid.UUID, boothCode *string, categoryID *int, meta []byte, occurredAt time.Time) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO events (kind, session_hash, expo_id, exhibitor_id, booth_code, category_id, meta, occurred_at)
		 VALUES ($1,$2,$3,$4,$5,$6,COALESCE($7::jsonb,'{}'::jsonb),$8)`,
		kind, sessionHash, expoID, exhibitorID, boothCode, categoryID, meta, occurredAt)
	return err
}

// EventRow is used by BatchInsert.
type EventRow struct {
	Kind        string
	SessionHash []byte
	ExpoID      *string
	ExhibitorID *uuid.UUID
	BoothCode   *string
	CategoryID  *int
	Meta        []byte // raw JSON
	OccurredAt  time.Time
}

// BatchInsert writes many events in a single round-trip using pgx's Batch
// pipeline mode. Each row is a separate INSERT, so nullable columns
// (exhibitor_id, booth_code, category_id) accept plain nil pointers without
// the reflection panics you get from typed-array UNNEST with nil elements.
func (r *AnalyticsRepo) BatchInsert(ctx context.Context, rows []EventRow) error {
	if len(rows) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	const q = `INSERT INTO events (kind, session_hash, expo_id, exhibitor_id, booth_code, category_id, meta, occurred_at)
	           VALUES ($1,$2,$3,$4,$5,$6,COALESCE($7::jsonb,'{}'::jsonb),$8)`
	for _, e := range rows {
		var meta []byte
		if len(e.Meta) > 0 {
			meta = e.Meta
		}
		batch.Queue(q, e.Kind, e.SessionHash, e.ExpoID, e.ExhibitorID, e.BoothCode, e.CategoryID, meta, e.OccurredAt)
	}
	br := r.Pool.SendBatch(ctx, batch)
	defer br.Close()
	for range rows {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	return nil
}

// ---------------- Aggregations ----------------

type KPIs struct {
	Events24h          int64
	Sessions24h        int64
	StorefrontViews24h int64
	Directions24h      int64
	Searches24h        int64
}

func (r *AnalyticsRepo) KPIs(ctx context.Context, expoID string) (KPIs, error) {
	var k KPIs
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint,
		        COUNT(DISTINCT session_hash)::bigint,
		        COUNT(*) FILTER (WHERE kind='view_storefront')::bigint,
		        COUNT(*) FILTER (WHERE kind='directions')::bigint,
		        COUNT(*) FILTER (WHERE kind='search')::bigint
		 FROM events
		 WHERE expo_id = $1
		   AND occurred_at > now() - interval '24 hours'`, expoID,
	).Scan(&k.Events24h, &k.Sessions24h, &k.StorefrontViews24h, &k.Directions24h, &k.Searches24h)
	return k, err
}

type BoothRank struct {
	BoothCode string
	Views     int64
	Uniques   int64
}

func (r *AnalyticsRepo) TopBooths24h(ctx context.Context, expoID string, limit int) ([]BoothRank, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT booth_code, COUNT(*)::bigint, COUNT(DISTINCT session_hash)::bigint
		 FROM events
		 WHERE expo_id = $1
		   AND kind = 'view_storefront'
		   AND booth_code IS NOT NULL
		   AND occurred_at > now() - interval '24 hours'
		 GROUP BY booth_code
		 ORDER BY 3 DESC, 2 DESC
		 LIMIT $2`, expoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BoothRank
	for rows.Next() {
		var b BoothRank
		if err := rows.Scan(&b.BoothCode, &b.Views, &b.Uniques); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

type CategoryRank struct {
	CategoryID   int
	CategoryName string
	Views        int64
}

func (r *AnalyticsRepo) TopCategories24h(ctx context.Context, expoID string, limit int) ([]CategoryRank, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT c.id, c.name, COUNT(*)::bigint
		 FROM events e JOIN categories c ON c.id = e.category_id
		 WHERE e.expo_id = $1
		   AND e.occurred_at > now() - interval '24 hours'
		 GROUP BY c.id, c.name
		 ORDER BY 3 DESC
		 LIMIT $2`, expoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CategoryRank
	for rows.Next() {
		var c CategoryRank
		if err := rows.Scan(&c.CategoryID, &c.CategoryName, &c.Views); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type HourBucket struct {
	Bucket   time.Time
	Events   int64
	Sessions int64
}

func (r *AnalyticsRepo) TrafficByHour(ctx context.Context, expoID string) ([]HourBucket, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT date_trunc('hour', occurred_at), COUNT(*)::bigint, COUNT(DISTINCT session_hash)::bigint
		 FROM events
		 WHERE expo_id = $1
		   AND occurred_at > now() - interval '24 hours'
		 GROUP BY 1 ORDER BY 1`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HourBucket
	for rows.Next() {
		var h HourBucket
		if err := rows.Scan(&h.Bucket, &h.Events, &h.Sessions); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

type ExhibitorStats struct {
	Events30d     int64
	Sessions30d   int64
	Views30d      int64
	Directions30d int64
}

func (r *AnalyticsRepo) ExhibitorStats(ctx context.Context, exhibitorID uuid.UUID) (ExhibitorStats, error) {
	var s ExhibitorStats
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint,
		        COUNT(DISTINCT session_hash)::bigint,
		        COUNT(*) FILTER (WHERE kind='view_storefront')::bigint,
		        COUNT(*) FILTER (WHERE kind='directions')::bigint
		 FROM events
		 WHERE exhibitor_id = $1
		   AND occurred_at > now() - interval '30 days'`, exhibitorID,
	).Scan(&s.Events30d, &s.Sessions30d, &s.Views30d, &s.Directions30d)
	return s, err
}

type DayBucket struct {
	Day      time.Time
	Events   int64
	Sessions int64
}

func (r *AnalyticsRepo) ExhibitorDaily(ctx context.Context, exhibitorID uuid.UUID) ([]DayBucket, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT date_trunc('day', occurred_at), COUNT(*)::bigint, COUNT(DISTINCT session_hash)::bigint
		 FROM events
		 WHERE exhibitor_id = $1
		   AND occurred_at > now() - interval '30 days'
		 GROUP BY 1 ORDER BY 1`, exhibitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DayBucket
	for rows.Next() {
		var d DayBucket
		if err := rows.Scan(&d.Day, &d.Events, &d.Sessions); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

type SearchTerm struct {
	Term  string
	Count int64
}

func (r *AnalyticsRepo) TopSearchTerms24h(ctx context.Context, expoID string, limit int) ([]SearchTerm, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT meta->>'q' AS term, COUNT(*)::bigint
		 FROM events
		 WHERE expo_id = $1
		   AND kind = 'search'
		   AND occurred_at > now() - interval '24 hours'
		   AND meta ? 'q'
		 GROUP BY term
		 ORDER BY 2 DESC
		 LIMIT $2`, expoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SearchTerm
	for rows.Next() {
		var t SearchTerm
		if err := rows.Scan(&t.Term, &t.Count); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
