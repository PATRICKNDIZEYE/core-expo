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

type ExhibitorRepo struct{ Pool *pgxpool.Pool }

func NewExhibitorRepo(p *pgxpool.Pool) *ExhibitorRepo { return &ExhibitorRepo{Pool: p} }

const exhibitorCols = `e.id, e.user_id, e.expo_id, e.name, e.slug, e.yoinfo_business_number, e.contact_role, e.subcategory_id, e.tagline, e.description,
	e.logo_url, e.phone, e.hours, e.location, e.website,
	e.instagram, e.facebook, e.x, e.tiktok, e.whatsapp,
	e.approved_at, e.submitted_at, e.created_at, e.updated_at`

func scanExhibitor(row pgx.Row, e *domain.Exhibitor) error {
	return row.Scan(
		&e.ID, &e.UserID, &e.ExpoID, &e.Name, &e.Slug, &e.YoInfoBusinessNumber, &e.ContactRole, &e.SubcategoryID, &e.Tagline, &e.Description,
		&e.LogoURL, &e.Phone, &e.Hours, &e.Location, &e.Website,
		&e.Instagram, &e.Facebook, &e.X, &e.TikTok, &e.WhatsApp,
		&e.ApprovedAt, &e.SubmittedAt, &e.CreatedAt, &e.UpdatedAt,
	)
}

func (r *ExhibitorRepo) Create(ctx context.Context, expoID string, userID uuid.UUID, name, slug, contactRole string, businessNumber *int) (domain.Exhibitor, error) {
	var e domain.Exhibitor
	err := scanExhibitor(r.Pool.QueryRow(ctx,
		`WITH card AS (
			INSERT INTO yoinfo_business_cards (number, merchant_name)
			SELECT $6, $3 WHERE $6 IS NOT NULL
			ON CONFLICT (number) DO UPDATE SET merchant_name = CASE
				WHEN yoinfo_business_cards.merchant_name = '' THEN EXCLUDED.merchant_name
				ELSE yoinfo_business_cards.merchant_name END
		)
		 INSERT INTO exhibitors AS e (expo_id, user_id, name, slug, contact_role, yoinfo_business_number) VALUES ($1,$2,$3,$4,$5,$6)
		 RETURNING `+exhibitorCols, expoID, userID, name, slug, contactRole, businessNumber), &e)
	return e, err
}

func (r *ExhibitorRepo) BusinessNumberInUse(ctx context.Context, number int) (bool, error) {
	var used bool
	err := r.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM exhibitors WHERE yoinfo_business_number = $1)`, number).Scan(&used)
	return used, err
}

// ByUserAndExpo returns the user's profile at one specific expo.
func (r *ExhibitorRepo) ByUserAndExpo(ctx context.Context, userID uuid.UUID, expoID string) (domain.Exhibitor, error) {
	var e domain.Exhibitor
	err := scanExhibitor(r.Pool.QueryRow(ctx,
		`SELECT `+exhibitorCols+` FROM exhibitors e WHERE e.user_id = $1 AND e.expo_id = $2`, userID, expoID), &e)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, ErrNotFound
	}
	return e, err
}

// ListByUser returns every profile the user holds (one per expo, in expo
// display order) — drives the expo switcher in /my.
func (r *ExhibitorRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Exhibitor, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT `+exhibitorCols+`
		 FROM exhibitors e
		 JOIN expos x ON x.id = e.expo_id
		 WHERE e.user_id = $1
		 ORDER BY x.display_order, x.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Exhibitor
	for rows.Next() {
		var e domain.Exhibitor
		if err := scanExhibitor(rows, &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *ExhibitorRepo) ByID(ctx context.Context, id uuid.UUID) (domain.Exhibitor, error) {
	var e domain.Exhibitor
	err := scanExhibitor(r.Pool.QueryRow(ctx,
		`SELECT `+exhibitorCols+` FROM exhibitors e WHERE e.id = $1`, id), &e)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, ErrNotFound
	}
	return e, err
}

// DeleteAdmin permanently removes one exhibitor profile and releases any stand
// assigned to it. If that was the account's final Expo profile, the now-orphaned
// exhibitor login is removed in the same transaction.
func (r *ExhibitorRepo) DeleteAdmin(ctx context.Context, id, userID uuid.UUID) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // no-op after Commit

	if _, err := tx.Exec(ctx,
		`UPDATE booths b
		 SET status = 'available'
		 FROM exhibitor_booths eb
		 WHERE eb.exhibitor_id = $1 AND b.id = eb.booth_id`,
		id,
	); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM exhibitors WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM users u
		 WHERE u.id = $1
		   AND u.role = $2
		   AND NOT EXISTS (SELECT 1 FROM exhibitors e WHERE e.user_id = u.id)`,
		userID, domain.RoleExhibitor,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// PublicByBoothCode returns a joined view for the storefront page (approved only).
