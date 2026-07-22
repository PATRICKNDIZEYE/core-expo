package db

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// Claim errors surfaced to the map's self-service claim flow.
var (
	// ErrBoothTaken means the booth is no longer available (someone else got
	// it, or an admin reserved/blocked it) between page load and claim.
	ErrBoothTaken = errors.New("booth not available")
	// ErrAlreadyHoldBooth means the exhibitor already holds (or has a pending
	// claim on) a booth; one profile may hold only one plot per expo.
	ErrAlreadyHoldBooth = errors.New("exhibitor already holds a booth")
)

// UnassignBoothByCode clears the exhibitor_booths row for a given booth code.
// The booth's status column is left unchanged; callers should decide whether
// to also revert to 'available'.
func (r *VenueRepo) UnassignBoothByCode(ctx context.Context, expoID, code string) error {
	_, err := r.Pool.Exec(ctx,
		`DELETE FROM exhibitor_booths eb
		 USING booths b
		 WHERE eb.booth_id = b.id AND b.expo_id = $1 AND b.code = $2`, expoID, code)
	return err
}

type VenueRepo struct{ Pool *pgxpool.Pool }

func NewVenueRepo(p *pgxpool.Pool) *VenueRepo { return &VenueRepo{Pool: p} }

// -------------------- Zones --------------------

func (r *VenueRepo) ListZones(ctx context.Context, expoID string) ([]domain.Zone, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT id, name, color, display_order FROM zones WHERE expo_id = $1 ORDER BY display_order, id`, expoID)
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

func (r *VenueRepo) UpsertZone(ctx context.Context, expoID, id, name, color string, order int) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO zones (expo_id, id, name, color, display_order)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (expo_id, id) DO UPDATE SET name = EXCLUDED.name, color = EXCLUDED.color, display_order = EXCLUDED.display_order`,
		expoID, id, name, color, order)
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

func (r *VenueRepo) UpsertSubcategory(ctx context.Context, expoID, zoneID string, categoryID int, slug, label, keyword string) (domain.Subcategory, error) {
	var s domain.Subcategory
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO subcategories (expo_id, zone_id, category_id, slug, label, keyword)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 ON CONFLICT (expo_id, zone_id, slug) DO UPDATE
		   SET category_id = EXCLUDED.category_id, label = EXCLUDED.label, keyword = EXCLUDED.keyword
		 RETURNING id, zone_id, category_id, slug, label, keyword`,
		expoID, zoneID, categoryID, slug, label, keyword,
	).Scan(&s.ID, &s.ZoneID, &s.CategoryID, &s.Slug, &s.Label, &s.Keyword)
	return s, err
}

func (r *VenueRepo) ListSubcategories(ctx context.Context, expoID string) ([]domain.Subcategory, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT sc.id, sc.zone_id, sc.category_id, sc.slug, sc.label, sc.keyword, c.name
		 FROM subcategories sc
		 JOIN categories c ON c.id = sc.category_id
		 WHERE sc.expo_id = $1
		 ORDER BY sc.zone_id, sc.label`, expoID)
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

