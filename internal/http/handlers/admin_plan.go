package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// Named colours for booth status, mirrored in the SVG rects and the panel.
// Kept in one place so the two views stay in sync.
var statusColor = map[string]struct {
	Fill, Stroke, Ink string
}{
	"available": {Fill: "#ffffff", Stroke: "#b3a184", Ink: "#8a7358"},
	"assigned":  {Fill: "#ddebe2", Stroke: "#2f6b4f", Ink: "#24523d"},
	"reserved":  {Fill: "#f9ecd2", Stroke: "#b7791f", Ink: "#8a5a15"},
	"blocked":   {Fill: "#fbe0d5", Stroke: "#c2410c", Ink: "#9a3412"},
}

var zoneColors = map[string]string{
	"A": "#c75b39", "B": "#c98a2d", "C": "#4f9153", "D": "#7fa04c",
	"E": "#8a6fb3", "F": "#d9a03f", "G": "#a86b7e",
}

// ---------- Plan page ----------

type planData struct {
	SVGTiles     []string // pre-rendered <g> for every booth
	Zones        []domain.Zone
	Statuses     []string
	Counts       db.BoothCounts
	ViewBoxX     float64
	ViewBoxY     float64
	ViewBoxW     float64
	ViewBoxH     float64
	ViewBox      string
	AspectRatio  string
	Statuses2    []struct{ Key, Label, Fill string }
}

func (d *Deps) AdminBoothsPlan(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	booths, err := d.DB.Venue.ListBoothsPlan(ctx)
	if err != nil {
		d.Log.Error("plan list", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	zones, _ := d.DB.Venue.ListZones(ctx)
	counts, _ := d.DB.Venue.CountBooths(ctx)

	// Compute a viewBox that fits every booth, with a small margin.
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
	w0 := (maxX + pad) - (minX - pad)
	h0 := (maxY + pad) - (minY - pad)
	// SVG y increases downward; world y increases north. Render y-flipped so
	// north points up on screen. The viewBox is expressed in flipped coords.
	vbX, vbY, vbW, vbH := minX-pad, -(maxY + pad), w0, h0
	viewBox := fmt.Sprintf("%.1f %.1f %.1f %.1f", vbX, vbY, vbW, vbH)
	aspect := fmt.Sprintf("%.1f / %.1f", w0, h0)

	tiles := make([]string, 0, len(booths))
	for _, b := range booths {
		tiles = append(tiles, renderPlanRect(planRectFromRow(b), false))
	}

	statuses := []struct{ Key, Label, Fill string }{
		{"available", "Available", statusColor["available"].Fill},
		{"assigned", "Assigned", statusColor["assigned"].Fill},
		{"reserved", "Reserved", statusColor["reserved"].Fill},
		{"blocked", "Blocked", statusColor["blocked"].Fill},
	}
	d.RenderApp(w, r, "admin_booths_plan", "Floor plan", planData{
		SVGTiles:    tiles,
		Zones:       zones,
		Counts:      counts,
		Statuses:    []string{"available", "reserved", "assigned", "blocked"},
		Statuses2:   statuses,
		ViewBoxX:    vbX,
		ViewBoxY:    vbY,
		ViewBoxW:    vbW,
		ViewBoxH:    vbH,
		ViewBox:     viewBox,
		AspectRatio: aspect,
	})
}

// ---------- Side panel (HTMX target) ----------

type boothPanelData struct {
	B             db.BoothWithExhibitor
	Exhibitors    []db.AssignableExhibitor
	Statuses      []string
	StatusColor   map[string]struct{ Fill, Stroke, Ink string }
	SVGReplace    string // pre-rendered rect for out-of-band swap
	FlashOK       string
	FlashErr      string
}

func (d *Deps) AdminBoothPanel(w http.ResponseWriter, r *http.Request) {
	d.renderPanel(w, r, chi.URLParam(r, "code"), "", "")
}

// renderPanel is shared by GET (open panel) and POST handlers (mutations).
// It always emits the panel HTML and an out-of-band SVG rect update so the
// floor-plan tile recolours in place after status/assign changes.
func (d *Deps) renderPanel(w http.ResponseWriter, r *http.Request, code, flashOK, flashErr string) {
	code = strings.ToUpper(strings.TrimSpace(code))
	b, err := d.DB.Venue.BoothWithExhibitorByCode(r.Context(), code)
	if err != nil {
		http.Error(w, "booth not found", http.StatusNotFound)
		return
	}
	exhibitors, _ := d.DB.Venue.ListAssignableExhibitors(r.Context())

	// Pre-render the SVG replacement (out-of-band swap target).
	svgRect := renderPlanRect(planRectFromWithExhibitor(b), true /*oob*/)

	d.Render(w, r, "admin_booth_panel", "Booth "+code, boothPanelData{
		B:           b,
		Exhibitors:  exhibitors,
		Statuses:    []string{"available", "reserved", "assigned", "blocked"},
		StatusColor: statusColor,
		SVGReplace:  svgRect,
		FlashOK:     flashOK,
		FlashErr:    flashErr,
	})
}

// ---------- POST /admin/booths/{code}/status ----------

// AdminBoothStatusFromPlan handles both the list-view form submit (redirect)
// and the plan-view HTMX call (return updated panel + oob rect).
func (d *Deps) AdminBoothStatusFromPlan(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	status := strings.ToLower(r.PostFormValue("status"))
	if _, ok := statusColor[status]; !ok {
		http.Error(w, "bad status", 400)
		return
	}
	if err := d.DB.Venue.SetBoothStatus(r.Context(), code, status); err != nil {
		d.Log.Error("booth status", "err", err)
		if r.Header.Get("HX-Request") == "true" {
			d.renderPanel(w, r, code, "", "Update failed")
			return
		}
		http.Redirect(w, r, "/admin/booths?flash=Update+failed", http.StatusSeeOther)
		return
	}
	// If moving away from 'assigned', clear the exhibitor link so state stays
	// consistent (an "assigned" status with no exhibitor is confusing).
	if status != "assigned" {
		_ = d.DB.Venue.UnassignBoothByCode(r.Context(), code)
	}
	if r.Header.Get("HX-Request") == "true" {
		d.renderPanel(w, r, code, "Status updated", "")
		return
	}
	http.Redirect(w, r, "/admin/booths?flash=Updated", http.StatusSeeOther)
}

// ---------- POST /admin/booths/{code}/assign ----------

func (d *Deps) AdminBoothAssign(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	exhIDStr := strings.TrimSpace(r.PostFormValue("exhibitor_id"))

	if exhIDStr == "" {
		// Empty selection = clear assignment.
		if err := d.DB.Venue.UnassignBoothByCode(r.Context(), code); err != nil {
			d.Log.Error("unassign", "err", err)
			d.renderPanel(w, r, code, "", "Could not unassign")
			return
		}
		_ = d.DB.Venue.SetBoothStatus(r.Context(), code, "available")
		d.renderPanel(w, r, code, "Cleared", "")
		return
	}

	id, err := uuid.Parse(exhIDStr)
	if err != nil {
		d.renderPanel(w, r, code, "", "Invalid exhibitor id")
		return
	}
	booth, err := d.DB.Venue.BoothByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			http.Error(w, "booth not found", 404)
			return
		}
		http.Error(w, "server error", 500)
		return
	}
	if err := d.DB.Exhibitors.AssignBooth(r.Context(), id, booth.ID); err != nil {
		d.Log.Error("assign", "err", err)
		d.renderPanel(w, r, code, "", "Assignment failed")
		return
	}
	_ = d.DB.Venue.SetBoothStatus(r.Context(), code, "assigned")
	d.renderPanel(w, r, code, "Assigned", "")
}

