package db

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

var (
	ErrEventFull         = errors.New("event is at capacity")
	ErrAlreadyRegistered = errors.New("already registered")
)

// ProgramRepo covers sponsors, promotions and the fair programme.
type ProgramRepo struct{ Pool *pgxpool.Pool }

func NewProgramRepo(p *pgxpool.Pool) *ProgramRepo { return &ProgramRepo{Pool: p} }

// ---- yoInfo editorial news -------------------------------------------------

const yoInfoNewsCols = `id, expo_id, title, summary, body, image_url, tag,
	source_name, source_url, is_published, published_at, created_by, created_at, updated_at`

func scanYoInfoNews(rows pgx.Rows, n *domain.YoInfoNews) error {
	return rows.Scan(
		&n.ID, &n.ExpoID, &n.Title, &n.Summary, &n.Body, &n.ImageURL, &n.Tag,
		&n.SourceName, &n.SourceURL, &n.IsPublished, &n.PublishedAt, &n.CreatedBy,
		&n.CreatedAt, &n.UpdatedAt,
	)
}

func (r *ProgramRepo) listYoInfoNews(ctx context.Context, expoID, extra string) ([]domain.YoInfoNews, error) {
	rows, err := r.Pool.Query(ctx, `SELECT `+yoInfoNewsCols+`
		FROM yoinfo_news WHERE expo_id = $1 `+extra+`
		ORDER BY published_at DESC, created_at DESC`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.YoInfoNews
	for rows.Next() {
		var n domain.YoInfoNews
		if err := scanYoInfoNews(rows, &n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *ProgramRepo) ListPublishedYoInfoNews(ctx context.Context, expoID string) ([]domain.YoInfoNews, error) {
	return r.listYoInfoNews(ctx, expoID, `AND is_published AND published_at <= now()`)
}

func (r *ProgramRepo) ListYoInfoNewsAdmin(ctx context.Context, expoID string) ([]domain.YoInfoNews, error) {
	return r.listYoInfoNews(ctx, expoID, ``)
}

func (r *ProgramRepo) CreateYoInfoNews(ctx context.Context, n domain.YoInfoNews) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO yoinfo_news
			(expo_id, title, summary, body, image_url, tag, source_name, source_url,
			 is_published, published_at, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		n.ExpoID, n.Title, n.Summary, n.Body, n.ImageURL, n.Tag, n.SourceName,
		n.SourceURL, n.IsPublished, n.PublishedAt, n.CreatedBy)
	return err
}

func (r *ProgramRepo) UpdateYoInfoNews(ctx context.Context, n domain.YoInfoNews) error {
	ct, err := r.Pool.Exec(ctx, `
		UPDATE yoinfo_news SET
			title=$3, summary=$4, body=$5,
			image_url=CASE WHEN $6 <> '' THEN $6 ELSE image_url END,
			tag=$7, source_name=$8, source_url=$9, is_published=$10,
			published_at=$11, updated_at=now()
		WHERE id=$1 AND expo_id=$2`,
		n.ID, n.ExpoID, n.Title, n.Summary, n.Body, n.ImageURL, n.Tag,
		n.SourceName, n.SourceURL, n.IsPublished, n.PublishedAt)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *ProgramRepo) DeleteYoInfoNews(ctx context.Context, expoID string, id uuid.UUID) error {
	ct, err := r.Pool.Exec(ctx, `DELETE FROM yoinfo_news WHERE id=$1 AND expo_id=$2`, id, expoID)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// tierRank orders sponsor tiers on the public page: paying tiers by weight,
// institutional partners last (they anchor the page footer section).
const tierRank = `array_position(ARRAY['title','platinum','gold','silver','partner','institutional'], s.tier)`

const sponsorCols = `s.id, s.expo_id, s.name, s.tier, s.logo_url, s.website, s.blurb,
	s.exhibitor_id, s.display_order, s.is_active, s.created_at, e.slug`

func scanSponsor(rows pgx.Rows, s *domain.Sponsor) error {
	return rows.Scan(
		&s.ID, &s.ExpoID, &s.Name, &s.Tier, &s.LogoURL, &s.Website, &s.Blurb,
		&s.ExhibitorID, &s.DisplayOrder, &s.IsActive, &s.CreatedAt, &s.ExhibitorSlug,
	)
}

func (r *ProgramRepo) listSponsors(ctx context.Context, expoID, extra string) ([]domain.Sponsor, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT `+sponsorCols+`
		 FROM sponsors s
		 LEFT JOIN exhibitors e ON e.id = s.exhibitor_id AND e.approved_at IS NOT NULL
		 WHERE s.expo_id = $1 `+extra+`
		 ORDER BY `+tierRank+`, s.display_order, s.name`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Sponsor
	for rows.Next() {
		var s domain.Sponsor
		if err := scanSponsor(rows, &s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *ProgramRepo) ListActiveSponsors(ctx context.Context, expoID string) ([]domain.Sponsor, error) {
	return r.listSponsors(ctx, expoID, `AND s.is_active`)
}

func (r *ProgramRepo) ListSponsorsAdmin(ctx context.Context, expoID string) ([]domain.Sponsor, error) {
	return r.listSponsors(ctx, expoID, ``)
}

func (r *ProgramRepo) CreateSponsor(ctx context.Context, s domain.Sponsor) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO sponsors (expo_id, name, tier, logo_url, website, blurb, exhibitor_id, display_order, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		s.ExpoID, s.Name, s.Tier, s.LogoURL, s.Website, s.Blurb, s.ExhibitorID, s.DisplayOrder, s.IsActive)
	return err
}

func (r *ProgramRepo) UpdateSponsor(ctx context.Context, s domain.Sponsor) error {
	ct, err := r.Pool.Exec(ctx,
		`UPDATE sponsors SET name=$2, tier=$3, logo_url=$4, website=$5, blurb=$6,
		        exhibitor_id=$7, display_order=$8, is_active=$9
		 WHERE id=$1`,
		s.ID, s.Name, s.Tier, s.LogoURL, s.Website, s.Blurb, s.ExhibitorID, s.DisplayOrder, s.IsActive)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ProgramRepo) DeleteSponsor(ctx context.Context, id uuid.UUID) error {
	ct, err := r.Pool.Exec(ctx, `DELETE FROM sponsors WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ---- promotions ------------------------------------------------------------

func (r *ProgramRepo) ListPromotionsAdmin(ctx context.Context, expoID string) ([]domain.Promotion, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT p.id, p.expo_id, p.exhibitor_id, p.slot, p.starts_at, p.ends_at, p.created_at, e.name, e.slug
		 FROM promotions p
		 JOIN exhibitors e ON e.id = p.exhibitor_id
		 WHERE p.expo_id = $1
		 ORDER BY p.ends_at DESC, e.name`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Promotion
	for rows.Next() {
		var p domain.Promotion
		if err := rows.Scan(&p.ID, &p.ExpoID, &p.ExhibitorID, &p.Slot, &p.StartsAt, &p.EndsAt, &p.CreatedAt,
			&p.ExhibitorName, &p.ExhibitorSlug); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ProgramRepo) CreatePromotion(ctx context.Context, expoID string, exhibitorID uuid.UUID, slot string, startsAt, endsAt time.Time) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO promotions (expo_id, exhibitor_id, slot, starts_at, ends_at) VALUES ($1,$2,$3,$4,$5)`,
		expoID, exhibitorID, slot, startsAt, endsAt)
	return err
}

func (r *ProgramRepo) DeletePromotion(ctx context.Context, id uuid.UUID) error {
	ct, err := r.Pool.Exec(ctx, `DELETE FROM promotions WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ---- featured products ----------------------------------------------------

const featuredProductCols = `fp.id, fp.expo_id, fp.product_id, fp.feature_date,
	fp.eyebrow, fp.note, fp.is_active, fp.created_at, fp.updated_at,
	p.name, p.description, p.price_cents, p.currency,
	COALESCE((SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order, pi.id LIMIT 1), ''),
	e.id, e.name, e.slug, COALESCE(b.code, 'Unassigned')`

func scanFeaturedProduct(row pgx.Row, fp *domain.FeaturedProduct) error {
	return row.Scan(
		&fp.ID, &fp.ExpoID, &fp.ProductID, &fp.FeatureDate,
		&fp.Eyebrow, &fp.Note, &fp.IsActive, &fp.CreatedAt, &fp.UpdatedAt,
		&fp.ProductName, &fp.ProductDescription, &fp.PriceCents, &fp.Currency, &fp.ImageURL,
		&fp.ExhibitorID, &fp.ExhibitorName, &fp.ExhibitorSlug, &fp.BoothCode,
	)
}

func (r *ProgramRepo) ListFeaturedProductChoices(ctx context.Context, expoID string) ([]domain.FeaturedProductChoice, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT p.id, p.name,
		        COALESCE((SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order, pi.id LIMIT 1), ''),
		        e.name, b.code
		 FROM products p
		 JOIN exhibitors e ON e.id = p.exhibitor_id AND e.expo_id = $1 AND e.approved_at IS NOT NULL
		 JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 JOIN booths b ON b.id = eb.booth_id AND b.expo_id = $1
		 ORDER BY e.name, p.sort_order, p.name`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.FeaturedProductChoice
	for rows.Next() {
		var p domain.FeaturedProductChoice
		if err := rows.Scan(&p.ProductID, &p.ProductName, &p.ImageURL, &p.ExhibitorName, &p.BoothCode); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ProgramRepo) ListFeaturedProductsAdmin(ctx context.Context, expoID string) ([]domain.FeaturedProduct, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT `+featuredProductCols+`
		 FROM featured_products fp
		 JOIN products p ON p.id = fp.product_id
		 JOIN exhibitors e ON e.id = p.exhibitor_id
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 WHERE fp.expo_id = $1
		 ORDER BY fp.feature_date DESC, fp.id DESC`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.FeaturedProduct
	for rows.Next() {
		var fp domain.FeaturedProduct
		if err := scanFeaturedProduct(rows, &fp); err != nil {
			return nil, err
		}
		out = append(out, fp)
	}
	return out, rows.Err()
}

// CurrentFeaturedProduct returns the latest active spotlight scheduled on or
// before date. That keeps one item live until an organiser schedules the next.
func (r *ProgramRepo) CurrentFeaturedProduct(ctx context.Context, expoID string, date time.Time) (domain.FeaturedProduct, error) {
	var fp domain.FeaturedProduct
	err := scanFeaturedProduct(r.Pool.QueryRow(ctx,
		`SELECT `+featuredProductCols+`
		 FROM featured_products fp
		 JOIN products p ON p.id = fp.product_id
		 JOIN exhibitors e ON e.id = p.exhibitor_id AND e.approved_at IS NOT NULL
		 JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 JOIN booths b ON b.id = eb.booth_id AND b.expo_id = fp.expo_id
		 WHERE fp.expo_id = $1
		   AND fp.is_active
		   AND fp.feature_date = (
		     SELECT MAX(latest.feature_date)
		     FROM featured_products latest
		     WHERE latest.expo_id = $1 AND latest.feature_date <= $2::date
		   )
		 ORDER BY fp.feature_date DESC, fp.id DESC
		 LIMIT 1`, expoID, date), &fp)
	if errors.Is(err, pgx.ErrNoRows) {
		return fp, ErrNotFound
	}
	return fp, err
}

func (r *ProgramRepo) UpsertFeaturedProduct(ctx context.Context, fp domain.FeaturedProduct) error {
	ct, err := r.Pool.Exec(ctx,
		`INSERT INTO featured_products (expo_id, product_id, feature_date, eyebrow, note, is_active)
		 SELECT $1, p.id, $3::date, $4, $5, $6
		 FROM products p
		 JOIN exhibitors e ON e.id = p.exhibitor_id AND e.expo_id = $1 AND e.approved_at IS NOT NULL
		 JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 JOIN booths b ON b.id = eb.booth_id AND b.expo_id = $1
		 WHERE p.id = $2
		 ON CONFLICT (expo_id, feature_date) DO UPDATE SET
		   product_id = EXCLUDED.product_id,
		   eyebrow = EXCLUDED.eyebrow,
		   note = EXCLUDED.note,
		   is_active = EXCLUDED.is_active,
		   updated_at = now()`,
		fp.ExpoID, fp.ProductID, fp.FeatureDate, fp.Eyebrow, fp.Note, fp.IsActive)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ProgramRepo) DeleteFeaturedProduct(ctx context.Context, expoID string, id int64) error {
	ct, err := r.Pool.Exec(ctx, `DELETE FROM featured_products WHERE id=$1 AND expo_id=$2`, id, expoID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// PromotedExhibitors returns approved exhibitors with a live promotion in the
// given slot ("" = any slot), shaped like ListPublic rows for reuse of the
// storefront card partial.
func (r *ProgramRepo) PromotedExhibitors(ctx context.Context, expoID, slot string, limit int) ([]domain.PublicExhibitor, error) {
	sl := any(nil)
	if slot != "" {
		sl = slot
	}
	rows, err := r.Pool.Query(ctx,
		`SELECT DISTINCT ON (e.id) `+exhibitorCols+`,
		        COALESCE(b.code,'')    AS code,
		        COALESCE(b.zone_id,'') AS zone_id,
		        COALESCE(sc.label,'') AS sublabel,
		        COALESCE(c.name,'')   AS catname,
		        COALESCE(c.id,0)      AS catid
		 FROM promotions p
		 JOIN exhibitors e ON e.id = p.exhibitor_id AND e.approved_at IS NOT NULL
		 LEFT JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 LEFT JOIN booths b ON b.id = eb.booth_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories c ON c.id = sc.category_id
		 WHERE p.expo_id = $1
		   AND now() BETWEEN p.starts_at AND p.ends_at
		   AND ($2::text IS NULL OR p.slot = $2)
		 ORDER BY e.id, p.ends_at
		 LIMIT $3`, expoID, sl, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PublicExhibitor
	for rows.Next() {
		var pe domain.PublicExhibitor
		if err := rows.Scan(
			&pe.ID, &pe.UserID, &pe.ExpoID, &pe.Name, &pe.Slug, &pe.SubcategoryID, &pe.Tagline, &pe.Description,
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

// ---- programme -------------------------------------------------------------

const eventCols = `ev.id, ev.expo_id, ev.slug, ev.title, ev.kind, ev.description, ev.venue,
	ev.starts_at, ev.ends_at, ev.capacity, ev.audience, ev.entry_fee_cents,
	ev.host_exhibitor_id, ev.image_url, ev.is_published, ev.created_at,
	(SELECT count(*) FROM program_registrations pr WHERE pr.event_id = ev.id) AS registered`

func scanEvent(row pgx.Row, ev *domain.ProgramEvent) error {
	return row.Scan(
		&ev.ID, &ev.ExpoID, &ev.Slug, &ev.Title, &ev.Kind, &ev.Description, &ev.Venue,
		&ev.StartsAt, &ev.EndsAt, &ev.Capacity, &ev.Audience, &ev.EntryFeeCents,
		&ev.HostExhibitorID, &ev.ImageURL, &ev.IsPublished, &ev.CreatedAt, &ev.Registered,
	)
}

func (r *ProgramRepo) listEvents(ctx context.Context, expoID, extra string) ([]domain.ProgramEvent, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT `+eventCols+` FROM program_events ev
		 WHERE ev.expo_id = $1 `+extra+` ORDER BY ev.starts_at`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ProgramEvent
	for rows.Next() {
		var ev domain.ProgramEvent
		if err := scanEvent(rows, &ev); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func (r *ProgramRepo) ListPublishedEvents(ctx context.Context, expoID string) ([]domain.ProgramEvent, error) {
	return r.listEvents(ctx, expoID, `AND ev.is_published`)
}

func (r *ProgramRepo) ListEventsAdmin(ctx context.Context, expoID string) ([]domain.ProgramEvent, error) {
	return r.listEvents(ctx, expoID, ``)
}

func (r *ProgramRepo) EventBySlug(ctx context.Context, expoID, slug string) (domain.ProgramEvent, error) {
	var ev domain.ProgramEvent
	err := scanEvent(r.Pool.QueryRow(ctx,
		`SELECT `+eventCols+` FROM program_events ev
		 WHERE ev.expo_id = $1 AND ev.slug = $2 AND ev.is_published`, expoID, slug), &ev)
	if errors.Is(err, pgx.ErrNoRows) {
		return ev, ErrNotFound
	}
	return ev, err
}

// EventByID fetches any event regardless of publish state (admin console).
func (r *ProgramRepo) EventByID(ctx context.Context, id uuid.UUID) (domain.ProgramEvent, error) {
	var ev domain.ProgramEvent
	err := scanEvent(r.Pool.QueryRow(ctx,
		`SELECT `+eventCols+` FROM program_events ev WHERE ev.id = $1`, id), &ev)
	if errors.Is(err, pgx.ErrNoRows) {
		return ev, ErrNotFound
	}
	return ev, err
}

func (r *ProgramRepo) CreateEvent(ctx context.Context, ev domain.ProgramEvent) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO program_events
		   (expo_id, slug, title, kind, description, venue, starts_at, ends_at, capacity, audience, entry_fee_cents, image_url, is_published)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		ev.ExpoID, ev.Slug, ev.Title, ev.Kind, ev.Description, ev.Venue,
		ev.StartsAt, ev.EndsAt, ev.Capacity, ev.Audience, ev.EntryFeeCents, ev.ImageURL, ev.IsPublished)
	return err
}

func (r *ProgramRepo) UpdateEvent(ctx context.Context, ev domain.ProgramEvent) error {
	ct, err := r.Pool.Exec(ctx,
		`UPDATE program_events SET slug=$2, title=$3, kind=$4, description=$5, venue=$6,
		        starts_at=$7, ends_at=$8, capacity=$9, audience=$10, entry_fee_cents=$11,
		        image_url=$12, is_published=$13
		 WHERE id=$1`,
		ev.ID, ev.Slug, ev.Title, ev.Kind, ev.Description, ev.Venue,
		ev.StartsAt, ev.EndsAt, ev.Capacity, ev.Audience, ev.EntryFeeCents, ev.ImageURL, ev.IsPublished)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ProgramRepo) DeleteEvent(ctx context.Context, id uuid.UUID) error {
	ct, err := r.Pool.Exec(ctx, `DELETE FROM program_events WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ListRegistrations returns everyone signed up for an event, oldest first.
func (r *ProgramRepo) ListRegistrations(ctx context.Context, eventID uuid.UUID) ([]domain.ProgramRegistration, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT id, event_id, name, email, created_at
		 FROM program_registrations WHERE event_id = $1 ORDER BY created_at`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ProgramRegistration
	for rows.Next() {
		var pr domain.ProgramRegistration
		if err := rows.Scan(&pr.ID, &pr.EventID, &pr.Name, &pr.Email, &pr.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, pr)
	}
	return out, rows.Err()
}

// DeleteRegistration frees one seat; scoped by event so a stale form cannot
// delete a registration belonging to another session.
func (r *ProgramRepo) DeleteRegistration(ctx context.Context, eventID, regID uuid.UUID) error {
	ct, err := r.Pool.Exec(ctx,
		`DELETE FROM program_registrations WHERE id = $1 AND event_id = $2`, regID, eventID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// RegisterForEvent adds a registration, enforcing capacity under a row lock so
// concurrent sign-ups cannot oversell a session.
func (r *ProgramRepo) RegisterForEvent(ctx context.Context, eventID uuid.UUID, name, email string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var capacity, registered int
	err = tx.QueryRow(ctx,
		`SELECT ev.capacity,
		        (SELECT count(*) FROM program_registrations pr WHERE pr.event_id = ev.id)
		 FROM program_events ev
		 WHERE ev.id = $1 AND ev.is_published
		 FOR UPDATE OF ev`, eventID).Scan(&capacity, &registered)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if capacity > 0 && registered >= capacity {
		return ErrEventFull
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO program_registrations (event_id, name, email) VALUES ($1,$2,$3)`,
		eventID, name, email)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrAlreadyRegistered
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
