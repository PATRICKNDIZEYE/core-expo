// Seed populates zones, categories, subcategories and booths with values
// mirrored from the YoGuide venue plan. Also creates a demo admin user if
// one doesn't exist. Safe to re-run — everything uses UPSERT.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/config"
	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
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

// One block per zone: (rows, seats per row, booth width in metres).
type blockSpec struct {
	Zone    string
	Rows    int
	Seats   int
	SizeM   float64
}

var blocks = []blockSpec{
	{"A", 6, 12, 6},   // 6m country pavilions, ~72
	{"B", 4, 30, 3},   // 3m stands in dense rows, 120
	{"C", 4, 30, 3},   // 120
	{"D", 4, 22, 3},   // 88
	{"E", 4, 22, 3},   // 88
	{"F", 2, 18, 3},   // 36 international strip
	{"G", 8, 6, 6},    // 48 government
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

	// 1) Zones
	for i, z := range zones {
		if err := deps.Venue.UpsertZone(ctx, z.ID, z.Name, z.Color, i); err != nil {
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
		if _, err := deps.Venue.UpsertSubcategory(ctx, s.ZoneID, catByName[s.Category], s.Slug, s.Label, s.Keyword); err != nil {
			fatal(log, "upsert subcat", err)
		}
	}
	fmt.Printf("seed: %d subcategories\n", len(subcats))

	// 4) Booths — a simple grid per zone using code Z-row-seat.
	// Coords are nominal (row*sizeM, seat*sizeM); operators can adjust later.
	total := 0
	for _, blk := range blocks {
		for row := 1; row <= blk.Rows; row++ {
			for seat := 1; seat <= blk.Seats; seat++ {
				code := fmt.Sprintf("%s-%d-%d", blk.Zone, row, seat)
				x0 := float64(seat-1) * blk.SizeM
				y0 := float64(row-1) * blk.SizeM
				x1 := x0 + blk.SizeM
				y1 := y0 + blk.SizeM
				b := domain.Booth{
					Code: code, ZoneID: blk.Zone,
					RowNum: row, SeatNum: seat,
					X0: x0, Y0: y0, X1: x1, Y1: y1,
					DoorX: (x0 + x1) / 2, DoorY: y0,
				}
				if _, err := deps.Venue.UpsertBooth(ctx, b); err != nil {
					fatal(log, "upsert booth", err)
				}
				total++
			}
		}
	}
	fmt.Printf("seed: %d booths\n", total)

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
			if _, err := deps.Users.Create(ctx, email, hash, domain.RoleAdmin, "Organiser", ""); err != nil {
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
