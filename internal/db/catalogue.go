package db

import (
	"context"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// CatalogueExhibitor is the public-API view of a live exhibitor: the storefront
// join plus the account email (contact email lives on users, not exhibitors).
// Published is the organiser approval gate. Payment is tracked separately and
// never hides a profile that an admin has explicitly approved.
type CatalogueExhibitor struct {
	domain.PublicExhibitor
	Email     string
	Published bool
}

// ListCatalogue returns every exhibitor of the expo that has a booth assigned —
// the set the guide app overlays onto its map directory.
func (r *ExhibitorRepo) ListCatalogue(ctx context.Context, expoID string) ([]CatalogueExhibitor, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT `+exhibitorCols+`,
		        b.code, b.zone_id,
		        COALESCE(sc.label,'') AS sublabel,
		        COALESCE(c.name,'') AS catname,
		        COALESCE(c.id,0)   AS catid,
		        COALESCE(u.email,'') AS email,
		        (e.approved_at IS NOT NULL) AS published
		 FROM exhibitors e
		 JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 JOIN booths b ON b.id = eb.booth_id
		 JOIN users u ON u.id = e.user_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories c ON c.id = sc.category_id
		 WHERE e.expo_id = $1
		 ORDER BY b.code`, expoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CatalogueExhibitor
	for rows.Next() {
		var ce CatalogueExhibitor
		pe := &ce.PublicExhibitor
		if err := rows.Scan(
			&pe.ID, &pe.UserID, &pe.ExpoID, &pe.Name, &pe.Slug, &pe.SubcategoryID, &pe.Tagline, &pe.Description,
			&pe.LogoURL, &pe.Phone, &pe.Hours, &pe.Location, &pe.Website,
			&pe.Instagram, &pe.Facebook, &pe.X, &pe.TikTok, &pe.WhatsApp,
			&pe.ApprovedAt, &pe.SubmittedAt, &pe.CreatedAt, &pe.UpdatedAt,
			&pe.BoothCode, &pe.ZoneID, &pe.SubcategoryLabel, &pe.CategoryName, &pe.CategoryID,
			&ce.Email, &ce.Published,
		); err != nil {
			return nil, err
		}
		out = append(out, ce)
	}
	return out, rows.Err()
}