func (r *ExhibitorRepo) PublicByBoothCode(ctx context.Context, expoID, code string) (domain.PublicExhibitor, error) {
	var pe domain.PublicExhibitor
	err := r.Pool.QueryRow(ctx,
		`SELECT `+exhibitorCols+`,
		        b.code, b.zone_id,
		        COALESCE(sc.label,'') AS sublabel,
		        COALESCE(c.name,'') AS catname,
		        COALESCE(c.id,0)   AS catid
		 FROM exhibitors e
		 JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 JOIN booths b ON b.id = eb.booth_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories c ON c.id = sc.category_id
		 WHERE b.expo_id = $1 AND b.code = $2 AND e.approved_at IS NOT NULL`, expoID, code,
	).Scan(
		&pe.ID, &pe.UserID, &pe.ExpoID, &pe.Name, &pe.Slug, &pe.YoInfoBusinessNumber, &pe.ContactRole, &pe.SubcategoryID, &pe.Tagline, &pe.Description,
		&pe.LogoURL, &pe.Phone, &pe.Hours, &pe.Location, &pe.Website,
		&pe.Instagram, &pe.Facebook, &pe.X, &pe.TikTok, &pe.WhatsApp,
		&pe.ApprovedAt, &pe.SubmittedAt, &pe.CreatedAt, &pe.UpdatedAt,
		&pe.BoothCode, &pe.ZoneID, &pe.SubcategoryLabel, &pe.CategoryName, &pe.CategoryID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return pe, ErrNotFound
	}
	return pe, err
}

// PublicBySlug is the storefront lookup for approved exhibitors that may not
// have a booth yet (booth fields come back empty).
func (r *ExhibitorRepo) PublicBySlug(ctx context.Context, expoID, slug string) (domain.PublicExhibitor, error) {
	var pe domain.PublicExhibitor
	err := r.Pool.QueryRow(ctx,
		`SELECT `+exhibitorCols+`,
		        COALESCE(b.code,'')    AS code,
		        COALESCE(b.zone_id,'') AS zone_id,
		        COALESCE(sc.label,'') AS sublabel,
		        COALESCE(c.name,'') AS catname,
		        COALESCE(c.id,0)   AS catid
		 FROM exhibitors e
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories c ON c.id = sc.category_id
		 WHERE e.expo_id = $1 AND e.slug = $2 AND e.approved_at IS NOT NULL`, expoID, slug,
	).Scan(
		&pe.ID, &pe.UserID, &pe.ExpoID, &pe.Name, &pe.Slug, &pe.YoInfoBusinessNumber, &pe.ContactRole, &pe.SubcategoryID, &pe.Tagline, &pe.Description,
		&pe.LogoURL, &pe.Phone, &pe.Hours, &pe.Location, &pe.Website,
		&pe.Instagram, &pe.Facebook, &pe.X, &pe.TikTok, &pe.WhatsApp,
		&pe.ApprovedAt, &pe.SubmittedAt, &pe.CreatedAt, &pe.UpdatedAt,
		&pe.BoothCode, &pe.ZoneID, &pe.SubcategoryLabel, &pe.CategoryName, &pe.CategoryID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return pe, ErrNotFound
	}
	return pe, err
}

// CardRow is the digital business card shape: the public profile plus the
// login email and the expo's display name for the card footer.
type CardRow struct {
	domain.PublicExhibitor
	Email         string
	ContactName   string
	ExpoShortName string
}

