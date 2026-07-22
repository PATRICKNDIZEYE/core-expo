package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/venue"
)

// ---------- Public floor map ----------

type mapData struct {
	Scene       string // illustrated venue backdrop (SVG markup)
	SVGTiles    []string
	Zones       []domain.Zone
	Counts      db.BoothCounts
	ViewBox     string
	AspectRatio string
	SearchJSON  string // JSON array for the client-side search index
	ZoneJSON    string // zone → booth codes, for the zone chips
	FocusCode   string // ?b=CODE deep link
}

// floorplanSpec loads the saved spec, falling back to the built-in RITF
// default (or a blank canvas for other expos) when the floor plan was never
// saved or the stored JSON is corrupt.
func (d *Deps) floorplanSpec(ctx context.Context, expoID string) venue.Spec {
	if raw, err := d.DB.Venue.GetFloorplanSpec(ctx, expoID); err == nil {
		if s, err := venue.ParseSpec(raw); err == nil {
			return s
		}
		d.Log.Error("floorplan spec unparseable, using default", "expo", expoID)
	}
	if expoID == "ritf" {
		return venue.RitfSpec()
	}
	if expoID == "agrishow" {
		return venue.AgriSpec()
	}
	return venue.BlankSpec()
}

// sitePlanExpo reports whether the expo embeds a real site-plan backdrop
// whose artwork already draws (and numbers) every stand.
func sitePlanExpo(expoID string) bool {
	return expoID == "ritf" || expoID == "agrishow"
}

// renderScene picks the backdrop for an expo. RITF and AgriShow embed their
// real site-plan SVGs (the same artwork the public yoguide app shows), while
// every other expo uses the procedural illustrated Scene(). Both the public
// map and the CMS floor-plan editor go through here so they never diverge.
func (d *Deps) renderScene(expoID string, spec venue.Spec, zones []domain.Zone, title string) string {
	if expoID == "ritf" {
		return venue.RitfScene(title)
	}
	if expoID == "agrishow" {
		return venue.AgriScene(title)
	}
	return venue.Scene(spec, zones, title)
}

func (d *Deps) MapPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	expo := d.Expo(r)
	booths, err := d.DB.Venue.ListBoothsPlan(ctx, expo.ID)
	if err != nil {
		d.Log.Error("map list", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	zones, _ := d.DB.Venue.ListZones(ctx, expo.ID)
	counts, _ := d.DB.Venue.CountBooths(ctx, expo.ID)

	spec := d.floorplanSpec(ctx, expo.ID)
	vbX, vbY, vbW, vbH := venue.ViewBox(spec, 10)
	// Expos with a real site-plan backdrop get transparent hit-tiles so the
	// artwork (which already draws every stand) shows through.
	overArt := sitePlanExpo(expo.ID)
	tiles := make([]string, 0, len(booths))
	for _, b := range booths {
		tiles = append(tiles, renderPublicRect(b, d.Base(r), overArt))
	}

	// Search index: every booth; occupied ones carry the exhibitor name.
	type item struct {
		C string `json:"c"`
		N string `json:"n"`
		Z string `json:"z"`
	}
	idx := make([]item, 0, len(booths))
	zoneCodes := make(map[string][]string, len(zones))
	for _, b := range booths {
		name := ""
		if b.ExhibitorName != nil {
			name = *b.ExhibitorName
		}
		idx = append(idx, item{C: b.Code, N: strings.ToLower(name), Z: b.ZoneID})
		zoneCodes[b.ZoneID] = append(zoneCodes[b.ZoneID], b.Code)
	}
	idxJSON, _ := json.Marshal(idx) // json.Marshal HTML-escapes <>&, safe to inline
	zoneJSON, _ := json.Marshal(zoneCodes)

	focus := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("b")))

	d.Render(w, r, "map", "map.title", mapData{
		Scene:       d.renderScene(expo.ID, spec, zones, strings.ToUpper(expo.ShortName)+" · VISITOR MAP"),
		SVGTiles:    tiles,
		Zones:       zones,
		Counts:      counts,
		ViewBox:     fmt.Sprintf("%.1f %.1f %.1f %.1f", vbX, vbY, vbW, vbH),
		AspectRatio: fmt.Sprintf("%.1f / %.1f", vbW, vbH),
		SearchJSON:  string(idxJSON),
		ZoneJSON:    string(zoneJSON),
		FocusCode:   focus,
	})
}

