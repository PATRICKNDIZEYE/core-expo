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

type zoneSpec struct {
	ID    string
	Name  string
	Color string
}

var zones = []zoneSpec{
	{"A", "Country Pavilions", "#c75b39"},
	{"B", "Manufacturing & Industry", "#c98a2d"},
	{"C", "SMEs & Made in Rwanda", "#4f9153"},
	{"D", "Agriculture & Agro-processing", "#7fa04c"},
	{"E", "Services & Fintech", "#8a6fb3"},
	{"F", "International Exhibitors", "#d9a03f"},
	{"G", "Government & Institutions", "#a86b7e"},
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
	// A — Country Pavilions
	{"A", "country", "Country Pavilion", "Country Pavilions", "africa market"},

	// B — Manufacturing & Industry
	{"B", "furniture", "Furniture", "Furniture & Home", "furniture"},
	{"B", "construction", "Construction Materials", "Construction", "construction"},
	{"B", "beverages", "Beverages", "Food & Beverages", "beverage"},
	{"B", "foods", "Packaged Foods", "Food & Beverages", "food-factory"},
	{"B", "textiles", "Textiles", "Fashion & Textiles", "textile"},

	// C — SMEs & Made in Rwanda
	{"C", "coffee", "Coffee", "Coffee & Tea", "coffee"},
	{"C", "fashion", "Fashion", "Fashion & Textiles", "fashion"},
	{"C", "crafts", "Crafts", "Crafts & Souvenirs", "african-craft"},
	{"C", "cosmetics", "Cosmetics", "Health & Beauty", "cosmetics"},

	// D — Agriculture & Agro-processing
	{"D", "horticulture", "Horticulture", "Agriculture", "farm"},
	{"D", "seeds", "Seeds & Grains", "Agriculture", "grain-market"},
	{"D", "dairy", "Dairy", "Food & Beverages", "dairy"},
	{"D", "vegetables", "Vegetables", "Agriculture", "vegetables-market"},

	// E — Services & Fintech
	{"E", "bank", "Bank", "Banking & Fintech", "bank"},
	{"E", "telecom", "Telecom", "Telecom & Digital", "telecom"},
	{"E", "fintech", "Fintech", "Banking & Fintech", "fintech"},
	{"E", "travel", "Travel", "Travel & Hospitality", "travel"},

	// F — International Exhibitors
	{"F", "international", "International", "International", "international-trade"},

	// G — Government & Institutions
	{"G", "government", "Government Institution", "Government & Institutions", "government-office"},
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

	// 1) Zones
	for i, z := range zones {
		if err := deps.Venue.UpsertZone(ctx, expoID, z.ID, z.Name, z.Color, i); err != nil {
			fatal(log, "upsert zone", err)
		}
	}
	fmt.Printf("seed: %d zones\n", len(zones))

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

	// 4) Floor plan + booths. The stored spec wins (operators may have edited
	// it in /admin/floorplan); the default is only written on first run.
	spec := venue.DefaultSpec()
	if raw, err := deps.Venue.GetFloorplanSpec(ctx, expoID); err == nil {
		if s, perr := venue.ParseSpec(raw); perr == nil {
			spec = s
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
