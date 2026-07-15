package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// UnassignBoothByCode clears the exhibitor_booths row for a given booth code.
// The booth's status column is left unchanged; callers should decide whether
// to also revert to 'available'.
func (r *VenueRepo) UnassignBoothByCode(ctx context.Context, code string) error {
	_, err := r.Pool.Exec(ctx,
		`DELETE FROM exhibitor_booths eb
		 USING booths b
		 WHERE eb.booth_id = b.id AND b.code = $1`, code)
	return err
}

type VenueRepo struct{ Pool *pgxpool.Pool }

func NewVenueRepo(p *pgxpool.Pool) *VenueRepo { return &VenueRepo{Pool: p} }

// -------------------- Zones --------------------

func (r *VenueRepo) ListZones(ctx context.Context) ([]domain.Zone, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT id, name, color, display_order FROM zones ORDER BY display_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Zone
	for rows.Next() {
		var z domain.Zone
		if err := rows.Scan(&z.ID, &z.Name, &z.Color, &z.DisplayOrder); err != nil {
			return nil, err
		}
		out = append(out, z)
	}
	return out, rows.Err()
}

func (r *VenueRepo) UpsertZone(ctx context.Context, id, name, color string, order int) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO zones (id, name, color, display_order)
		 VALUES ($1,$2,$3,$4)
		 ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, color = EXCLUDED.color, display_order = EXCLUDED.display_order`,
		id, name, color, order)
	return err
}

// -------------------- Categories / Subcategories --------------------

func (r *VenueRepo) UpsertCategory(ctx context.Context, name, slug string) (domain.Category, error) {
	var c domain.Category
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO categories (name, slug) VALUES ($1,$2)
		 ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id, name, slug`, name, slug,
	).Scan(&c.ID, &c.Name, &c.Slug)
	return c, err
}

func (r *VenueRepo) ListCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.Pool.Query(ctx, `SELECT id, name, slug FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Category
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *VenueRepo) UpsertSubcategory(ctx context.Context, zoneID string, categoryID int, slug, label, keyword string) (domain.Subcategory, error) {
	var s domain.Subcategory
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO subcategories (zone_id, category_id, slug, label, keyword)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (zone_id, slug) DO UPDATE
		   SET category_id = EXCLUDED.category_id, label = EXCLUDED.label, keyword = EXCLUDED.keyword
		 RETURNING id, zone_id, category_id, slug, label, keyword`,
		zoneID, categoryID, slug, label, keyword,
	).Scan(&s.ID, &s.ZoneID, &s.CategoryID, &s.Slug, &s.Label, &s.Keyword)
	return s, err
}