func (r *VenueRepo) UpsertBooth(ctx context.Context, expoID string, b domain.Booth) (domain.Booth, error) {
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO booths (expo_id, code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		 ON CONFLICT (expo_id, code) DO UPDATE SET
		   zone_id = EXCLUDED.zone_id,
		   row_num = EXCLUDED.row_num, seat_num = EXCLUDED.seat_num,
		   x0 = EXCLUDED.x0, y0 = EXCLUDED.y0,
		   x1 = EXCLUDED.x1, y1 = EXCLUDED.y1,
		   door_x = EXCLUDED.door_x, door_y = EXCLUDED.door_y
		 RETURNING id, code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y, status, created_at`,
		expoID, b.Code, b.ZoneID, b.RowNum, b.SeatNum, b.X0, b.Y0, b.X1, b.Y1, b.DoorX, b.DoorY,
	).Scan(&b.ID, &b.Code, &b.ZoneID, &b.RowNum, &b.SeatNum, &b.X0, &b.Y0, &b.X1, &b.Y1, &b.DoorX, &b.DoorY, &b.Status, &b.CreatedAt)
	return b, err
}

func (r *VenueRepo) BoothByCode(ctx context.Context, expoID, code string) (domain.Booth, error) {
	var b domain.Booth
	err := r.Pool.QueryRow(ctx,
		`SELECT id, code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y, status, created_at
		 FROM booths WHERE expo_id = $1 AND code = $2`, expoID, code,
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
func (r *VenueRepo) ListBoothsAdmin(ctx context.Context, expoID string, f ListBoothsFilter) ([]domain.Booth, error) {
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
		 WHERE b.expo_id = $1
		   AND ($2::text IS NULL OR b.zone_id = $2)
		   AND ($3::text IS NULL OR b.status  = $3)
		 ORDER BY b.zone_id, b.row_num, b.seat_num
		 LIMIT $4 OFFSET $5`, expoID, zone, status, limit, f.Offset)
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
func (r *VenueRepo) CountBoothsFiltered(ctx context.Context, expoID string, f ListBoothsFilter) (int64, error) {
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
		 WHERE b.expo_id = $1
		   AND ($2::text IS NULL OR b.zone_id = $2)
		   AND ($3::text IS NULL OR b.status  = $3)`, expoID, zone, status).Scan(&n)
	return n, err
}

// ListAvailableBooths returns booths that are 'available' and not assigned.
func (r *VenueRepo) ListAvailableBooths(ctx context.Context, expoID string) ([]domain.Booth, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT b.id, b.code, b.zone_id, b.row_num, b.seat_num, b.x0, b.y0, b.x1, b.y1,
		        b.door_x, b.door_y, b.status, b.created_at
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id
		 WHERE b.expo_id = $1 AND eb.booth_id IS NULL AND b.status = 'available'
		 ORDER BY b.zone_id, b.row_num, b.seat_num`, expoID)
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

func (r *VenueRepo) CountBooths(ctx context.Context, expoID string) (BoothCounts, error) {
	var c BoothCounts
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint,
		        COUNT(*) FILTER (WHERE eb.booth_id IS NOT NULL)::bigint,
		        COUNT(*) FILTER (WHERE b.status = 'available' AND eb.booth_id IS NULL)::bigint
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id
		 WHERE b.expo_id = $1`, expoID,
	).Scan(&c.Total, &c.Assigned, &c.Available)
	return c, err
}

func (r *VenueRepo) SetBoothStatus(ctx context.Context, expoID, code, status string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE booths SET status = $3 WHERE expo_id = $1 AND code = $2`, expoID, code, status)
	return err
}