// ---------- Booth card (HTMX bottom sheet) ----------

type mapCardData struct {
	B         db.BoothWithExhibitor
	E         *domain.PublicExhibitor
	SizeLabel string
}

func (d *Deps) MapBoothCard(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))
	expo := d.Expo(r)
	b, err := d.DB.Venue.BoothWithExhibitorByCode(r.Context(), expo.ID, code)
	if err != nil {
		http.Error(w, "booth not found", http.StatusNotFound)
		return
	}
	var pub *domain.PublicExhibitor
	if b.ExhibitorName != nil {
		if e, err := d.DB.Exhibitors.PublicByBoothCode(r.Context(), expo.ID, code); err == nil {
			pub = &e
		} else if !errors.Is(err, db.ErrNotFound) {
			d.Log.Error("map card exhibitor", "err", err)
		}
	}
	d.Render(w, r, "map_booth_card", "Booth "+code, mapCardData{
		B:         b,
		E:         pub,
		SizeLabel: fmt.Sprintf("%.0f × %.0f m", b.X1-b.X0, b.Y1-b.Y0),
	})
}

// ---------- SVG helpers ----------

// renderPublicRect draws one booth for visitors in the illustrated-scene
// style: occupied booths take a pale wash of their zone colour, free booths
// stay white, reserved/blocked go muted. A small dot marks the door. Every
// tile opens the public booth card via HTMX.
//
// overArt: the expo embeds its real site plan, which already draws every
// stand — free booths become transparent hit areas (a wash would hide the
// artwork) and labels are skipped (the plan carries its own numbering).
func renderPublicRect(b db.BoothPlanRow, base string, overArt bool) string {
	const inset = 0.18
	w := b.X1 - b.X0
	h := b.Y1 - b.Y0
	svgY := -(b.Y0 + h)

	zc, ok := zoneColors[b.ZoneID]
	if !ok {
		zc = "#d96e34"
	}
	edge := venue.Mix(zc, "#000000", 0.28)
	fill, stroke := "#ffffff", edge
	dash := ""
	if overArt {
		fill = "transparent"
	}
	if b.ExhibitorName != nil {
		fill = venue.Mix(zc, "#ffffff", 0.62)
		if overArt {
			dash = ` fill-opacity="0.6"`
		}
	} else if b.Status == "reserved" || b.Status == "blocked" {
		fill, stroke = "#efe6d2", "#cbbb9b"
		dash = ` stroke-dasharray="0.5 0.35"`
		if overArt {
			dash += ` fill-opacity="0.6"`
		}
	}

	title := b.Code
	if b.ExhibitorName != nil {
		title += " · " + *b.ExhibitorName
	}

	label := ""
	if !overArt && w >= 2.4 && h >= 1.6 {
		fs := 0.85
		if w >= 5 {
			fs = 1.1
		}
		label = fmt.Sprintf(
			`<text x="%.2f" y="%.2f" font-size="%.2f" font-weight="700" fill="%s"
			       text-anchor="middle" dominant-baseline="central" pointer-events="none">%s</text>`,
			b.X0+w/2, svgY+h/2, fs, venue.Mix(zc, "#000000", 0.45), escapeSVG(b.Code),
		)
	}

	return fmt.Sprintf(
		`<g id="tile-%s" class="tile" data-code="%s" data-zone="%s"
		    hx-get="%s/map/%s/card" hx-target="#map-card" hx-swap="innerHTML"
		    style="cursor:pointer">
		  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="0.45" pointer-events="all"
		        fill="%s" stroke="%s" stroke-width="0.24"%s>
		    <title>%s</title>
		  </rect>
		  <circle cx="%.2f" cy="%.2f" r="0.28" fill="%s" opacity="0.7" pointer-events="none"/>%s
		</g>`,
		b.Code, b.Code, b.ZoneID,
		base, b.Code,
		b.X0+inset, svgY+inset, w-2*inset, h-2*inset,
		fill, stroke, dash,
		escapeSVG(title),
		b.DoorX, -b.DoorY, edge, label,
	)
}
