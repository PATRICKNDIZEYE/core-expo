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
	NetworkHash []byte
	DeviceType  string
	OSFamily    string
	Browser     string
	Source      string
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
	const q = `INSERT INTO events
	           (kind, session_hash, expo_id, exhibitor_id, booth_code, category_id, meta, occurred_at,
	            network_hash, device_type, os_family, browser_family, source)
	           VALUES ($1,$2,$3,$4,$5,$6,COALESCE($7::jsonb,'{}'::jsonb),$8,$9,$10,$11,$12,$13)`
	for _, e := range rows {
		var meta []byte
		if len(e.Meta) > 0 {
			meta = e.Meta
		}
		batch.Queue(q, e.Kind, e.SessionHash, e.ExpoID, e.ExhibitorID, e.BoothCode, e.CategoryID, meta, e.OccurredAt,
			e.NetworkHash, e.DeviceType, e.OSFamily, e.Browser, e.Source)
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
	LiveSessions5m     int64
	QRVisitors24h      int64
	WidgetViews24h     int64
	WidgetClicks24h    int64
}

func (r *AnalyticsRepo) KPIs(ctx context.Context, expoID string) (KPIs, error) {
	var k KPIs
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint,
		        COUNT(DISTINCT session_hash)::bigint,
		        COUNT(*) FILTER (WHERE kind='view_storefront')::bigint,
		        COUNT(*) FILTER (WHERE kind='directions')::bigint,
		        COUNT(*) FILTER (WHERE kind='search')::bigint,
		        COUNT(DISTINCT session_hash) FILTER (WHERE occurred_at > now() - interval '5 minutes')::bigint,
		        COUNT(DISTINCT session_hash) FILTER (WHERE source LIKE 'qr-%' OR source LIKE '%-qr')::bigint,
		        COUNT(*) FILTER (WHERE kind='widget_item_view')::bigint,
		        COUNT(*) FILTER (WHERE kind='widget_click')::bigint
		 FROM events
		 WHERE expo_id = $1
		   AND occurred_at > now() - interval '24 hours'`, expoID,
	).Scan(&k.Events24h, &k.Sessions24h, &k.StorefrontViews24h, &k.Directions24h, &k.Searches24h,
		&k.LiveSessions5m, &k.QRVisitors24h, &k.WidgetViews24h, &k.WidgetClicks24h)
	return k, err
}

type DeviceRank struct {
	Device   string
	OS       string
	Sessions int64
	Events   int64
}

func (r *AnalyticsRepo) Devices24h(ctx context.Context, expoID string) ([]DeviceRank, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT device_type, os_family, COUNT(DISTINCT session_hash)::bigint, COUNT(*)::bigint
		 FROM events
		 WHERE expo_id=$1 AND occurred_at > now() - interval '24 hours'
		 GROUP BY device_type, os_family
		 ORDER BY 3 DESC, 4 DESC`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DeviceRank
	for rows.Next() {
		var row DeviceRank
		if err := rows.Scan(&row.Device, &row.OS, &row.Sessions, &row.Events); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type SourceRank struct {
	Source   string
	Sessions int64
	Events   int64
}

func (r *AnalyticsRepo) Sources24h(ctx context.Context, expoID string) ([]SourceRank, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT source, COUNT(DISTINCT session_hash)::bigint, COUNT(*)::bigint
		 FROM events
		 WHERE expo_id=$1 AND occurred_at > now() - interval '24 hours'
		 GROUP BY source
		 ORDER BY 2 DESC, 3 DESC`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceRank
	for rows.Next() {
		var row SourceRank
		if err := rows.Scan(&row.Source, &row.Sessions, &row.Events); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type ActionRank struct {
	Action   string
	Sessions int64
}

func (r *AnalyticsRepo) FirstActions24h(ctx context.Context, expoID string) ([]ActionRank, error) {
	rows, err := r.Pool.Query(ctx,
		`WITH first_actions AS (
		   SELECT DISTINCT ON (session_hash) session_hash, kind
		   FROM events
		   WHERE expo_id=$1
		     AND occurred_at > now() - interval '24 hours'
		     AND kind NOT IN ('visit','view_map','enter_expo','widget_impression')
		   ORDER BY session_hash, occurred_at
		 )
		 SELECT kind, COUNT(*)::bigint
		 FROM first_actions
		 GROUP BY kind
		 ORDER BY 2 DESC, 1`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActionRank
	for rows.Next() {
		var row ActionRank
		if err := rows.Scan(&row.Action, &row.Sessions); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type WidgetRank struct {
	ItemID    string
	Title     string
	Views     int64
	Uniques   int64
	Clicks    int64
	Engaged   int64
	AvgDwellS int64
}

func (r *AnalyticsRepo) WidgetPerformance24h(ctx context.Context, expoID string, limit int) ([]WidgetRank, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT COALESCE(meta->>'id','intro') AS item_id,
		        COALESCE(MAX(meta->>'title'),'') AS title,
		        COUNT(*) FILTER (WHERE kind='widget_item_view')::bigint,
		        COUNT(DISTINCT session_hash) FILTER (WHERE kind='widget_item_view')::bigint,
		        COUNT(*) FILTER (WHERE kind='widget_click')::bigint,
		        COUNT(*) FILTER (WHERE kind='widget_item_engage')::bigint,
		        COALESCE(ROUND(AVG(CASE
		          WHEN kind='widget_item_engage' AND meta->>'dwellMs' ~ '^[0-9]+$'
		          THEN ((meta->>'dwellMs')::numeric)/1000 END)),0)::bigint
		 FROM events
		 WHERE expo_id=$1
		   AND occurred_at > now() - interval '24 hours'
		   AND kind IN ('widget_item_view','widget_item_engage','widget_click')
		 GROUP BY item_id
		 ORDER BY 3 DESC, 5 DESC
		 LIMIT $2`, expoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WidgetRank
	for rows.Next() {
		var row WidgetRank
		if err := rows.Scan(&row.ItemID, &row.Title, &row.Views, &row.Uniques, &row.Clicks, &row.Engaged, &row.AvgDwellS); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type RecentVisitor struct {
	VisitorID   string
	NetworkID   string
	Device      string
	OS          string
	Browser     string
	Source      string
	FirstAction string
	LastAction  string
	Events      int64
	LastSeen    time.Time
	Live        bool
}

func (r *AnalyticsRepo) RecentVisitors(ctx context.Context, expoID string, limit int) ([]RecentVisitor, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT UPPER(encode(substring(session_hash from 1 for 4),'hex')) AS visitor_id,
		        COALESCE(UPPER(encode(substring(network_hash from 1 for 3),'hex')),'—') AS network_id,
		        MAX(device_type), MAX(os_family), MAX(browser_family), MAX(source),
		        (array_agg(kind ORDER BY occurred_at))[1],
		        (array_agg(kind ORDER BY occurred_at DESC))[1],
		        COUNT(*)::bigint, MAX(occurred_at),
		        MAX(occurred_at) > now() - interval '5 minutes'
		 FROM events
		 WHERE expo_id=$1 AND occurred_at > now() - interval '24 hours'
		 GROUP BY session_hash, network_hash
		 ORDER BY MAX(occurred_at) DESC
		 LIMIT $2`, expoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RecentVisitor
	for rows.Next() {
		var row RecentVisitor
		if err := rows.Scan(&row.VisitorID, &row.NetworkID, &row.Device, &row.OS, &row.Browser, &row.Source,
			&row.FirstAction, &row.LastAction, &row.Events, &row.LastSeen, &row.Live); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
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
