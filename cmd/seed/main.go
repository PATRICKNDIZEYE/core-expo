// Seed populates zones, categories, subcategories and booths with values
// mirrored from the YoGuide venue plan. Also creates a demo admin user if
// one doesn't exist. Safe to re-run — everything uses UPSERT.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/config"
	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/venue"
)

// ---------- Seed data (ported from YoGuide src/layout/spec.ts) ----------

// legacyZoneMap moves existing subcategory rows off the retired parametric
// zones (A..G) onto the real PSF-plan zones, in place, so exhibitors keeping
// a subcategory_id reference are untouched.
var legacyZoneMap = map[string]string{
	"A": "H1", // Country Pavilions → Hall 1 · Foreign Exhibitors
	"B": "IN", // Manufacturing & Industry → Industry Pavilion
	"C": "GT", // SMEs & Made in Rwanda → General Trading
	"D": "AG", // Agriculture & Agro-processing → Agriculture Pavilion
	"E": "SV", // Services & Fintech → Service Pavilion
	"F": "H1", // International Exhibitors → Hall 1 · Foreign Exhibitors
	"G": "PA", // Government & Institutions → Partners Area
}

type subcatSpec struct {
	ZoneID   string
	Slug     string
	Label    string
	Category string
	Keyword  string
}

// A subset of the SUBCATS list from YoGuide. Enough variety to make the
// category filters meaningful without shipping a novel.
var subcats = []subcatSpec{
	// H1 — Hall 1 · Foreign Exhibitors
	{"H1", "country", "Country Pavilion", "Country Pavilions", "africa market"},
	{"H1", "international", "International", "International", "international-trade"},

	// IN — Industry Pavilion
	{"IN", "furniture", "Furniture", "Furniture & Home", "furniture"},
	{"IN", "construction", "Construction Materials", "Construction", "construction"},
	{"IN", "beverages", "Beverages", "Food & Beverages", "beverage"},
	{"IN", "foods", "Packaged Foods", "Food & Beverages", "food-factory"},
	{"IN", "textiles", "Textiles", "Fashion & Textiles", "textile"},

	// GT — General Trading (SMEs & Made in Rwanda)
	{"GT", "coffee", "Coffee", "Coffee & Tea", "coffee"},
	{"GT", "fashion", "Fashion", "Fashion & Textiles", "fashion"},
	{"GT", "crafts", "Crafts", "Crafts & Souvenirs", "african-craft"},
	{"GT", "cosmetics", "Cosmetics", "Health & Beauty", "cosmetics"},

	// AG — Agriculture Pavilion
	{"AG", "horticulture", "Horticulture", "Agriculture", "farm"},
	{"AG", "seeds", "Seeds & Grains", "Agriculture", "grain-market"},
	{"AG", "dairy", "Dairy", "Food & Beverages", "dairy"},
	{"AG", "vegetables", "Vegetables", "Agriculture", "vegetables-market"},

	// SV — Service Pavilion
	{"SV", "bank", "Bank", "Banking & Fintech", "bank"},
	{"SV", "telecom", "Telecom", "Telecom & Digital", "telecom"},
	{"SV", "fintech", "Fintech", "Banking & Fintech", "fintech"},
	{"SV", "travel", "Travel", "Travel & Hospitality", "travel"},

	// PA — Partners Area
	{"PA", "government", "Government Institution", "Government & Institutions", "government-office"},
}

func slugifyCategory(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	out := make([]byte, 0, len(s))
	prev := byte('-')
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			out = append(out, c)
			prev = c
		} else if prev != '-' {
			out = append(out, '-')
			prev = '-'
		}
	}
	return strings.Trim(string(out), "-")
}

