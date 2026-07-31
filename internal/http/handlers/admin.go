package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/patrickndizeye/expo-hub/internal/auth"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

func (d *Deps) AdminImpersonate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", 400)
		return
	}
	row, err := d.DB.Exhibitors.AdminOne(r.Context(), id)
	if err != nil {
		http.Error(w, "exhibitor not found", 404)
		return
	}
	u, err := d.DB.Users.ByID(r.Context(), row.UserID)
	if err != nil || u.Role != domain.RoleExhibitor {
		http.Error(w, "exhibitor account not found", 404)
		return
	}
	adminCookie, err := r.Cookie(auth.SessionCookieName)
	if err != nil {
		http.Error(w, "admin session missing", 401)
		return
	}
	auth.SetAdminSessionCookie(w, adminCookie.Value, requestSecure(r))
	if err := d.issueSession(w, r, u); err != nil {
		http.Error(w, "could not start impersonation", 500)
		return
	}
	http.Redirect(w, r, "/my/", http.StatusSeeOther)
}

func (d *Deps) StopImpersonating(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(auth.AdminSessionCookieName)
	if err != nil {
		http.Error(w, "admin session missing", 401)
		return
	}
	s, err := d.DB.Sessions.Get(r.Context(), auth.HashToken(c.Value))
	if err != nil || s.Role != domain.RoleAdmin {
		http.Error(w, "admin session invalid", 401)
		return
	}
	if current, err := r.Cookie(auth.SessionCookieName); err == nil {
		_ = d.DB.Sessions.Delete(r.Context(), auth.HashToken(current.Value))
	}
	auth.SetSessionCookie(w, c.Value, requestSecure(r))
	auth.ClearAdminSessionCookie(w, requestSecure(r))
	http.Redirect(w, r, "/admin/exhibitors", http.StatusSeeOther)
}

// ---------- Dashboard ----------

type adminDashboardData struct {
	KPIs      db.KPIs
	Booths    db.BoothCounts
	Exhibs    db.ExhibitorCounts
	TopBooths []db.BoothRank
	TopCats   []db.CategoryRank
	Terms     []db.SearchTerm
}

func (d *Deps) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	expoID := d.Expo(r).ID
	kpis, _ := d.DB.Analytics.KPIs(ctx, expoID)
	booths, _ := d.DB.Venue.CountBooths(ctx, expoID)
	exhibs, _ := d.DB.Exhibitors.Counts(ctx, expoID)
	top, _ := d.DB.Analytics.TopBooths24h(ctx, expoID, 10)
	cats, _ := d.DB.Analytics.TopCategories24h(ctx, expoID, 8)
	terms, _ := d.DB.Analytics.TopSearchTerms24h(ctx, expoID, 10)
	d.RenderApp(w, r, "admin_dashboard", "Admin", adminDashboardData{
		KPIs: kpis, Booths: booths, Exhibs: exhibs,
		TopBooths: top, TopCats: cats, Terms: terms,
	})
}

// ---------- Exhibitors ----------

type adminExhibitorsData struct {
	Rows      []db.AdminListRow
	Available []domain.Booth // for quick assign dropdown
	Pager     PageMeta
	Query     string
	Status    string
	Booth     string
}

