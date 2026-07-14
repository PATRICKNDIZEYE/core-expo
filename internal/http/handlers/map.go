package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// ---------- Public floor map ----------

type mapData struct {
	SVGTiles    []string
	ZoneLabels  []string
	Zones       []domain.Zone
	Counts      db.BoothCounts
	ViewBox     string
	AspectRatio string
	SearchJSON  string // JSON array for the client-side search index
	ZoneJSON    string // zone → booth codes, for the zone chips
	FocusCode   string // ?b=CODE deep link
}

func (d *Deps) MapPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	booths, err := d.DB.Venue.ListBoothsPlan(ctx)
	if err != nil {
		d.Log.Error("map list", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	zones, _ := d.DB.Venue.ListZones(ctx)
	counts, _ := d.DB.Venue.CountBooths(ctx)

	vbX, vbY, vbW, vbH := fitPlanViewBox(booths)
	tiles := make([]string, 0, len(booths))
	for _, b := range booths {
		tiles = append(tiles, renderPublicRect(b))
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
		SVGTiles:    tiles,
		ZoneLabels:  renderZoneLabels(booths, zones),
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
	b, err := d.DB.Venue.BoothWithExhibitorByCode(r.Context(), code)
	if err != nil {
		http.Error(w, "booth not found", http.StatusNotFound)
		return
	}
	var pub *domain.PublicExhibitor
	if b.ExhibitorName != nil {
		if e, err := d.DB.Exhibitors.PublicByBoothCode(r.Context(), code); err == nil {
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

// fitPlanViewBox computes a padded viewBox (flipped-y SVG coords) that
// contains every booth. Shared by the public map and the admin plan.
func fitPlanViewBox(booths []db.BoothPlanRow) (x, y, w, h float64) {
	minX, minY := 1e9, 1e9
	maxX, maxY := -1e9, -1e9
	for _, b := range booths {
		if b.X0 < minX {
			minX = b.X0
		}
		if b.Y0 < minY {
			minY = b.Y0
		}
		if b.X1 > maxX {
			maxX = b.X1
		}
		if b.Y1 > maxY {
			maxY = b.Y1
		}
	}
	if len(booths) == 0 {
		minX, minY, maxX, maxY = 0, 0, 100, 60
	}
	pad := 6.0
	w = (maxX + pad) - (minX - pad)
	h = (maxY + pad) - (minY - pad)
	// World y grows north; SVG y grows down, so the viewBox top is -(maxY+pad).
	return minX - pad, -(maxY + pad), w, h
}

// renderPublicRect draws one booth for visitors: occupied booths take their
// zone's colour, free booths stay white, reserved/blocked go muted. Every
// tile opens the public booth card via HTMX.
func renderPublicRect(b db.BoothPlanRow) string {
	w := b.X1 - b.X0
	h := b.Y1 - b.Y0
	svgY := -(b.Y0 + h)

	zc, ok := zoneColors[b.ZoneID]
	if !ok {
		zc = "#d96e34"
	}
	fill, fillOp, stroke := "#ffffff", "1", "#b3a184"
	dash := ""
	if b.ExhibitorName != nil {
		fill, fillOp, stroke = zc, "0.28", zc
	} else if b.Status == "reserved" || b.Status == "blocked" {
		fill, fillOp, stroke = "#efe6d2", "1", "#cbbb9b"
		dash = ` stroke-dasharray="0.5 0.35"`
	}

	title := b.Code
	if b.ExhibitorName != nil {
		title += " · " + *b.ExhibitorName
	}

	label := ""
	if w >= 2.4 && h >= 1.6 {
		fs := 0.75
		if w >= 5 {
			fs = 1.0
		}
		label = fmt.Sprintf(
			`<text x="%.2f" y="%.2f" font-size="%.2f" font-weight="700" fill="#5c4a33"
			       text-anchor="middle" dominant-baseline="central" pointer-events="none">%s</text>`,
			b.X0+w/2, svgY+h/2, fs, escapeSVG(b.Code),
		)
	}

	return fmt.Sprintf(
		`<g id="tile-%s" class="tile" data-code="%s" data-zone="%s"
		    hx-get="/map/%s/card" hx-target="#map-card" hx-swap="innerHTML"
		    style="cursor:pointer">
		  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="0.4"
		        fill="%s" fill-opacity="%s" stroke="%s" stroke-width="0.15"%s>
		    <title>%s</title>
		  </rect>%s
		</g>`,
		b.Code, b.Code, b.ZoneID,
		b.Code,
		b.X0, svgY, w, h,
		fill, fillOp, stroke, dash,
		escapeSVG(title), label,
	)
}

// renderZoneLabels emits one large watermark letter per zone, centred on the
// zone's bounding box, so visitors can orient themselves at any zoom level.
func renderZoneLabels(booths []db.BoothPlanRow, zones []domain.Zone) []string {
	type bbox struct{ x0, y0, x1, y1 float64; ok bool }
	boxes := map[string]*bbox{}
	for _, b := range booths {
		bb, exists := boxes[b.ZoneID]
		if !exists {
			bb = &bbox{x0: 1e9, y0: 1e9, x1: -1e9, y1: -1e9}
			boxes[b.ZoneID] = bb
		}
		bb.ok = true
		if b.X0 < bb.x0 {
			bb.x0 = b.X0
		}
		if b.Y0 < bb.y0 {
			bb.y0 = b.Y0
		}
		if b.X1 > bb.x1 {
			bb.x1 = b.X1
		}
		if b.Y1 > bb.y1 {
			bb.y1 = b.Y1
		}
	}
	out := make([]string, 0, len(boxes))
	for _, z := range zones {
		bb := boxes[z.ID]
		if bb == nil || !bb.ok {
			continue
		}
		fs := (bb.y1 - bb.y0) * 0.6
		if m := (bb.x1 - bb.x0) * 0.35; m < fs {
			fs = m
		}
		if fs < 4 {
			fs = 4
		}
		zc, ok := zoneColors[z.ID]
		if !ok {
			zc = "#d96e34"
		}
		out = append(out, fmt.Sprintf(
			`<text x="%.2f" y="%.2f" font-size="%.1f" font-weight="900" fill="%s" fill-opacity="0.14"
			       text-anchor="middle" dominant-baseline="central" pointer-events="none">%s</text>`,
			(bb.x0+bb.x1)/2, -(bb.y0+bb.y1)/2, fs, zc, escapeSVG(z.ID),
		))
	}
	return out
}