// BoothForExhibitor returns the code and status of the booth this exhibitor
// holds (assigned) or has claimed (reserved). found is false when they hold
// none. One profile holds at most one booth (UNIQUE(exhibitor_id)).
func (r *VenueRepo) BoothForExhibitor(ctx context.Context, exhibitorID uuid.UUID) (code, status string, found bool, err error) {
	err = r.Pool.QueryRow(ctx,
		`SELECT b.code, b.status
		   FROM exhibitor_booths eb
		   JOIN booths b ON b.id = eb.booth_id
		  WHERE eb.exhibitor_id = $1`, exhibitorID,
	).Scan(&code, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	return code, status, true, nil
}

// ClaimBooth lets an exhibitor self-reserve an available plot. It runs in one
// transaction with the booth row locked so two exhibitors can't win the same
// plot: the booth must be 'available', the exhibitor must not already hold one,
// and on success the booth becomes 'reserved' and is linked to the exhibitor
// (pending admin approval, which flips it to 'assigned').
func (r *VenueRepo) ClaimBooth(ctx context.Context, expoID, code string, exhibitorID uuid.UUID) (domain.Booth, error) {
	var b domain.Booth
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return b, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx,
		`SELECT id, code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y, status, created_at
		   FROM booths WHERE expo_id = $1 AND code = $2 FOR UPDATE`, expoID, code,
	).Scan(&b.ID, &b.Code, &b.ZoneID, &b.RowNum, &b.SeatNum, &b.X0, &b.Y0, &b.X1, &b.Y1, &b.DoorX, &b.DoorY, &b.Status, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	if err != nil {
		return b, err
	}
	if b.Status != "available" {
		return b, ErrBoothTaken
	}

	// One plot per profile.
	var dummy int
	err = tx.QueryRow(ctx, `SELECT 1 FROM exhibitor_booths WHERE exhibitor_id = $1`, exhibitorID).Scan(&dummy)
	if err == nil {
		return b, ErrAlreadyHoldBooth
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return b, err
	}

	// booth_id is the PK of exhibitor_booths, so this also guards against a
	// racing claim that slipped past the status check.
	if _, err := tx.Exec(ctx,
		`INSERT INTO exhibitor_booths (booth_id, exhibitor_id) VALUES ($1, $2)`, b.ID, exhibitorID); err != nil {
		return b, ErrBoothTaken
	}
	if _, err := tx.Exec(ctx, `UPDATE booths SET status = 'reserved' WHERE id = $1`, b.ID); err != nil {
		return b, err
	}
	if err := tx.Commit(ctx); err != nil {
		return b, err
	}
	b.Status = "reserved"
	return b, nil
}

// ReleaseClaim cancels an exhibitor's own pending claim: it clears the link and
// returns the booth to 'available', but only while still 'reserved' (an admin
// may have approved it to 'assigned' in the meantime, which the exhibitor can't
// undo). Returns ErrBoothTaken when the booth is no longer the exhibitor's to
// release.
func (r *VenueRepo) ReleaseClaim(ctx context.Context, expoID, code string, exhibitorID uuid.UUID) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var boothID int
	var status string
	var owner uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT b.id, b.status, eb.exhibitor_id
		   FROM booths b
		   JOIN exhibitor_booths eb ON eb.booth_id = b.id
		  WHERE b.expo_id = $1 AND b.code = $2 FOR UPDATE OF b`, expoID, code,
	).Scan(&boothID, &status, &owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBoothTaken
	}
	if err != nil {
		return err
	}
	if owner != exhibitorID || status != "reserved" {
		return ErrBoothTaken
	}
	if _, err := tx.Exec(ctx, `DELETE FROM exhibitor_booths WHERE booth_id = $1`, boothID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE booths SET status = 'available' WHERE id = $1`, boothID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// UpdateBoothGeometry moves/resizes a booth (plan editor). The door is kept
// at the middle of the south edge, matching how the seeder places doors.
func (r *VenueRepo) UpdateBoothGeometry(ctx context.Context, expoID, code string, x0, y0, x1, y1 float64) error {
	// door_x is computed here: in simple-protocol mode ($3 + $5) reaches
	// Postgres as untyped literals and fails with "operator is not unique".
	ct, err := r.Pool.Exec(ctx,
		`UPDATE booths
		 SET x0 = $3, y0 = $4, x1 = $5, y1 = $6,
		     door_x = $7, door_y = $4
		 WHERE expo_id = $1 AND code = $2`, expoID, code, x0, y0, x1, y1, (x0+x1)/2)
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
func (r *VenueRepo) ListBoothsPlan(ctx context.Context, expoID string) ([]BoothPlanRow, error) {
	rows, err := r.Pool.Query(ctx,
		// Only surface the exhibitor on 'assigned' booths: a 'reserved' booth is
		// a pending self-service claim, and the public map must not reveal the
		// claimant's name before an admin approves it.
		`SELECT b.code, b.zone_id, b.x0, b.y0, b.x1, b.y1, b.door_x, b.door_y, b.status,
		        eb.exhibitor_id::text, e.name
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id AND b.status = 'assigned'
		 LEFT JOIN exhibitors e ON e.id = eb.exhibitor_id
		 WHERE b.expo_id = $1
		 ORDER BY b.zone_id, b.row_num, b.seat_num`, expoID)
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

func (r *VenueRepo) BoothWithExhibitorByCode(ctx context.Context, expoID, code string) (BoothWithExhibitor, error) {
	var b BoothWithExhibitor
	err := r.Pool.QueryRow(ctx,
		`SELECT b.id, b.code, b.zone_id, b.row_num, b.seat_num, b.x0, b.y0, b.x1, b.y1,
		        b.door_x, b.door_y, b.status, b.created_at, eb.exhibitor_id,
		        e.name, e.slug, u.email
		 FROM booths b
		 LEFT JOIN exhibitor_booths eb ON eb.booth_id = b.id
		 LEFT JOIN exhibitors e ON e.id = eb.exhibitor_id
		 LEFT JOIN users u ON u.id = e.user_id
		 WHERE b.expo_id = $1 AND b.code = $2`, expoID, code,
	).Scan(&b.ID, &b.Code, &b.ZoneID, &b.RowNum, &b.SeatNum, &b.X0, &b.Y0, &b.X1, &b.Y1,
		&b.DoorX, &b.DoorY, &b.Status, &b.CreatedAt, &b.ExhibitorID,
		&b.ExhibitorName, &b.ExhibitorSlug, &b.ExhibitorEmail)
	return b, err
}

// -------------------- Floor plan --------------------

// GetFloorplanSpec returns the stored spec JSON, or ErrNotFound when the
// floor plan has never been saved for this expo.
func (r *VenueRepo) GetFloorplanSpec(ctx context.Context, expoID string) ([]byte, error) {
	var raw []byte
	err := r.Pool.QueryRow(ctx, `SELECT spec FROM floorplan WHERE expo_id = $1`, expoID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return raw, err
}

func (r *VenueRepo) SaveFloorplanSpec(ctx context.Context, expoID string, raw []byte) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO floorplan (expo_id, spec, updated_at) VALUES ($1, $2, now())
		 ON CONFLICT (expo_id) DO UPDATE SET spec = EXCLUDED.spec, updated_at = now()`, expoID, raw)
	return err
}

// ApplyBooths reconciles this expo's booths table with a freshly generated
// set, in one transaction. (expo, code) is the identity: existing codes get
// their geometry refreshed (status and assignment untouched), new codes are
// inserted, and stale codes are deleted — but only when no exhibitor holds
// them. Other expos' booths are never touched.
func (r *VenueRepo) ApplyBooths(ctx context.Context, expoID string, booths []domain.Booth) (upserted, deleted int64, err error) {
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
			`INSERT INTO booths (expo_id, code, zone_id, row_num, seat_num, x0, y0, x1, y1, door_x, door_y)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			 ON CONFLICT (expo_id, code) DO UPDATE SET
			   zone_id = EXCLUDED.zone_id,
			   row_num = EXCLUDED.row_num, seat_num = EXCLUDED.seat_num,
			   x0 = EXCLUDED.x0, y0 = EXCLUDED.y0,
			   x1 = EXCLUDED.x1, y1 = EXCLUDED.y1,
			   door_x = EXCLUDED.door_x, door_y = EXCLUDED.door_y`,
			expoID, b.Code, b.ZoneID, b.RowNum, b.SeatNum, b.X0, b.Y0, b.X1, b.Y1, b.DoorX, b.DoorY)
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
		 WHERE b.expo_id = $1
		   AND b.code <> ALL($2)
		   AND NOT EXISTS (SELECT 1 FROM exhibitor_booths eb WHERE eb.booth_id = b.id)`,
		expoID, codes)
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
	Approved bool
}

// ListAssignableExhibitors returns ALL of this expo's exhibitors (pending ones
// included — admins routinely place a stand before the listing is approved)
// sorted by name, with flags showing whether they're already on the map and
// whether they're approved. Admins can still reassign (the exhibitor_booths PK
// is booth_id and there's a UNIQUE on exhibitor_id, so an UPSERT moves them).
func (r *VenueRepo) ListAssignableExhibitors(ctx context.Context, expoID string) ([]AssignableExhibitor, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT e.id::text, e.name, eb.booth_id IS NOT NULL, e.approved_at IS NOT NULL
		 FROM exhibitors e
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 WHERE e.expo_id = $1
		 ORDER BY e.name`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AssignableExhibitor
	for rows.Next() {
		var a AssignableExhibitor
		if err := rows.Scan(&a.ID, &a.Name, &a.Assigned, &a.Approved); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
