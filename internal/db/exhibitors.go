package db

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type ExhibitorRepo struct{ Pool *pgxpool.Pool }

func NewExhibitorRepo(p *pgxpool.Pool) *ExhibitorRepo { return &ExhibitorRepo{Pool: p} }

const exhibitorCols = `e.id, e.user_id, e.expo_id, e.name, e.slug, e.subcategory_id, e.tagline, e.description,
	e.logo_url, e.phone, e.hours, e.website,
	e.instagram, e.facebook, e.x, e.tiktok, e.whatsapp,
	e.approved_at, e.submitted_at, e.created_at, e.updated_at`

func scanExhibitor(row pgx.Row, e *domain.Exhibitor) error {
	return row.Scan(
		&e.ID, &e.UserID, &e.ExpoID, &e.Name, &e.Slug, &e.SubcategoryID, &e.Tagline, &e.Description,
		&e.LogoURL, &e.Phone, &e.Hours, &e.Website,
		&e.Instagram, &e.Facebook, &e.X, &e.TikTok, &e.WhatsApp,
		&e.ApprovedAt, &e.SubmittedAt, &e.CreatedAt, &e.UpdatedAt,
	)
}

func (r *ExhibitorRepo) Create(ctx context.Context, expoID string, userID uuid.UUID, name, slug string) (domain.Exhibitor, error) {
	var e domain.Exhibitor
	err := scanExhibitor(r.Pool.QueryRow(ctx,
		`INSERT INTO exhibitors AS e (expo_id, user_id, name, slug) VALUES ($1,$2,$3,$4)
		 RETURNING `+exhibitorCols, expoID, userID, name, slug), &e)
	return e, err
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
		&pe.ID, &pe.UserID, &pe.ExpoID, &pe.Name, &pe.Slug, &pe.SubcategoryID, &pe.Tagline, &pe.Description,
		&pe.LogoURL, &pe.Phone, &pe.Hours, &pe.Website,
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
		&pe.ID, &pe.UserID, &pe.ExpoID, &pe.Name, &pe.Slug, &pe.SubcategoryID, &pe.Tagline, &pe.Description,
		&pe.LogoURL, &pe.Phone, &pe.Hours, &pe.Website,
		&pe.Instagram, &pe.Facebook, &pe.X, &pe.TikTok, &pe.WhatsApp,
		&pe.ApprovedAt, &pe.SubmittedAt, &pe.CreatedAt, &pe.UpdatedAt,
		&pe.BoothCode, &pe.ZoneID, &pe.SubcategoryLabel, &pe.CategoryName, &pe.CategoryID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return pe, ErrNotFound
	}
	return pe, err
}

// ProfileUpdate carries every editable field of the business profile.
type ProfileUpdate struct {
	Name, Tagline, Description, Phone, Hours, Website, LogoURL string
	Instagram, Facebook, X, TikTok, WhatsApp                   string
	SubcategoryID                                              *int
}

func (r *ExhibitorRepo) UpdateProfile(ctx context.Context, id uuid.UUID, p ProfileUpdate) error {
	_, err := r.Pool.Exec(ctx,
		`UPDATE exhibitors SET name=$2, tagline=$3, description=$4, phone=$5, hours=$6,
		     website=$7, logo_url=$8, subcategory_id=$9,
		     instagram=$10, facebook=$11, x=$12, tiktok=$13, whatsapp=$14,
		     updated_at = now()
		 WHERE id = $1`,
		id, p.Name, p.Tagline, p.Description, p.Phone, p.Hours, p.Website, p.LogoURL, p.SubcategoryID,
		p.Instagram, p.Facebook, p.X, p.TikTok, p.WhatsApp)
	return err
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
			&pe.ID, &pe.UserID, &pe.ExpoID, &pe.Name, &pe.Slug, &pe.SubcategoryID, &pe.Tagline, &pe.Description,
			&pe.LogoURL, &pe.Phone, &pe.Hours, &pe.Website,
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
	Name        string
	Slug        string
	Approved    bool
	SubmittedAt string
	Email       string
	DisplayName string
	BoothCode   *string
}

// AdminOne fetches the same projection ListAdmin returns, but for one row.
// Used by HTMX row swaps after approve/revoke/assign.
func (r *ExhibitorRepo) AdminOne(ctx context.Context, id uuid.UUID) (AdminListRow, error) {
	var row AdminListRow
	err := r.Pool.QueryRow(ctx,
		`SELECT e.id, e.name, e.slug,
		        e.approved_at IS NOT NULL AS approved,
		        to_char(e.submitted_at, 'YYYY-MM-DD HH24:MI') AS submitted,
		        u.email, u.display_name,
		        b.code
		 FROM exhibitors e
		 JOIN users u ON u.id = e.user_id
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 WHERE e.id = $1`, id,
	).Scan(&row.ID, &row.Name, &row.Slug, &row.Approved, &row.SubmittedAt, &row.Email, &row.DisplayName, &row.BoothCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, ErrNotFound
	}
	return row, err
}

