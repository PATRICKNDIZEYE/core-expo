package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/venue"
)

// maxBooths caps how many booths one plan may generate — protects the DB and
// the SVG from a fat-fingered "boothW: 0.1"-style edit.
const maxBooths = 5000

// ---------- GET /admin/floorplan ----------

type floorplanData struct {
	SpecJSON    string // current spec, inlined for the Alpine editor
	DefaultJSON string // factory default, for the reset button
	ViewBox     string
	AspectRatio string
	Scene       string // scene + ghost booths for the initial preview
	BoothCount  int
	Zones       []domain.Zone
}

func (d *Deps) AdminFloorplan(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	expo := d.Expo(r)
	spec := d.floorplanSpec(ctx, expo.ID)
	zones, _ := d.DB.Venue.ListZones(ctx, expo.ID)
	booths := venue.GenerateBooths(spec)

	// The "reset" spec matches what a fresh expo would get: the real Gikondo
	// plan for RITF, a blank canvas for everything else.
	def := venue.BlankSpec()
	if expo.ID == "ritf" {
		def = venue.RitfSpec()
	}
	if expo.ID == "agrishow" {
		def = venue.AgriSpec()
	}
	specJSON, _ := json.Marshal(spec) // json.Marshal HTML-escapes <>&, safe to inline
	defJSON, _ := json.Marshal(def)
	vbX, vbY, vbW, vbH := venue.ViewBox(spec, 10)

	d.RenderApp(w, r, "admin_floorplan", "Plan editor", floorplanData{
		SpecJSON:    string(specJSON),
		DefaultJSON: string(defJSON),
		ViewBox:     fmt.Sprintf("%.1f %.1f %.1f %.1f", vbX, vbY, vbW, vbH),
		AspectRatio: fmt.Sprintf("%.1f / %.1f", vbW, vbH),
		Scene:       d.renderScene(expo.ID, spec, zones, strings.ToUpper(expo.ShortName)+" · PLAN PREVIEW") + renderGhostBooths(booths),
		BoothCount:  len(booths),
		Zones:       zones,
	})
}

// ---------- POST /admin/floorplan/preview ----------

// AdminFloorplanPreview renders a posted (unsaved) spec as an SVG fragment so
// the editor shows every change live. Nothing is persisted.
func (d *Deps) AdminFloorplanPreview(w http.ResponseWriter, r *http.Request) {
	spec, err := parseSpecForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	booths := venue.GenerateBooths(spec)
	if len(booths) > maxBooths {
		http.Error(w, fmt.Sprintf("plan generates %d booths (max %d)", len(booths), maxBooths), http.StatusUnprocessableEntity)
		return
	}
	expo := d.Expo(r)
	zones, _ := d.DB.Venue.ListZones(r.Context(), expo.ID)
	vbX, vbY, vbW, vbH := venue.ViewBox(spec, 10)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Booth-Count", strconv.Itoa(len(booths)))
	w.Header().Set("X-View-Box", fmt.Sprintf("%.1f %.1f %.1f %.1f", vbX, vbY, vbW, vbH))
	_, _ = io.WriteString(w, d.renderScene(expo.ID, spec, zones, strings.ToUpper(expo.ShortName)+" · PLAN PREVIEW")+renderGhostBooths(booths))
}

// ---------- POST /admin/floorplan ----------

// AdminFloorplanSave persists the spec and reconciles the booths table with
// it. Booth codes are stable, so existing statuses and exhibitor assignments
// survive; stale unassigned booths are removed.
func (d *Deps) AdminFloorplanSave(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	spec, err := parseSpecForm(r)
	if err != nil {
		d.RedirectFlash(w, r, "/admin/floorplan", "Invalid plan: "+err.Error())
		return
	}
	expoID := d.Expo(r).ID
	zones, _ := d.DB.Venue.ListZones(ctx, expoID)
	known := make(map[string]bool, len(zones))
	for _, z := range zones {
		known[z.ID] = true
	}
	for _, b := range spec.Blocks {
		if !known[b.Zone] {
			d.RedirectFlash(w, r, "/admin/floorplan", "Unknown zone "+b.Zone+" — zones must exist before you place blocks in them")
			return
		}
	}
	booths := venue.GenerateBooths(spec)
	if len(booths) == 0 {
		d.RedirectFlash(w, r, "/admin/floorplan", "Plan generates no booths — check block sizes")
		return
	}
	if len(booths) > maxBooths {
		d.RedirectFlash(w, r, "/admin/floorplan", fmt.Sprintf("Plan generates %d booths (max %d)", len(booths), maxBooths))
		return
	}
	raw, _ := json.Marshal(spec)
	if err := d.DB.Venue.SaveFloorplanSpec(ctx, expoID, raw); err != nil {
		d.Log.Error("floorplan save", "err", err)
		d.RedirectFlash(w, r, "/admin/floorplan", "Could not save the plan")
		return
	}
	up, del, err := d.DB.Venue.ApplyBooths(ctx, expoID, booths)
	if err != nil {
		d.Log.Error("floorplan apply booths", "err", err)
		d.RedirectFlash(w, r, "/admin/floorplan", "Plan saved, but booth regeneration failed")
		return
	}
	d.RedirectFlash(w, r, "/admin/floorplan", fmt.Sprintf("Plan saved: %d booths placed, %d removed", up, del))
}

// ---------- helpers ----------

func parseSpecForm(r *http.Request) (venue.Spec, error) {
	if err := r.ParseForm(); err != nil {
		return venue.Spec{}, fmt.Errorf("bad form")
	}
	raw := strings.TrimSpace(r.PostFormValue("spec"))
	if raw == "" {
		return venue.Spec{}, fmt.Errorf("missing spec")
	}
	if len(raw) > 512*1024 {
		return venue.Spec{}, fmt.Errorf("spec too large")
	}
	s, err := venue.ParseSpec([]byte(raw))
	if err != nil {
		return venue.Spec{}, fmt.Errorf("invalid JSON: %v", err)
	}
	if err := s.Validate(); err != nil {
		return venue.Spec{}, err
	}
	return s, nil
}

// renderGhostBooths draws the would-be booths of an unsaved spec in the same
// pale style as the reference design. Preview only — no HTMX, no ids.
func renderGhostBooths(booths []domain.Booth) string {
	var sb strings.Builder
	sb.WriteString(`<g id="ghost-booths">`)
	for _, b := range booths {
		zc, ok := zoneColors[b.ZoneID]
		if !ok {
			zc = "#8a7358"
		}
		w, h := b.X1-b.X0, b.Y1-b.Y0
		svgY := -(b.Y0 + h)
		pale := venue.Mix(zc, "#ffffff", 0.68)
		edge := venue.Mix(zc, "#000000", 0.28)
		sb.WriteString(fmt.Sprintf(
			`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="0.45" fill="%s" stroke="%s" stroke-width="0.24"/>`,
			b.X0+0.18, svgY+0.18, w-0.36, h-0.36, pale, edge))
		sb.WriteString(fmt.Sprintf(
			`<circle cx="%.2f" cy="%.2f" r="0.28" fill="%s" opacity="0.7"/>`,
			b.DoorX, -b.DoorY, edge))
		if w >= 2.4 && h >= 1.6 {
			sb.WriteString(fmt.Sprintf(
				`<text x="%.2f" y="%.2f" font-size="0.95" text-anchor="middle" dominant-baseline="central" fill="%s">%s</text>`,
				b.X0+w/2, svgY+h/2, venue.Mix(zc, "#000000", 0.45), escapeSVG(b.Code)))
		}
	}
	sb.WriteString(`</g>`)
	return sb.String()
}
