package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/http/view"
	"github.com/patrickndizeye/expo-hub/internal/venue"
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
	// Legacy RITF A..G (kept while any old-layout booths survive with an
	// exhibitor assigned).
	"A": "#c75b39", "B": "#c98a2d", "C": "#4f9153", "D": "#7fa04c",
	"E": "#8a6fb3", "F": "#d9a03f", "G": "#a86b7e",
	// RITF (Gikondo ground) — the real zones off the PSF plan legend.
	"PA": "#f57b17", "PL": "#3c4ca8", "GD": "#dac710", "SS": "#8f188f",
	"H1": "#fab66c", "H2": "#cb581e", "P1": "#a06425", "P2": "#e5a0d5",
	"IN": "#f1491c", "SV": "#c3309f", "AG": "#aea3d9", "PE": "#ad7ac4",
	"GT": "#9b9a9a", "FB": "#b2db18", "KC": "#5aa5df", "RC": "#ca9c83",
	// AgriShow (Mulindi ground) — prefixed AA/AB/AL/AH so they can't collide
	// with the two-letter RITF codes above; colors match the real MINAGRI plan.
	"AA": "#3f8f4f", "AB": "#7fa04c", "AL": "#c98a2d", "AH": "#4f7fa3",
	"AD": "#7d5ba6", // demonstration plots (bookable)
}

// ---------- Plan page ----------