// ---------- SVG helpers ----------

type planRect struct {
	Code   string
	Zone   string
	X0, Y0 float64
	W, H   float64
	Status string
	Label  string
}

func planRectFromWithExhibitor(b db.BoothWithExhibitor) planRect {
	label := b.Code
	if b.ExhibitorName != nil {
		label = *b.ExhibitorName
	}
	return planRect{
		Code:   b.Code,
		Zone:   b.ZoneID,
		X0:     b.X0,
		Y0:     b.Y0,
		W:      b.X1 - b.X0,
		H:      b.Y1 - b.Y0,
		Status: b.Status,
		Label:  label,
	}
}

func planRectFromRow(r db.BoothPlanRow) planRect {
	label := r.Code
	if r.ExhibitorName != nil {
		label = *r.ExhibitorName
	}
	return planRect{
		Code:   r.Code,
		Zone:   r.ZoneID,
		X0:     r.X0,
		Y0:     r.Y0,
		W:      r.X1 - r.X0,
		H:      r.Y1 - r.Y0,
		Status: r.Status,
		Label:  label,
	}
}

// renderPlanRect produces a <g> for one booth. When oob=true it includes the
// HTMX out-of-band swap marker so mutation responses can atomically recolour
// the tile without a page reload.
func renderPlanRect(p planRect, oob bool) string {
	c, ok := statusColor[p.Status]
	if !ok {
		c = statusColor["available"]
	}
	oobAttr := ""
	if oob {
		oobAttr = ` hx-swap-oob="outerHTML"`
	}
	// Convert world (y-up) to SVG (y-down): top edge is -Y1.
	svgY := -(p.Y0 + p.H)
	return fmt.Sprintf(
		`<g id="tile-%s" class="tile" data-code="%s"%s
		    hx-get="/admin/booths/%s/panel" hx-target="#booth-panel" hx-swap="innerHTML"
		    style="cursor:pointer">
		  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="0.4"
		        fill="%s" stroke="%s" stroke-width="0.15">
		    <title>%s · %s (%s)</title>
		  </rect>
		</g>`,
		p.Code, p.Code, oobAttr,
		p.Code,
		p.X0, svgY, p.W, p.H,
		c.Fill, c.Stroke,
		p.Code, escapeSVG(p.Label), p.Status,
	)
}

// escapeSVG escapes the small set of characters that would break an SVG <title>.
func escapeSVG(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}