package db

import (
	"context"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// CatalogueExhibitor is the public-API view of a live exhibitor: the storefront
// join plus the account email (contact email lives on users, not exhibitors).
type CatalogueExhibitor struct {
	domain.PublicExhibitor
	Email string
}

// ListCatalogue returns every approved, paid-up exhibitor of the expo that has
// a booth assigned — the set the guide app overlays onto its map directory.
func (r *ExhibitorRepo) ListCatalogue(ctx context.Context, expoID string) ([]CatalogueExhibitor, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT `+exhibitorCols+`,
		        b.code, b.zone_id,
		        COALESCE(sc.label,'') AS sublabel,
		        COALESCE(c.name,'') AS catname,
		        COALESCE(c.id,0)   AS catid,
		        COALESCE(u.email,'') AS email
		 FROM exhibitors e
		 JOIN exhibitor_booths eb ON eb.exhibitor_id = e.id
		 JOIN booths b ON b.id = eb.booth_id
		 JOIN users u ON u.id = e.user_id
		 LEFT JOIN subcategories sc ON sc.id = e.subcategory_id
		 LEFT JOIN categories c ON c.id = sc.category_id
		 WHERE e.expo_id = $1 AND e.approved_at IS NOT NULL
		   AND EXISTS (SELECT 1 FROM payments p WHERE p.user_id = e.user_id AND p.expo_id = e.expo_id AND p.status = 'SUCCESS')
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
			&pe.LogoURL, &pe.Phone, &pe.Hours, &pe.Website,
			&pe.Instagram, &pe.Facebook, &pe.X, &pe.TikTok, &pe.WhatsApp,
			&pe.ApprovedAt, &pe.SubmittedAt, &pe.CreatedAt, &pe.UpdatedAt,
			&pe.BoothCode, &pe.ZoneID, &pe.SubcategoryLabel, &pe.CategoryName, &pe.CategoryID,
			&ce.Email,
		); err != nil {
			return nil, err
		}
		out = append(out, ce)
	}
	return out, rows.Err()
}