type planData struct {
	Scene        string   // illustrated venue backdrop (SVG markup)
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
	expo := d.Expo(r)
	booths, err := d.DB.Venue.ListBoothsPlan(ctx, expo.ID)
	if err != nil {
		d.Log.Error("plan list", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	zones, _ := d.DB.Venue.ListZones(ctx, expo.ID)
	counts, _ := d.DB.Venue.CountBooths(ctx, expo.ID)

	spec := d.floorplanSpec(ctx, expo.ID)
	vbX, vbY, vbW, vbH := venue.ViewBox(spec, 10)
	viewBox := fmt.Sprintf("%.1f %.1f %.1f %.1f", vbX, vbY, vbW, vbH)
	aspect := fmt.Sprintf("%.1f / %.1f", vbW, vbH)

	overArt := sitePlanExpo(expo.ID)
	tiles := make([]string, 0, len(booths))
	for _, b := range booths {
		tiles = append(tiles, renderPlanRect(planRectFromRow(b), false, overArt))
	}

	statuses := []struct{ Key, Label, Fill string }{
		{"available", "Available", statusColor["available"].Fill},
		{"assigned", "Assigned", statusColor["assigned"].Fill},
		{"reserved", "Reserved", statusColor["reserved"].Fill},
		{"blocked", "Blocked", statusColor["blocked"].Fill},
	}
	d.RenderApp(w, r, "admin_booths_plan", "Floor plan", planData{
		Scene:       d.renderScene(expo.ID, spec, zones, strings.ToUpper(expo.ShortName)+" · FLOOR PLAN"),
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
	ExhibitorOpts []view.Option
	SelectedExh   string // current exhibitor id as text ("" = unassigned)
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
	expoID := d.Expo(r).ID
	b, err := d.DB.Venue.BoothWithExhibitorByCode(r.Context(), expoID, code)
	if err != nil {
		http.Error(w, "booth not found", http.StatusNotFound)
		return
	}
	exhibitors, _ := d.DB.Venue.ListAssignableExhibitors(r.Context(), expoID)

	cur := ""
	if b.ExhibitorID != nil {
		cur = b.ExhibitorID.String()
	}
	opts := make([]view.Option, 0, len(exhibitors))
	for _, ax := range exhibitors {
		label := ax.Name
		if !ax.Approved {
			label += " · pending approval"
		}
		if ax.Assigned && ax.ID != cur {
			label += " · assigned elsewhere"
		}
		opts = append(opts, view.Option{Value: ax.ID, Label: label})
	}

	// Pre-render the SVG replacement (out-of-band swap target).
	svgRect := renderPlanRect(planRectFromWithExhibitor(b), true /*oob*/, sitePlanExpo(expoID))

	d.Render(w, r, "admin_booth_panel", "Booth "+code, boothPanelData{
		B:             b,
		ExhibitorOpts: opts,
		SelectedExh:   cur,
		Statuses:      []string{"available", "reserved", "assigned", "blocked"},
		StatusColor:   statusColor,
		SVGReplace:    svgRect,
		FlashOK:       flashOK,
		FlashErr:      flashErr,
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
	expoID := d.Expo(r).ID
	if err := d.DB.Venue.SetBoothStatus(r.Context(), expoID, code, status); err != nil {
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
		_ = d.DB.Venue.UnassignBoothByCode(r.Context(), expoID, code)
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
	expoID := d.Expo(r).ID

	if exhIDStr == "" {
		// Empty selection = clear assignment.
		if err := d.DB.Venue.UnassignBoothByCode(r.Context(), expoID, code); err != nil {
			d.Log.Error("unassign", "err", err)
			d.renderPanel(w, r, code, "", "Could not unassign")
			return
		}
		_ = d.DB.Venue.SetBoothStatus(r.Context(), expoID, code, "available")
		d.renderPanel(w, r, code, "Cleared", "")
		return
	}

	id, err := uuid.Parse(exhIDStr)
	if err != nil {
		d.renderPanel(w, r, code, "", "Invalid exhibitor id")
		return
	}
	booth, err := d.DB.Venue.BoothByCode(r.Context(), expoID, code)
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
	_ = d.DB.Venue.SetBoothStatus(r.Context(), expoID, code, "assigned")
	d.renderPanel(w, r, code, "Assigned", "")
}

// ---------- POST /admin/booths/{code}/geometry ----------

// AdminBoothGeometry persists a move/resize from the plan editor. Values are
// venue metres (y up); the door is recomputed as the middle of the south edge.
func (d *Deps) AdminBoothGeometry(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	parse := func(k string) (float64, error) {
		return strconv.ParseFloat(strings.TrimSpace(r.PostFormValue(k)), 64)
	}
	x0, e1 := parse("x0")
	y0, e2 := parse("y0")
	x1, e3 := parse("x1")
	y1, e4 := parse("y1")
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		http.Error(w, "bad coords", 400)
		return
	}
	wm, hm := x1-x0, y1-y0
	if wm < 1 || hm < 1 || wm > 60 || hm > 60 ||
		x0 < -500 || y0 < -500 || x1 > 2000 || y1 > 2000 {
		http.Error(w, "out of range", 400)
		return
	}
	if err := d.DB.Venue.UpdateBoothGeometry(r.Context(), d.Expo(r).ID, code, x0, y0, x1, y1); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			http.Error(w, "booth not found", 404)
			return
		}
		d.Log.Error("booth geometry", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
//
// overArt: the expo embeds its real site plan, which already draws and numbers
// every stand — available booths become near-invisible hit areas (an opaque
// white tile would hide the artwork) and only status-coloured booths get a
// translucent wash plus their code label.
func renderPlanRect(p planRect, oob, overArt bool) string {
	c, ok := statusColor[p.Status]
	if !ok {
		c = statusColor["available"]
	}
	oobAttr := ""
	if oob {
		oobAttr = ` hx-swap-oob="outerHTML"`
	}
	fillAttr := fmt.Sprintf(`fill="%s"`, c.Fill)
	if overArt {
		if p.Status == "available" {
			fillAttr = `fill="transparent"`
		} else {
			fillAttr = fmt.Sprintf(`fill="%s" fill-opacity="0.78"`, c.Fill)
		}
	}
	// Convert world (y-up) to SVG (y-down): top edge is -Y1.
	svgY := -(p.Y0 + p.H)
	label := ""
	if p.W >= 2.4 && p.H >= 1.6 && !(overArt && p.Status == "available") {
		label = fmt.Sprintf(
			`<text x="%.2f" y="%.2f" font-size="0.7" font-weight="700" fill="%s"
			       text-anchor="middle" dominant-baseline="central" pointer-events="none">%s</text>`,
			p.X0+p.W/2, svgY+p.H/2, c.Ink, escapeSVG(p.Code),
		)
	}
	return fmt.Sprintf(
		`<g id="tile-%s" class="tile" data-code="%s"%s
		    hx-get="/admin/booths/%s/panel" hx-target="#booth-panel" hx-swap="innerHTML"
		    style="cursor:pointer">
		  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="0.4"
		        %s stroke="%s" stroke-width="0.15">
		    <title>%s · %s (%s)</title>
		  </rect>%s
		</g>`,
		p.Code, p.Code, oobAttr,
		p.Code,
		p.X0, svgY, p.W, p.H,
		fillAttr, c.Stroke,
		p.Code, escapeSVG(p.Label), p.Status, label,
	)
}

// escapeSVG escapes the small set of characters that would break an SVG <title>.
func escapeSVG(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}