// CardBySlug resolves a slug with no expo scope — cards live at the root of
// the shared domain. Slugs are only unique per expo, and a company exhibiting
// at two fairs gets the same slug at both, so prefer the most recently
// updated approved profile: same company, freshest contact details.
func (r *ExhibitorRepo) CardBySlug(ctx context.Context, slug string) (CardRow, error) {
	var c CardRow
	err := r.Pool.QueryRow(ctx,
		`SELECT `+exhibitorCols+`,
		        COALESCE(b.code,'')    AS code,
		        COALESCE(b.zone_id,'') AS zone_id,
		        COALESCE(sc.label,'') AS sublabel,
		        COALESCE(c.name,'') AS catname,
		        COALESCE(c.id,0)   AS catid,
		        COALESCE(u.email,''),
		        u.display_name,
		        x.short_name
		 FROM exhibitors e
		 JOIN users u ON u.id = e.user_id
		 JOIN expos x ON x.id = e.expo_id
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories c ON c.id = sc.category_id
		 LEFT JOIN exhibitor_slug_aliases esa ON esa.exhibitor_id = e.id AND esa.slug = $1
		 WHERE (e.slug = $1 OR esa.slug IS NOT NULL) AND e.approved_at IS NOT NULL
		 ORDER BY (e.slug = $1) DESC, e.updated_at DESC
		 LIMIT 1`, slug,
	).Scan(
		&c.ID, &c.UserID, &c.ExpoID, &c.Name, &c.Slug, &c.YoInfoBusinessNumber, &c.ContactRole, &c.SubcategoryID, &c.Tagline, &c.Description,
		&c.LogoURL, &c.Phone, &c.Hours, &c.Location, &c.Website,
		&c.Instagram, &c.Facebook, &c.X, &c.TikTok, &c.WhatsApp,
		&c.ApprovedAt, &c.SubmittedAt, &c.CreatedAt, &c.UpdatedAt,
		&c.BoothCode, &c.ZoneID, &c.SubcategoryLabel, &c.CategoryName, &c.CategoryID,
		&c.Email, &c.ContactName, &c.ExpoShortName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

func (r *ExhibitorRepo) CardByBusinessNumber(ctx context.Context, number int) (CardRow, error) {
	var c CardRow
	err := r.Pool.QueryRow(ctx,
		`SELECT `+exhibitorCols+`,
		        COALESCE(b.code,''), COALESCE(b.zone_id,''), COALESCE(sc.label,''),
		        COALESCE(cat.name,''), COALESCE(cat.id,0), COALESCE(u.email,''),
		        u.display_name, x.short_name
		 FROM exhibitors e
		 JOIN users u ON u.id = e.user_id
		 JOIN expos x ON x.id = e.expo_id
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories cat ON cat.id = sc.category_id
		 WHERE e.yoinfo_business_number = $1 AND e.approved_at IS NOT NULL
		 LIMIT 1`, number,
	).Scan(
		&c.ID, &c.UserID, &c.ExpoID, &c.Name, &c.Slug, &c.YoInfoBusinessNumber, &c.ContactRole, &c.SubcategoryID, &c.Tagline, &c.Description,
		&c.LogoURL, &c.Phone, &c.Hours, &c.Location, &c.Website,
		&c.Instagram, &c.Facebook, &c.X, &c.TikTok, &c.WhatsApp,
		&c.ApprovedAt, &c.SubmittedAt, &c.CreatedAt, &c.UpdatedAt,
		&c.BoothCode, &c.ZoneID, &c.SubcategoryLabel, &c.CategoryName, &c.CategoryID,
		&c.Email, &c.ContactName, &c.ExpoShortName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

// ProfileUpdate carries every editable field of the business profile.
type ProfileUpdate struct {
	Name, Slug, ContactRole, Tagline, Description, Phone, Hours, Location, Website, LogoURL string
	Instagram, Facebook, X, TikTok, WhatsApp                                                string
	SubcategoryID                                                                           *int
}

func (r *ExhibitorRepo) UpdateProfile(ctx context.Context, id uuid.UUID, p ProfileUpdate) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var oldSlug string
	if err := tx.QueryRow(ctx, `SELECT slug FROM exhibitors WHERE id = $1 FOR UPDATE`, id).Scan(&oldSlug); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if p.Slug == "" {
		p.Slug = oldSlug
	}

	if p.Slug != oldSlug {
		// Serialize edits of the same public card URL, then check both current
		// slugs and historical aliases before claiming it.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, p.Slug); err != nil {
			return err
		}
		var taken bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (
			   SELECT 1 FROM exhibitors WHERE slug = $1 AND id <> $2
			   UNION ALL
			   SELECT 1 FROM exhibitor_slug_aliases WHERE slug = $1 AND exhibitor_id <> $2
			)`, p.Slug, id).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return ErrConflict
		}
		// A business may switch back to one of its own previous links.
		if _, err := tx.Exec(ctx, `DELETE FROM exhibitor_slug_aliases WHERE slug = $1 AND exhibitor_id = $2`, p.Slug, id); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx,
		`UPDATE exhibitors SET name=$2, slug=$3, contact_role=$4, tagline=$5, description=$6, phone=$7, hours=$8,
		     location=$9, website=$10, logo_url=$11, subcategory_id=$12,
		     instagram=$13, facebook=$14, x=$15, tiktok=$16, whatsapp=$17,
		     updated_at = now()
		 WHERE id = $1`,
		id, p.Name, p.Slug, p.ContactRole, p.Tagline, p.Description, p.Phone, p.Hours, p.Location, p.Website, p.LogoURL, p.SubcategoryID,
		p.Instagram, p.Facebook, p.X, p.TikTok, p.WhatsApp); err != nil {
		return err
	}

	if p.Slug != oldSlug {
		if _, err := tx.Exec(ctx,
			`INSERT INTO exhibitor_slug_aliases (slug, exhibitor_id) VALUES ($1, $2)
			 ON CONFLICT (slug) DO NOTHING`, oldSlug, id); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *ExhibitorRepo) Approve(ctx context.Context, id uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `UPDATE exhibitors SET approved_at = now(), updated_at = now() WHERE id = $1`, id)
	return err
}

func (r *ExhibitorRepo) Revoke(ctx context.Context, id uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `UPDATE exhibitors SET approved_at = NULL, updated_at = now() WHERE id = $1`, id)
	return err
}

func (r *ExhibitorRepo) AssignBooth(ctx context.Context, exhibitorID uuid.UUID, boothID int) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO exhibitor_booths (booth_id, exhibitor_id) VALUES ($1,$2)
		 ON CONFLICT (exhibitor_id) DO UPDATE SET booth_id = EXCLUDED.booth_id, assigned_at = now()`,
		boothID, exhibitorID)
	return err
}

// ClaimAvailableBooth atomically connects a newly registered exhibitor to the
// physical stand they already occupy. It never reserves or sells a stand; it
// only succeeds while that stand is still unassigned in this expo.
func (r *ExhibitorRepo) ClaimAvailableBooth(ctx context.Context, exhibitorID uuid.UUID, expoID, code string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var boothID int
	err = tx.QueryRow(ctx, `
		SELECT b.id
		FROM booths b
		WHERE b.expo_id=$1 AND lower(b.code)=lower($2)
		  AND b.status='available'
		  AND NOT EXISTS (
		    SELECT 1 FROM exhibitor_booths eb WHERE eb.booth_id=b.id
		  )
		FOR UPDATE`, expoID, code).Scan(&boothID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO exhibitor_booths (booth_id, exhibitor_id)
		VALUES ($1,$2)`, boothID, exhibitorID); err != nil {
		return ErrConflict
	}
	return tx.Commit(ctx)
}

func (r *ExhibitorRepo) UnassignBooth(ctx context.Context, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM exhibitor_booths WHERE exhibitor_id = $1`, exhibitorID)
	return err
}

// ListPublicFilter drives the /stands page.
type ListPublicFilter struct {
	Query      string
	CategoryID int // 0 means "any"
	Limit      int
	Offset     int
}

func (r *ExhibitorRepo) ListPublic(ctx context.Context, expoID string, f ListPublicFilter) ([]domain.PublicExhibitor, error) {
	q := any(nil)
	if f.Query != "" {
		q = f.Query
	}
	cat := any(nil)
	if f.CategoryID > 0 {
		cat = f.CategoryID
	}
	rows, err := r.Pool.Query(ctx,
		`SELECT `+exhibitorCols+`,
		        COALESCE(b.code,'')    AS code,
		        COALESCE(b.zone_id,'') AS zone_id,
		        COALESCE(sc.label,'') AS sublabel,
		        COALESCE(c.name,'')   AS catname,
		        COALESCE(c.id,0)      AS catid
		 FROM exhibitors e
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories c ON c.id = sc.category_id
		 WHERE e.expo_id = $1 AND e.approved_at IS NOT NULL
		   AND ($2::int  IS NULL OR c.id = $2)
		   AND ($3::text IS NULL OR
		        e.name ILIKE '%' || $3 || '%' OR
		        b.code ILIKE '%' || $3 || '%' OR
		        sc.label ILIKE '%' || $3 || '%')
		 ORDER BY (b.code IS NULL), e.name
		 LIMIT $4 OFFSET $5`, expoID, cat, q, f.Limit, f.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PublicExhibitor
	for rows.Next() {
		var pe domain.PublicExhibitor
		if err := rows.Scan(
			&pe.ID, &pe.UserID, &pe.ExpoID, &pe.Name, &pe.Slug, &pe.YoInfoBusinessNumber, &pe.ContactRole, &pe.SubcategoryID, &pe.Tagline, &pe.Description,
			&pe.LogoURL, &pe.Phone, &pe.Hours, &pe.Location, &pe.Website,
			&pe.Instagram, &pe.Facebook, &pe.X, &pe.TikTok, &pe.WhatsApp,
			&pe.ApprovedAt, &pe.SubmittedAt, &pe.CreatedAt, &pe.UpdatedAt,
			&pe.BoothCode, &pe.ZoneID, &pe.SubcategoryLabel, &pe.CategoryName, &pe.CategoryID,
		); err != nil {
			return nil, err
		}
		out = append(out, pe)
	}
	return out, rows.Err()
}

func (r *ExhibitorRepo) CountPublic(ctx context.Context, expoID string, f ListPublicFilter) (int64, error) {
	q := any(nil)
	if f.Query != "" {
		q = f.Query
	}
	cat := any(nil)
	if f.CategoryID > 0 {
		cat = f.CategoryID
	}
	var n int64
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint
		 FROM exhibitors e
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories c ON c.id = sc.category_id
		 WHERE e.expo_id = $1 AND e.approved_at IS NOT NULL
		   AND ($2::int  IS NULL OR c.id = $2)
		   AND ($3::text IS NULL OR
		        e.name ILIKE '%' || $3 || '%' OR
		        b.code ILIKE '%' || $3 || '%' OR
		        sc.label ILIKE '%' || $3 || '%')`, expoID, cat, q).Scan(&n)
	return n, err
}

// ---- Admin: list every exhibitor (pending + approved) ----

// AdminListRow is a lean projection for the admin listing.
type AdminListRow struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Slug        string
	Approved    bool
	SubmittedAt string
	Email       string
	DisplayName string
	ContactRole string
	BoothCode   *string
}

// AdminOne fetches the same projection ListAdmin returns, but for one row.
// Used by HTMX row swaps after approve/revoke/assign.
func (r *ExhibitorRepo) AdminOne(ctx context.Context, id uuid.UUID) (AdminListRow, error) {
	var row AdminListRow
	err := r.Pool.QueryRow(ctx,
		`SELECT e.id, e.user_id, e.name, e.slug,
		        e.approved_at IS NOT NULL AS approved,
		        to_char(e.submitted_at, 'YYYY-MM-DD HH24:MI') AS submitted,
		        COALESCE(u.email, ''), u.display_name, e.contact_role,
		        b.code
		 FROM exhibitors e
		 JOIN users u ON u.id = e.user_id
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 WHERE e.id = $1`, id,
	).Scan(&row.ID, &row.UserID, &row.Name, &row.Slug, &row.Approved, &row.SubmittedAt, &row.Email, &row.DisplayName, &row.ContactRole, &row.BoothCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, ErrNotFound
	}
	return row, err
}

type AdminListFilter struct {
	Query  string
	Status string // all, approved, pending
	Booth  string // all, assigned, unassigned
	Limit  int
	Offset int
}

func (r *ExhibitorRepo) ListAdmin(ctx context.Context, expoID string, f AdminListFilter) ([]AdminListRow, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT e.id, e.user_id, e.name, e.slug,
		        e.approved_at IS NOT NULL AS approved,
		        to_char(e.submitted_at, 'YYYY-MM-DD HH24:MI') AS submitted,
		        COALESCE(u.email, ''), u.display_name, e.contact_role,
		        b.code
		 FROM exhibitors e
		 JOIN users u ON u.id = e.user_id
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 WHERE e.expo_id = $1
		   AND ($2::text = '' OR e.name ILIKE '%' || $2 || '%' OR e.slug ILIKE '%' || $2 || '%'
		        OR COALESCE(u.email,'') ILIKE '%' || $2 || '%' OR u.display_name ILIKE '%' || $2 || '%'
		        OR e.phone ILIKE '%' || $2 || '%' OR COALESCE(b.code,'') ILIKE '%' || $2 || '%'
		        OR COALESCE(e.yoinfo_business_number::text,'') ILIKE '%' || $2 || '%')
		   AND ($3::text = 'all' OR ($3 = 'approved' AND e.approved_at IS NOT NULL) OR ($3 = 'pending' AND e.approved_at IS NULL))
		   AND ($4::text = 'all' OR ($4 = 'assigned' AND b.id IS NOT NULL) OR ($4 = 'unassigned' AND b.id IS NULL))
		 ORDER BY (e.approved_at IS NULL) DESC, e.submitted_at DESC
		 LIMIT $5 OFFSET $6`, expoID, f.Query, f.Status, f.Booth, f.Limit, f.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminListRow
	for rows.Next() {
		var r AdminListRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.Name, &r.Slug, &r.Approved, &r.SubmittedAt, &r.Email, &r.DisplayName, &r.ContactRole, &r.BoothCode); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (r *ExhibitorRepo) CountAdmin(ctx context.Context, expoID string, f AdminListFilter) (int64, error) {
	var total int64
	err := r.Pool.QueryRow(ctx, `
		SELECT COUNT(*)::bigint
		FROM exhibitors e
		JOIN users u ON u.id = e.user_id
		LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		LEFT JOIN booths b ON b.id = eb.booth_id
		WHERE e.expo_id = $1
		  AND ($2::text = '' OR e.name ILIKE '%' || $2 || '%' OR e.slug ILIKE '%' || $2 || '%'
		       OR COALESCE(u.email,'') ILIKE '%' || $2 || '%' OR u.display_name ILIKE '%' || $2 || '%'
		       OR e.phone ILIKE '%' || $2 || '%' OR COALESCE(b.code,'') ILIKE '%' || $2 || '%'
		       OR COALESCE(e.yoinfo_business_number::text,'') ILIKE '%' || $2 || '%')
		  AND ($3::text = 'all' OR ($3 = 'approved' AND e.approved_at IS NOT NULL) OR ($3 = 'pending' AND e.approved_at IS NULL))
		  AND ($4::text = 'all' OR ($4 = 'assigned' AND b.id IS NOT NULL) OR ($4 = 'unassigned' AND b.id IS NULL))`,
		expoID, f.Query, f.Status, f.Booth).Scan(&total)
	return total, err
}

type ExhibitorCounts struct {
	Total, Approved, Pending int64
}

func (r *ExhibitorRepo) Counts(ctx context.Context, expoID string) (ExhibitorCounts, error) {
	var c ExhibitorCounts
	err := r.Pool.QueryRow(ctx,
		`SELECT COUNT(*)::bigint,
		        COUNT(*) FILTER (WHERE approved_at IS NOT NULL)::bigint,
		        COUNT(*) FILTER (WHERE approved_at IS NULL)::bigint
		 FROM exhibitors WHERE expo_id = $1`, expoID).Scan(&c.Total, &c.Approved, &c.Pending)
	return c, err
}

// ---- Products / Offers / Images ----

// ListProducts returns the exhibitor's products with their images and
// variants attached (two batch queries, no N+1).
func (r *ExhibitorRepo) ListProducts(ctx context.Context, exhibitorID uuid.UUID) ([]domain.Product, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT id, exhibitor_id, name, description, price_cents, currency, sort_order, created_at
		 FROM products WHERE exhibitor_id = $1 ORDER BY sort_order, id`, exhibitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Product
	idx := map[int]int{}
	var ids []int
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.ExhibitorID, &p.Name, &p.Description, &p.PriceCents, &p.Currency, &p.SortOrder, &p.CreatedAt); err != nil {
			return nil, err
		}
		idx[p.ID] = len(out)
		ids = append(ids, p.ID)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}

	imgRows, err := r.Pool.Query(ctx,
		`SELECT id, product_id, url, sort_order FROM product_images
		 WHERE product_id = ANY($1) ORDER BY sort_order, id`, ids)
	if err != nil {
		return nil, err
	}
	defer imgRows.Close()
	for imgRows.Next() {
		var im domain.ProductImage
		if err := imgRows.Scan(&im.ID, &im.ProductID, &im.URL, &im.SortOrder); err != nil {
			return nil, err
		}
		if i, ok := idx[im.ProductID]; ok {
			out[i].Images = append(out[i].Images, im)
		}
	}
	if err := imgRows.Err(); err != nil {
		return nil, err
	}

	varRows, err := r.Pool.Query(ctx,
		`SELECT id, product_id, label, price_cents, sort_order FROM product_variants
		 WHERE product_id = ANY($1) ORDER BY sort_order, id`, ids)
	if err != nil {
		return nil, err
	}
	defer varRows.Close()
	for varRows.Next() {
		var v domain.ProductVariant
		if err := varRows.Scan(&v.ID, &v.ProductID, &v.Label, &v.PriceCents, &v.SortOrder); err != nil {
			return nil, err
		}
		if i, ok := idx[v.ProductID]; ok {
			out[i].Variants = append(out[i].Variants, v)
		}
	}
	return out, varRows.Err()
}

func (r *ExhibitorRepo) CreateProduct(ctx context.Context, p domain.Product) (domain.Product, error) {
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO products (exhibitor_id, name, description, price_cents, currency, sort_order)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 RETURNING id, exhibitor_id, name, description, price_cents, currency, sort_order, created_at`,
		p.ExhibitorID, p.Name, p.Description, p.PriceCents, p.Currency, p.SortOrder,
	).Scan(&p.ID, &p.ExhibitorID, &p.Name, &p.Description, &p.PriceCents, &p.Currency, &p.SortOrder, &p.CreatedAt)
	return p, err
}

func (r *ExhibitorRepo) UpdateProduct(ctx context.Context, p domain.Product) error {
	_, err := r.Pool.Exec(ctx,
		`UPDATE products SET name = $1, description = $2, price_cents = $3, currency = $4
		 WHERE id = $5 AND exhibitor_id = $6`,
		p.Name, p.Description, p.PriceCents, p.Currency, p.ID, p.ExhibitorID)
	return err
}

// AddProductImages appends images to a product the exhibitor owns.
func (r *ExhibitorRepo) AddProductImages(ctx context.Context, productID int, exhibitorID uuid.UUID, urls []string) error {
	for i, u := range urls {
		_, err := r.Pool.Exec(ctx,
			`INSERT INTO product_images (product_id, url, sort_order)
			 SELECT p.id, $1, COALESCE((SELECT MAX(sort_order) FROM product_images WHERE product_id = p.id), -1) + 1 + $2
			 FROM products p WHERE p.id = $3 AND p.exhibitor_id = $4`,
			u, i, productID, exhibitorID)
		if err != nil {
			return err
		}
	}
	return nil
}

// DeleteProductImages removes the given image IDs, constrained to the
// exhibitor's own products.
func (r *ExhibitorRepo) DeleteProductImages(ctx context.Context, exhibitorID uuid.UUID, imageIDs []int) error {
	if len(imageIDs) == 0 {
		return nil
	}
	_, err := r.Pool.Exec(ctx,
		`DELETE FROM product_images pi USING products p
		 WHERE pi.product_id = p.id AND p.exhibitor_id = $1 AND pi.id = ANY($2)`,
		exhibitorID, imageIDs)
	return err
}

// ReplaceVariants swaps the full variant list of a product the exhibitor owns.
func (r *ExhibitorRepo) ReplaceVariants(ctx context.Context, productID int, exhibitorID uuid.UUID, variants []domain.ProductVariant) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var owned bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM products WHERE id = $1 AND exhibitor_id = $2)`,
		productID, exhibitorID).Scan(&owned); err != nil {
		return err
	}
	if !owned {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM product_variants WHERE product_id = $1`, productID); err != nil {
		return err
	}
	for i, v := range variants {
		if _, err := tx.Exec(ctx,
			`INSERT INTO product_variants (product_id, label, price_cents, sort_order) VALUES ($1,$2,$3,$4)`,
			productID, v.Label, v.PriceCents, i); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *ExhibitorRepo) DeleteProduct(ctx context.Context, id int, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM products WHERE id = $1 AND exhibitor_id = $2`, id, exhibitorID)
	return err
}

func (r *ExhibitorRepo) ListOffers(ctx context.Context, exhibitorID uuid.UUID) ([]domain.Offer, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT id, exhibitor_id, body, details, image_url, badge, accent, valid_until, hidden_at, sort_order, created_at
		 FROM offers WHERE exhibitor_id = $1 ORDER BY sort_order, id`, exhibitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Offer
	for rows.Next() {
		var o domain.Offer
		if err := rows.Scan(&o.ID, &o.ExhibitorID, &o.Body, &o.Details, &o.ImageURL, &o.Badge, &o.Accent, &o.ValidUntil, &o.HiddenAt, &o.SortOrder, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *ExhibitorRepo) GetOffer(ctx context.Context, id int, exhibitorID uuid.UUID) (domain.Offer, error) {
	var o domain.Offer
	err := r.Pool.QueryRow(ctx,
		`SELECT id, exhibitor_id, body, details, image_url, badge, accent, valid_until, hidden_at, sort_order, created_at
		 FROM offers WHERE id = $1 AND exhibitor_id = $2`, id, exhibitorID,
	).Scan(&o.ID, &o.ExhibitorID, &o.Body, &o.Details, &o.ImageURL, &o.Badge, &o.Accent, &o.ValidUntil, &o.HiddenAt, &o.SortOrder, &o.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

// OfferInput carries the exhibitor-editable fields of an offer.
type OfferInput struct {
	Body       string
	Details    string
	ImageURL   string
	Badge      string
	Accent     string
	ValidUntil *time.Time
	SortOrder  int
}

func (r *ExhibitorRepo) CreateOffer(ctx context.Context, exhibitorID uuid.UUID, in OfferInput) (domain.Offer, error) {
	var o domain.Offer
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO offers (exhibitor_id, body, details, image_url, badge, accent, valid_until, sort_order)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		 RETURNING id, exhibitor_id, body, details, image_url, badge, accent, valid_until, hidden_at, sort_order, created_at`,
		exhibitorID, in.Body, in.Details, in.ImageURL, in.Badge, in.Accent, in.ValidUntil, in.SortOrder,
	).Scan(&o.ID, &o.ExhibitorID, &o.Body, &o.Details, &o.ImageURL, &o.Badge, &o.Accent, &o.ValidUntil, &o.HiddenAt, &o.SortOrder, &o.CreatedAt)
	return o, err
}

// UpdateOffer rewrites an offer's content. The image is only replaced when
// in.ImageURL is non-empty, so editing text keeps the existing photo.
func (r *ExhibitorRepo) UpdateOffer(ctx context.Context, id int, exhibitorID uuid.UUID, in OfferInput) error {
	_, err := r.Pool.Exec(ctx,
		`UPDATE offers SET body = $1, details = $2, badge = $3, accent = $4, valid_until = $5,
		        image_url = CASE WHEN $6 <> '' THEN $6 ELSE image_url END
		 WHERE id = $7 AND exhibitor_id = $8`,
		in.Body, in.Details, in.Badge, in.Accent, in.ValidUntil, in.ImageURL, id, exhibitorID)
	return err
}

func (r *ExhibitorRepo) DeleteOffer(ctx context.Context, id int, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM offers WHERE id = $1 AND exhibitor_id = $2`, id, exhibitorID)
	return err
}

// ListPublishedOffers returns the expo's public deal feed, newest first.
// Visibility activation is the publication gate; a small media-boost payment
// on its own never publishes an account or deal. Hidden (moderated) and
// expired offers are excluded. The image is the offer's own photo, falling
// back to the exhibitor's first gallery photo, then the logo.
//
// The booth join is a LEFT join on purpose: an exhibitor with no stand still
// gets their deals published, just without a stand code to navigate to.
func (r *ExhibitorRepo) ListPublishedOffers(ctx context.Context, expoID string, limit int) ([]domain.PublicOffer, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT o.id, o.body, o.details, o.badge, o.accent, o.valid_until, o.created_at,
		       e.id, e.name, e.slug, e.tagline, e.logo_url,
		       COALESCE(NULLIF(o.image_url, ''),
		                (SELECT i.url FROM exhibitor_images i
		                 WHERE i.exhibitor_id = e.id ORDER BY i.sort_order, i.id LIMIT 1), e.logo_url),
		       COALESCE(b.code, ''), e.whatsapp, e.phone, e.website
		FROM offers o
		JOIN exhibitors e ON e.id = o.exhibitor_id
		LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		LEFT JOIN booths b ON b.id = eb.booth_id
		WHERE e.expo_id = $1
		  AND e.approved_at IS NOT NULL
		  AND o.hidden_at IS NULL
		  AND (o.valid_until IS NULL OR o.valid_until >= CURRENT_DATE)
		ORDER BY o.created_at DESC, o.id DESC
		LIMIT $2`, expoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PublicOffer
	for rows.Next() {
		var o domain.PublicOffer
		if err := rows.Scan(&o.ID, &o.Body, &o.Details, &o.Badge, &o.Accent, &o.ValidUntil, &o.CreatedAt,
			&o.ExhibitorID, &o.Exhibitor, &o.Slug, &o.Tagline, &o.LogoURL,
			&o.ImageURL, &o.BoothCode, &o.WhatsApp, &o.Phone, &o.Website); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// AdminOfferRow is an offer with its owner, for the organiser moderation view.
type AdminOfferRow struct {
	domain.Offer
	Exhibitor     string
	Slug          string
	BoothCode     string
	Approved      bool
	BoostChannels []string
}

// AdminListOffers returns every offer in the expo (including hidden and
// expired ones), newest first.
func (r *ExhibitorRepo) AdminListOffers(ctx context.Context, expoID string) ([]AdminOfferRow, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT o.id, o.exhibitor_id, o.body, o.details, o.image_url, o.badge, o.accent,
		       o.valid_until, o.hidden_at, o.sort_order, o.created_at,
		       e.name, e.slug, COALESCE(b.code, ''), e.approved_at IS NOT NULL,
		       COALESCE((SELECT br.channels FROM offer_boost_requests br WHERE br.offer_id = o.id), '{}'::text[])
		FROM offers o
		JOIN exhibitors e ON e.id = o.exhibitor_id
		LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		LEFT JOIN booths b ON b.id = eb.booth_id
		WHERE e.expo_id = $1
		ORDER BY o.created_at DESC, o.id DESC`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminOfferRow
	for rows.Next() {
		var o AdminOfferRow
		if err := rows.Scan(&o.ID, &o.ExhibitorID, &o.Body, &o.Details, &o.ImageURL, &o.Badge, &o.Accent,
			&o.ValidUntil, &o.HiddenAt, &o.SortOrder, &o.CreatedAt,
			&o.Exhibitor, &o.Slug, &o.BoothCode, &o.Approved, &o.BoostChannels); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// AdminGetOffer returns one offer with its owner, scoped to the expo.
func (r *ExhibitorRepo) AdminGetOffer(ctx context.Context, id int, expoID string) (AdminOfferRow, error) {
	var o AdminOfferRow
	err := r.Pool.QueryRow(ctx, `
		SELECT o.id, o.exhibitor_id, o.body, o.details, o.image_url, o.badge, o.accent,
		       o.valid_until, o.hidden_at, o.sort_order, o.created_at,
		       e.name, e.slug, COALESCE(b.code, ''), e.approved_at IS NOT NULL,
		       COALESCE((SELECT br.channels FROM offer_boost_requests br WHERE br.offer_id = o.id), '{}'::text[])
		FROM offers o
		JOIN exhibitors e ON e.id = o.exhibitor_id
		LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		LEFT JOIN booths b ON b.id = eb.booth_id
		WHERE o.id = $1 AND e.expo_id = $2`, id, expoID,
	).Scan(&o.ID, &o.ExhibitorID, &o.Body, &o.Details, &o.ImageURL, &o.Badge, &o.Accent,
		&o.ValidUntil, &o.HiddenAt, &o.SortOrder, &o.CreatedAt,
		&o.Exhibitor, &o.Slug, &o.BoothCode, &o.Approved, &o.BoostChannels)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

// AdminUpdateOffer rewrites an offer's content on the organiser's behalf,
// scoped to the expo. The image only changes when in.ImageURL is non-empty.
func (r *ExhibitorRepo) AdminUpdateOffer(ctx context.Context, id int, expoID string, in OfferInput) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE offers o SET body = $1, details = $2, badge = $3, accent = $4, valid_until = $5,
		       image_url = CASE WHEN $6 <> '' THEN $6 ELSE o.image_url END
		FROM exhibitors e
		WHERE o.id = $7 AND e.id = o.exhibitor_id AND e.expo_id = $8`,
		in.Body, in.Details, in.Badge, in.Accent, in.ValidUntil, in.ImageURL, id, expoID)
	return err
}

// SetOfferHidden hides or unhides an offer from the public feed (organiser
// moderation). Scoped to the expo so an admin can't touch other expos' offers.
func (r *ExhibitorRepo) SetOfferHidden(ctx context.Context, id int, expoID string, hidden bool) error {
	_, err := r.Pool.Exec(ctx, `
		UPDATE offers o SET hidden_at = CASE WHEN $3 THEN now() ELSE NULL END
		FROM exhibitors e
		WHERE o.id = $1 AND e.id = o.exhibitor_id AND e.expo_id = $2`, id, expoID, hidden)
	return err
}

// AdminDeleteOffer removes an offer entirely, scoped to the expo.
func (r *ExhibitorRepo) AdminDeleteOffer(ctx context.Context, id int, expoID string) error {
	_, err := r.Pool.Exec(ctx, `
		DELETE FROM offers o
		USING exhibitors e
		WHERE o.id = $1 AND e.id = o.exhibitor_id AND e.expo_id = $2`, id, expoID)
	return err
}

func (r *ExhibitorRepo) ListImages(ctx context.Context, exhibitorID uuid.UUID) ([]domain.ExhibitorImage, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT id, exhibitor_id, url, alt, sort_order, created_at
		 FROM exhibitor_images WHERE exhibitor_id = $1 ORDER BY sort_order, id`, exhibitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ExhibitorImage
	for rows.Next() {
		var im domain.ExhibitorImage
		if err := rows.Scan(&im.ID, &im.ExhibitorID, &im.URL, &im.Alt, &im.SortOrder, &im.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, im)
	}
	return out, rows.Err()
}

func (r *ExhibitorRepo) AddImage(ctx context.Context, exhibitorID uuid.UUID, url, alt string, sort int) (domain.ExhibitorImage, error) {
	var im domain.ExhibitorImage
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO exhibitor_images (exhibitor_id, url, alt, sort_order)
		 VALUES ($1,$2,$3,$4)
		 RETURNING id, exhibitor_id, url, alt, sort_order, created_at`,
		exhibitorID, url, alt, sort,
	).Scan(&im.ID, &im.ExhibitorID, &im.URL, &im.Alt, &im.SortOrder, &im.CreatedAt)
	return im, err
}

// SetBannerImage makes an image the first profile image. The visitor guide
// treats that first image as the stand banner; the remaining images retain
// their relative gallery order.
func (r *ExhibitorRepo) SetBannerImage(ctx context.Context, id int, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `
		WITH ranked AS (
			SELECT id,
			       row_number() OVER (
				 ORDER BY CASE WHEN id = $1 THEN 0 ELSE 1 END, sort_order, id
			       )::integer - 1 AS new_sort
			FROM exhibitor_images
			WHERE exhibitor_id = $2
		)
		UPDATE exhibitor_images AS image
		SET sort_order = ranked.new_sort
		FROM ranked
		WHERE image.id = ranked.id`, id, exhibitorID)
	return err
}

func (r *ExhibitorRepo) DeleteImage(ctx context.Context, id int, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM exhibitor_images WHERE id = $1 AND exhibitor_id = $2`, id, exhibitorID)
	return err
}