func (d *Deps) AdminExhibitors(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("p"))
	if page < 1 {
		page = 1
	}
	const size = 30

	expoID := d.Expo(r).ID
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if status != "approved" && status != "pending" {
		status = "all"
	}
	booth := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("booth")))
	if booth != "assigned" && booth != "unassigned" {
		booth = "all"
	}
	filter := db.AdminListFilter{Query: query, Status: status, Booth: booth, Limit: size}
	total, err := d.DB.Exhibitors.CountAdmin(r.Context(), expoID, filter)
	if err != nil {
		d.Log.Error("count filtered exhibitors", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	pager := BuildPageMeta(r, page, size, total, "q", "status", "booth")
	filter.Offset = (pager.Page - 1) * size

	rows, err := d.DB.Exhibitors.ListAdmin(r.Context(), expoID, filter)
	if err != nil {
		d.Log.Error("admin list", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	avail, _ := d.DB.Venue.ListAvailableBooths(r.Context(), expoID)
	d.RenderApp(w, r, "admin_exhibitors", "Exhibitors", adminExhibitorsData{
		Rows: rows, Available: avail, Pager: pager, Query: query, Status: status, Booth: booth,
	})
}

func (d *Deps) AdminDeleteExhibitor(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	e, err := d.DB.Exhibitors.ByID(r.Context(), id)
	if err != nil || e.ExpoID != d.Expo(r).ID {
		http.Error(w, "exhibitor not found", http.StatusNotFound)
		return
	}
	u, err := d.DB.Users.ByID(r.Context(), e.UserID)
	if err != nil || u.Role != domain.RoleExhibitor {
		http.Error(w, "exhibitor account not found", http.StatusNotFound)
		return
	}

	if err := d.DB.Exhibitors.DeleteAdmin(r.Context(), e.ID, e.UserID); err != nil {
		d.Log.Error("delete exhibitor", "err", err, "exhibitor_id", e.ID)
		http.Error(w, "could not delete exhibitor", http.StatusInternalServerError)
		return
	}
	if err := os.RemoveAll(filepath.Join(d.Cfg.UploadDir, e.ID.String())); err != nil {
		d.Log.Warn("remove deleted exhibitor uploads", "err", err, "exhibitor_id", e.ID)
	}
	http.Redirect(w, r, "/admin/exhibitors?flash=Exhibitor+deleted", http.StatusSeeOther)
}

// renderExhibitorRow returns either the single-row partial (HTMX) or a
// list redirect (classic form submit). Used by approve/revoke/assign.
func (d *Deps) renderExhibitorRow(w http.ResponseWriter, r *http.Request, id uuid.UUID, redirectFlash string) {
	if r.Header.Get("HX-Request") == "true" {
		row, err := d.DB.Exhibitors.AdminOne(r.Context(), id)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		avail, _ := d.DB.Venue.ListAvailableBooths(r.Context(), d.Expo(r).ID)
		sess := d.Session(r)
		csrf := ""
		if sess != nil {
			csrf = sess.CSRF
		}
		d.Render(w, r, "admin_exhibitor_row", "row",
			map[string]any{"Row": row, "CSRF": csrf, "Available": avail, "Base": d.Base(r)})
		return
	}
	http.Redirect(w, r, "/admin/exhibitors?flash="+redirectFlash, http.StatusSeeOther)
}

func (d *Deps) AdminApprove(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", 400)
		return
	}
	if err := d.DB.Exhibitors.Approve(r.Context(), id); err != nil {
		d.Log.Error("approve", "err", err)
	}
	d.renderExhibitorRow(w, r, id, "Approved")
}

func (d *Deps) AdminRevoke(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", 400)
		return
	}
	if err := d.DB.Exhibitors.Revoke(r.Context(), id); err != nil {
		d.Log.Error("revoke", "err", err)
	}
	d.renderExhibitorRow(w, r, id, "Revoked")
}

func (d *Deps) AdminAssignBooth(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", 400)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	code := strings.ToUpper(strings.TrimSpace(r.PostFormValue("booth_code")))
	if code == "" {
		d.renderExhibitorRow(w, r, id, "Pick+a+booth")
		return
	}
	expoID := d.Expo(r).ID
	b, err := d.DB.Venue.BoothByCode(r.Context(), expoID, code)
	if err != nil {
		d.renderExhibitorRow(w, r, id, "Unknown+booth")
		return
	}
	if err := d.DB.Exhibitors.AssignBooth(r.Context(), id, b.ID); err != nil {
		d.Log.Error("assign booth", "err", err)
		d.renderExhibitorRow(w, r, id, "Assignment+failed")
		return
	}
	// Mark the booth as assigned in the status column too.
	_ = d.DB.Venue.SetBoothStatus(r.Context(), expoID, code, "assigned")
	d.renderExhibitorRow(w, r, id, "Booth+assigned")
}

// ---------- Booths ----------

type adminBoothsData struct {
	Rows     []domain.Booth
	Counts   db.BoothCounts
	Zones    []domain.Zone
	Statuses []string
	ZoneID   string
	Status   string
	Pager    PageMeta
}

func (d *Deps) AdminBooths(w http.ResponseWriter, r *http.Request) {
	zoneID := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("zone")))
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	page, _ := strconv.Atoi(r.URL.Query().Get("p"))
	if page < 1 {
		page = 1
	}
	const size = 40

	expoID := d.Expo(r).ID
	filter := db.ListBoothsFilter{ZoneID: zoneID, Status: status, Limit: size}
	total, _ := d.DB.Venue.CountBoothsFiltered(r.Context(), expoID, filter)
	pager := BuildPageMeta(r, page, size, total, "zone", "status")
	filter.Offset = (pager.Page - 1) * size

	rows, _ := d.DB.Venue.ListBoothsAdmin(r.Context(), expoID, filter)
	counts, _ := d.DB.Venue.CountBooths(r.Context(), expoID)
	zones, _ := d.DB.Venue.ListZones(r.Context(), expoID)
	d.RenderApp(w, r, "admin_booths", "Booths", adminBoothsData{
		Rows: rows, Counts: counts, Zones: zones,
		Statuses: []string{"available", "reserved", "assigned", "blocked"},
		ZoneID:   zoneID, Status: status,
		Pager: pager,
	})
}

// ---------- Analytics ----------

type adminAnalyticsData struct {
	KPIs      db.KPIs
	TopBooths []db.BoothRank
	TopCats   []db.CategoryRank
	Terms     []db.SearchTerm
	Hourly    []db.HourBucket
	Devices   []db.DeviceRank
	Sources   []db.SourceRank
	First     []db.ActionRank
	Widget    []db.WidgetRank
	Recent    []db.RecentVisitor
}

func (d *Deps) AdminAnalytics(w http.ResponseWriter, r *http.Request) {
	expoID := d.Expo(r).ID
	kpis, _ := d.DB.Analytics.KPIs(r.Context(), expoID)
	top, _ := d.DB.Analytics.TopBooths24h(r.Context(), expoID, 25)
	cats, _ := d.DB.Analytics.TopCategories24h(r.Context(), expoID, 12)
	terms, _ := d.DB.Analytics.TopSearchTerms24h(r.Context(), expoID, 25)
	hourly, _ := d.DB.Analytics.TrafficByHour(r.Context(), expoID)
	devices, _ := d.DB.Analytics.Devices24h(r.Context(), expoID)
	sources, _ := d.DB.Analytics.Sources24h(r.Context(), expoID)
	first, _ := d.DB.Analytics.FirstActions24h(r.Context(), expoID)
	widget, _ := d.DB.Analytics.WidgetPerformance24h(r.Context(), expoID, 25)
	recent, _ := d.DB.Analytics.RecentVisitors(r.Context(), expoID, 40)
	d.RenderApp(w, r, "admin_analytics", "Analytics", adminAnalyticsData{
		KPIs: kpis, TopBooths: top, TopCats: cats, Terms: terms, Hourly: hourly,
		Devices: devices, Sources: sources, First: first, Widget: widget, Recent: recent,
	})
}