func (r *ExhibitorRepo) ListAdmin(ctx context.Context, expoID string, limit, offset int) ([]AdminListRow, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT e.id, e.name, e.slug,
		        e.approved_at IS NOT NULL AS approved,
		        to_char(e.submitted_at, 'YYYY-MM-DD HH24:MI') AS submitted,
		        u.email, u.display_name,
		        b.code
		 FROM exhibitors e
		 JOIN users u ON u.id = e.user_id
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 WHERE e.expo_id = $1
		 ORDER BY (e.approved_at IS NULL) DESC, e.submitted_at DESC
		 LIMIT $2 OFFSET $3`, expoID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminListRow
	for rows.Next() {
		var r AdminListRow
		if err := rows.Scan(&r.ID, &r.Name, &r.Slug, &r.Approved, &r.SubmittedAt, &r.Email, &r.DisplayName, &r.BoothCode); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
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
		`SELECT id, exhibitor_id, body, details, sort_order, created_at
		 FROM offers WHERE exhibitor_id = $1 ORDER BY sort_order, id`, exhibitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Offer
	for rows.Next() {
		var o domain.Offer
		if err := rows.Scan(&o.ID, &o.ExhibitorID, &o.Body, &o.Details, &o.SortOrder, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *ExhibitorRepo) CreateOffer(ctx context.Context, exhibitorID uuid.UUID, body, details string, sort int) (domain.Offer, error) {
	var o domain.Offer
	err := r.Pool.QueryRow(ctx,
		`INSERT INTO offers (exhibitor_id, body, details, sort_order) VALUES ($1,$2,$3,$4)
		 RETURNING id, exhibitor_id, body, details, sort_order, created_at`,
		exhibitorID, body, details, sort,
	).Scan(&o.ID, &o.ExhibitorID, &o.Body, &o.Details, &o.SortOrder, &o.CreatedAt)
	return o, err
}

func (r *ExhibitorRepo) UpdateOffer(ctx context.Context, id int, exhibitorID uuid.UUID, body, details string) error {
	_, err := r.Pool.Exec(ctx,
		`UPDATE offers SET body = $1, details = $2 WHERE id = $3 AND exhibitor_id = $4`,
		body, details, id, exhibitorID)
	return err
}

func (r *ExhibitorRepo) DeleteOffer(ctx context.Context, id int, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM offers WHERE id = $1 AND exhibitor_id = $2`, id, exhibitorID)
	return err
}

// ListPublishedOffers returns the expo's public deal feed: offers by approved
// exhibitors whose owner has a successful payment, newest first. The image is
// the exhibitor's first gallery photo, falling back to the logo.
func (r *ExhibitorRepo) ListPublishedOffers(ctx context.Context, expoID string, limit int) ([]domain.PublicOffer, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT o.id, o.body, o.details, o.created_at,
		       e.id, e.name, e.slug, e.tagline, e.logo_url,
		       COALESCE((SELECT i.url FROM exhibitor_images i
		                 WHERE i.exhibitor_id = e.id ORDER BY i.sort_order, i.id LIMIT 1), e.logo_url),
		       COALESCE(b.code, '')
		FROM offers o
		JOIN exhibitors e ON e.id = o.exhibitor_id
		LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		LEFT JOIN booths b ON b.id = eb.booth_id
		WHERE e.expo_id = $1
		  AND e.approved_at IS NOT NULL
		  AND EXISTS (SELECT 1 FROM payments p
		              WHERE p.user_id = e.user_id AND p.expo_id = e.expo_id AND p.status = 'SUCCESS')
		ORDER BY o.created_at DESC, o.id DESC
		LIMIT $2`, expoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PublicOffer
	for rows.Next() {
		var o domain.PublicOffer
		if err := rows.Scan(&o.ID, &o.Body, &o.Details, &o.CreatedAt,
			&o.ExhibitorID, &o.Exhibitor, &o.Slug, &o.Tagline, &o.LogoURL,
			&o.ImageURL, &o.BoothCode); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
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

func (r *ExhibitorRepo) DeleteImage(ctx context.Context, id int, exhibitorID uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM exhibitor_images WHERE id = $1 AND exhibitor_id = $2`, id, exhibitorID)
	return err
}