func (r *VenueRepo) ListSubcategories(ctx context.Context) ([]domain.Subcategory, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT sc.id, sc.zone_id, sc.category_id, sc.slug, sc.label, sc.keyword, c.name
		 FROM subcategories sc
		 JOIN categories c ON c.id = sc.category_id
		 ORDER BY sc.zone_id, sc.label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Subcategory
	for rows.Next() {
		var s domain.Subcategory
		if err := rows.Scan(&s.ID, &s.ZoneID, &s.CategoryID, &s.Slug, &s.Label, &s.Keyword, &s.CategoryName); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// -------------------- Booths --------------------

func (r *VenueRepo) UpsertBooth(ctx context.Context, b domain.Booth) (domain.Booth, error) {
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO booths (code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		 ON CONFLICT (code) DO UPDATE SET
		   zone_id = EXCLUDED.zone_id,
		   row_num = EXCLUDED.row_num, seat_num = EXCLUDED.seat_num,
		   x0 = EXCLUDED.x0, y0 = EXCLUDED.y0,
		   x1 = EXCLUDED.x1, y1 = EXCLUDED.y1,
		   door_x = EXCLUDED.door_x, door_y = EXCLUDED.door_y
		 RETURNING id, code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y, status, created_at`,
		b.Code, b.ZoneID, b.RowNum, b.SeatNum, b.X0, b.Y0, b.X1, b.Y1, b.DoorX, b.DoorY,
	).Scan(&b.ID, &b.Code, &b.ZoneID, &b.RowNum, &b.SeatNum, &b.X0, &b.Y0, &b.X1, &b.Y1, &b.DoorX, &b.DoorY, &b.Status, &b.CreatedAt)
	return b, err
}

func (r *VenueRepo) BoothByCode(ctx context.Context, code string) (domain.Booth, error) {
	var b domain.Booth
	err := r.Pool.QueryRow(ctx,
		`SELECT id, code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y, status, created_at
		 FROM booths WHERE code = $1`, code,
	).Scan(&b.ID, &b.Code, &b.ZoneID, &b.RowNum, &b.SeatNum, &b.X0, &b.Y0, &b.X1, &b.Y1, &b.DoorX, &b.DoorY, &b.Status, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

// ListBoothsFilter drives the admin /admin/booths page.
type ListBoothsFilter struct {
	ZoneID string // "" means "any"
	Status string // "" means "any"
	Limit  int
	Offset int
}

// ListBoothsAdmin returns booths with their (possibly nil) exhibitor id,
// optionally filtered by zone/status and paginated.
func (r *VenueRepo) ListBoothsAdmin(ctx context.Context, f ListBoothsFilter) ([]domain.Booth, error) {
	zone := any(nil)
	if f.ZoneID != "" {
		zone = f.ZoneID
	}
	status := any(nil)
	if f.Status != "" {
		status = f.Status
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.Pool.Query(ctx,
		`SELECT b.id, b.code, b.zone_id, b.row_num, b.seat_num, b.x0, b.y0, b.x1, b.y1,
		        b.door_x, b.door_y, b.status, b.created_at, eb.exhibitor_id
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id
		 WHERE ($1::text IS NULL OR b.zone_id = $1)
		   AND ($2::text IS NULL OR b.status  = $2)
		 ORDER BY b.zone_id, b.row_num, b.seat_num
		 LIMIT $3 OFFSET $4`, zone, status, limit, f.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Booth
	for rows.Next() {
		var b domain.Booth
		if err := rows.Scan(&b.ID, &b.Code, &b.ZoneID, &b.RowNum, &b.SeatNum, &b.X0, &b.Y0, &b.X1, &b.Y1,
			&b.DoorX, &b.DoorY, &b.Status, &b.CreatedAt, &b.ExhibitorID); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// CountBoothsFiltered mirrors ListBoothsAdmin's filter for the pagination total.
func (r *VenueRepo) CountBoothsFiltered(ctx context.Context, f ListBoothsFilter) (int64, error) {
	zone := any(nil)
	if f.ZoneID != "" {
		zone = f.ZoneID
	}
	status := any(nil)
	if f.Status != "" {
		status = f.Status
	}
	var n int64
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint FROM booths b
		 WHERE ($1::text IS NULL OR b.zone_id = $1)
		   AND ($2::text IS NULL OR b.status  = $2)`, zone, status).Scan(&n)
	return n, err
}

// ListAvailableBooths returns booths that are 'available' and not assigned.
func (r *VenueRepo) ListAvailableBooths(ctx context.Context) ([]domain.Booth, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT b.id, b.code, b.zone_id, b.row_num, b.seat_num, b.x0, b.y0, b.x1, b.y1,
		        b.door_x, b.door_y, b.status, b.created_at
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id
		 WHERE eb.booth_id IS NULL AND b.status = 'available'
		 ORDER BY b.zone_id, b.row_num, b.seat_num`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Booth
	for rows.Next() {
		var b domain.Booth
		if err := rows.Scan(&b.ID, &b.Code, &b.ZoneID, &b.RowNum, &b.SeatNum, &b.X0, &b.Y0, &b.X1, &b.Y1,
			&b.DoorX, &b.DoorY, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

type BoothCounts struct {
	Total, Assigned, Available int64
}

func (r *VenueRepo) CountBooths(ctx context.Context) (BoothCounts, error) {
	var c BoothCounts
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint,
		        COUNT(*) FILTER (WHERE eb.booth_id IS NOT NULL)::bigint,
		        COUNT(*) FILTER (WHERE b.status = 'available' AND eb.booth_id IS NULL)::bigint
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id`,
	).Scan(&c.Total, &c.Assigned, &c.Available)
	return c, err
}

func (r *VenueRepo) SetBoothStatus(ctx context.Context, code, status string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE booths SET status = $2 WHERE code = $1`, code, status)
	return err
}

// UpdateBoothGeometry moves/resizes a booth (plan editor). The door is kept
// at the middle of the south edge, matching how the seeder places doors.
func (r *VenueRepo) UpdateBoothGeometry(ctx context.Context, code string, x0, y0, x1, y1 float64) error {
	// door_x is computed here: in simple-protocol mode ($2 + $4) reaches
	// Postgres as untyped literals and fails with "operator is not unique".
	ct, err := r.Pool.Exec(ctx,
		`UPDATE booths
		 SET x0 = $2, y0 = $3, x1 = $4, y1 = $5,
		     door_x = $6, door_y = $3
		 WHERE code = $1`, code, x0, y0, x1, y1, (x0+x1)/2)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// BoothPlanRow is a lean projection tuned for rendering the floor plan
// (thousands of dots) plus the sidebar panel — one query, no N+1.
type BoothPlanRow struct {
	Code           string
	ZoneID         string
	X0, Y0, X1, Y1 float64
	DoorX, DoorY   float64
	Status         string
	ExhibitorID    *string // string form to skip pgtype uuid round-trip in SVG
	ExhibitorName  *string
}

// ListBoothsPlan returns every booth with its exhibitor name (if any).
// Meant for the /admin/booths/plan view — a single query for the whole grid.
func (r *VenueRepo) ListBoothsPlan(ctx context.Context) ([]BoothPlanRow, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT b.code, b.zone_id, b.x0, b.y0, b.x1, b.y1, b.door_x, b.door_y, b.status,
		        eb.exhibitor_id::text, e.name
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id
		 LEFT JOIN exhibitors e ON e.id = eb.exhibitor_id
		 ORDER BY b.zone_id, b.row_num, b.seat_num`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BoothPlanRow
	for rows.Next() {
		var r BoothPlanRow
		if err := rows.Scan(&r.Code, &r.ZoneID, &r.X0, &r.Y0, &r.X1, &r.Y1,
			&r.DoorX, &r.DoorY, &r.Status, &r.ExhibitorID, &r.ExhibitorName); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// BoothWithExhibitor is the data behind the panel (right-side detail view).
type BoothWithExhibitor struct {
	domain.Booth
	ExhibitorName  *string
	ExhibitorSlug  *string
	ExhibitorEmail *string
}

func (r *VenueRepo) BoothWithExhibitorByCode(ctx context.Context, code string) (BoothWithExhibitor, error) {
	var b BoothWithExhibitor
	err := r.Pool.QueryRow(ctx,
		`SELECT b.id, b.code, b.zone_id, b.row_num, b.seat_num, b.x0, b.y0, b.x1, b.y1,
		        b.door_x, b.door_y, b.status, b.created_at, eb.exhibitor_id,
		        e.name, e.slug, u.email
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id
		 LEFT JOIN exhibitors e ON e.id = eb.exhibitor_id
		 LEFT JOIN users u ON u.id = e.user_id
		 WHERE b.code = $1`, code,
	).Scan(&b.ID, &b.Code, &b.ZoneID, &b.RowNum, &b.SeatNum, &b.X0, &b.Y0, &b.X1, &b.Y1,
		&b.DoorX, &b.DoorY, &b.Status, &b.CreatedAt, &b.ExhibitorID,
		&b.ExhibitorName, &b.ExhibitorSlug, &b.ExhibitorEmail)
	return b, err
}

// -------------------- Floor plan --------------------

// GetFloorplanSpec returns the stored spec JSON, or ErrNotFound when the
// floor plan has never been saved (callers fall back to venue.DefaultSpec).
func (r *VenueRepo) GetFloorplanSpec(ctx context.Context) ([]byte, error) {
	var raw []byte
	err := r.Pool.QueryRow(ctx, `SELECT spec FROM floorplan WHERE id = 1`).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return raw, err
}

func (r *VenueRepo) SaveFloorplanSpec(ctx context.Context, raw []byte) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO floorplan (id, spec, updated_at) VALUES (1, $1, now())
		 ON CONFLICT (id) DO UPDATE SET spec = EXCLUDED.spec, updated_at = now()`, raw)
	return err
}

// ApplyBooths reconciles the booths table with a freshly generated set, in
// one transaction. Codes are the identity: existing codes get their geometry
// refreshed (status and assignment untouched), new codes are inserted, and
// stale codes are deleted — but only when no exhibitor holds them.
func (r *VenueRepo) ApplyBooths(ctx context.Context, booths []domain.Booth) (upserted, deleted int64, err error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	batch := &pgx.Batch{}
	codes := make([]string, 0, len(booths))
	for _, b := range booths {
		codes = append(codes, b.Code)
		batch.Queue(
			`INSERT INTO booths (code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			 ON CONFLICT (code) DO UPDATE SET
			   zone_id = EXCLUDED.zone_id,
			   row_num = EXCLUDED.row_num, seat_num = EXCLUDED.seat_num,
			   x0 = EXCLUDED.x0, y0 = EXCLUDED.y0,
			   x1 = EXCLUDED.x1, y1 = EXCLUDED.y1,
			   door_x = EXCLUDED.door_x, door_y = EXCLUDED.door_y`,
			b.Code, b.ZoneID, b.RowNum, b.SeatNum, b.X0, b.Y0, b.X1, b.Y1, b.DoorX, b.DoorY)
	}
	br := tx.SendBatch(ctx, batch)
	for range booths {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return 0, 0, err
		}
	}
	if err := br.Close(); err != nil {
		return 0, 0, err
	}
	upserted = int64(len(booths))

	ct, err := tx.Exec(ctx,
		`DELETE FROM booths b
		 WHERE b.code <> ALL($1)
		   AND NOT EXISTS (SELECT 1 FROM exhibitor_booths eb WHERE eb.booth_id = b.id)`,
		codes)
	if err != nil {
		return 0, 0, err
	}
	deleted = ct.RowsAffected()

	return upserted, deleted, tx.Commit(ctx)
}

// AssignableExhibitor is a small row for the plan's assign dropdown.
type AssignableExhibitor struct {
	ID       string // uuid as text
	Name     string
	Assigned bool // true if this exhibitor already holds a different booth
}

// ListAssignableExhibitors returns approved exhibitors sorted by name, with a
// flag showing whether they're already on the map. Admins can still reassign
// (the exhibitor_booths PK is booth_id and there's a UNIQUE on exhibitor_id,
// so an UPSERT moves them).
func (r *VenueRepo) ListAssignableExhibitors(ctx context.Context) ([]AssignableExhibitor, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT e.id::text, e.name, eb.booth_id IS NOT NULL
		 FROM exhibitors e
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 WHERE e.approved_at IS NOT NULL
		 ORDER BY e.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AssignableExhibitor
	for rows.Next() {
		var a AssignableExhibitor
		if err := rows.Scan(&a.ID, &a.Name, &a.Assigned); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