// ---------- Main ----------

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		fatal(log, "config", err)
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		fatal(log, "db", err)
	}
	defer pool.Close()
	deps := db.NewDeps(pool)

	// The seed dataset is the RITF Gikondo layout; other expos start blank
	// and are configured from /admin.
	const expoID = "ritf"

	// 1) Zones — the real PSF-plan zones. Legacy subcategory rows still on
	// the retired parametric A..G zones are moved in place (row ids
	// preserved) so exhibitors' subcategory references survive.
	for i, z := range venue.RitfZones {
		if err := deps.Venue.UpsertZone(ctx, expoID, z.ID, z.Name, z.Color, i); err != nil {
			fatal(log, "upsert zone", err)
		}
	}
	fmt.Printf("seed: %d zones\n", len(venue.RitfZones))

	var remapped int64
	for old, next := range legacyZoneMap {
		ct, err := pool.Exec(ctx, `
			UPDATE subcategories s SET zone_id = $3
			 WHERE s.expo_id = $1 AND s.zone_id = $2
			   AND NOT EXISTS (SELECT 1 FROM subcategories d
			                   WHERE d.expo_id = $1 AND d.zone_id = $3 AND d.slug = s.slug)`,
			expoID, old, next)
		if err != nil {
			fatal(log, "remap legacy subcategory zone", err)
		}
		remapped += ct.RowsAffected()
	}
	if remapped > 0 {
		fmt.Printf("seed: %d subcategories moved off legacy zones\n", remapped)
	}

	// 2) Categories (deduped from subcats + a catch-all)
	catByName := map[string]int{}
	for _, s := range subcats {
		if _, ok := catByName[s.Category]; ok {
			continue
		}
		c, err := deps.Venue.UpsertCategory(ctx, s.Category, slugifyCategory(s.Category))
		if err != nil {
			fatal(log, "upsert category", err)
		}
		catByName[s.Category] = c.ID
	}
	fmt.Printf("seed: %d categories\n", len(catByName))

	// 3) Subcategories
	for _, s := range subcats {
		if _, err := deps.Venue.UpsertSubcategory(ctx, expoID, s.ZoneID, catByName[s.Category], s.Slug, s.Label, s.Keyword); err != nil {
			fatal(log, "upsert subcat", err)
		}
	}
	fmt.Printf("seed: %d subcategories\n", len(subcats))

	// 4) Floor plan + booths. A stored spec that already carries the real
	// plan (FixedBooths) wins — operators may have edited it in
	// /admin/floorplan. A stored legacy parametric spec is replaced by the
	// real PSF plan outright: its imaginary grid never matched the ground.
	spec := venue.RitfSpec()
	if raw, err := deps.Venue.GetFloorplanSpec(ctx, expoID); err == nil {
		s, perr := venue.ParseSpec(raw)
		switch {
		case perr == nil && len(s.FixedBooths) > 0:
			spec = s
		default:
			raw, _ := json.Marshal(spec)
			if err := deps.Venue.SaveFloorplanSpec(ctx, expoID, raw); err != nil {
				fatal(log, "replace floorplan spec", err)
			}
			fmt.Println("seed: replaced legacy parametric floor plan with the real PSF plan")
		}
	} else if errors.Is(err, db.ErrNotFound) {
		raw, _ := json.Marshal(spec)
		if err := deps.Venue.SaveFloorplanSpec(ctx, expoID, raw); err != nil {
			fatal(log, "save floorplan spec", err)
		}
		fmt.Println("seed: stored default floor plan spec")
	} else {
		fatal(log, "load floorplan spec", err)
	}
	booths := venue.GenerateBooths(spec)
	up, del, err := deps.Venue.ApplyBooths(ctx, expoID, booths)
	if err != nil {
		fatal(log, "apply booths", err)
	}
	fmt.Printf("seed: %d booths placed, %d stale removed\n", up, del)

	// Retire the parametric A..G zones once nothing references them; zones
	// still holding an assigned legacy booth (or a subcategory that could
	// not be moved) survive until that clears.
	ct, err := pool.Exec(ctx, `
		DELETE FROM zones z
		 WHERE z.expo_id = $1 AND z.id = ANY($2)
		   AND NOT EXISTS (SELECT 1 FROM booths b WHERE b.expo_id = z.expo_id AND b.zone_id = z.id)
		   AND NOT EXISTS (SELECT 1 FROM subcategories s WHERE s.expo_id = z.expo_id AND s.zone_id = z.id)`,
		expoID, []string{"A", "B", "C", "D", "E", "F", "G"})
	if err != nil {
		fatal(log, "remove legacy zones", err)
	}
	if n := ct.RowsAffected(); n > 0 {
		fmt.Printf("seed: %d legacy ritf zones removed\n", n)
	}

	// 4b) AgriShow — real Mulindi zones + floor plan. Categories/subcategories
	// are exhibitor taxonomy shared across expos and already seeded above.
	const agriExpoID = "agrishow"
	for i, z := range venue.AgriZones {
		if err := deps.Venue.UpsertZone(ctx, agriExpoID, z.ID, z.Name, z.Color, i); err != nil {
			fatal(log, "upsert agrishow zone", err)
		}
	}
	fmt.Printf("seed: %d agrishow zones\n", len(venue.AgriZones))

	agriSpec := venue.AgriSpec()
	if raw, err := deps.Venue.GetFloorplanSpec(ctx, agriExpoID); err == nil {
		if s, perr := venue.ParseSpec(raw); perr == nil {
			agriSpec = s
			// Existing installations keep their saved floor plan instead of
			// replacing it with new defaults. Merge only the newly introduced
			// demonstration plots so admin-edited geometry remains untouched.
			wanted := map[string]venue.FixedBooth{}
			for _, b := range venue.AgriSpec().FixedBooths {
				if strings.HasPrefix(b.Code, "D") {
					wanted[b.Code] = b
				}
			}
			for _, b := range agriSpec.FixedBooths {
				delete(wanted, b.Code)
			}
			if len(wanted) > 0 {
				for _, code := range []string{"D1", "D2", "D3", "D4", "D5"} {
					if b, ok := wanted[code]; ok {
						agriSpec.FixedBooths = append(agriSpec.FixedBooths, b)
					}
				}
				updated, _ := json.Marshal(agriSpec)
				if err := deps.Venue.SaveFloorplanSpec(ctx, agriExpoID, updated); err != nil {
					fatal(log, "merge agrishow demonstration plots", err)
				}
				fmt.Printf("seed: merged %d agrishow demonstration plots\n", len(wanted))
			}
		}
	} else if errors.Is(err, db.ErrNotFound) {
		raw, _ := json.Marshal(agriSpec)
		if err := deps.Venue.SaveFloorplanSpec(ctx, agriExpoID, raw); err != nil {
			fatal(log, "save agrishow floorplan spec", err)
		}
		fmt.Println("seed: stored default agrishow floor plan spec")
	} else {
		fatal(log, "load agrishow floorplan spec", err)
	}
	agriBooths := venue.GenerateBooths(agriSpec)
	aup, adel, err := deps.Venue.ApplyBooths(ctx, agriExpoID, agriBooths)
	if err != nil {
		fatal(log, "apply agrishow booths", err)
	}
	fmt.Printf("seed: %d agrishow booths placed, %d stale removed\n", aup, adel)

	// 5) Demo admin user (env-controlled; default disabled).
	if email := os.Getenv("ADMIN_EMAIL"); email != "" {
		pw := os.Getenv("ADMIN_PASSWORD")
		if pw == "" {
			pw = "changeme-8chars"
		}
		if _, err := deps.Users.ByEmail(ctx, email); err != nil {
			hash, herr := auth.HashPassword(pw)
			if herr != nil {
				fatal(log, "hash pw", herr)
			}
			if _, err := deps.Users.Create(ctx, email, hash, domain.RoleAdmin, "Organiser", "", "RW"); err != nil {
				fatal(log, "create admin", err)
			}
			fmt.Printf("seed: created admin %s (password from ADMIN_PASSWORD or default)\n", email)
		} else {
			fmt.Printf("seed: admin %s already exists\n", email)
		}
	}
	fmt.Println("seed: done")
}

func fatal(log *slog.Logger, msg string, err error) {
	log.Error(msg, slog.Any("err", err))
	os.Exit(1)
}
