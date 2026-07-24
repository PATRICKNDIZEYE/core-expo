package handlers

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// pageSize is the number of storefront cards per browse page.
const pageSize = 24

// ---------- Expo chooser (landing page) ----------

type chooserData struct {
	Expos []domain.Expo
}

// ExpoChooser is the root landing page: pick a fair, then everything public
// lives under /{expo}/…. Returning visitors are bounced straight to their
// last fair; /choose always shows the full chooser (the switch-fair escape).
func (d *Deps) ExpoChooser(w http.ResponseWriter, r *http.Request) {
	// The response depends on the last_expo cookie — never cache it.
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/" {
		if c, err := r.Cookie("last_expo"); err == nil && c.Value != "" {
			if e, err := d.DB.Expos.ByID(r.Context(), c.Value); err == nil && e.Active {
				http.Redirect(w, r, "/"+e.ID, http.StatusFound)
				return
			}
		}
	}
	expos, err := d.DB.Expos.List(r.Context())
	if err != nil {
		d.Log.Error("list expos", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	d.Render(w, r, "expo_chooser", "chooser.title", chooserData{Expos: expos})
}

// ---------- Home ----------

type homeData struct {
	Promoted   []domain.PublicExhibitor
	Featured   []domain.PublicExhibitor
	Categories []domain.Category
	Booths     db.BoothCounts
	Exhibitors db.ExhibitorCounts
	FeeFmt     string
}

func (d *Deps) Home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	expo := d.Expo(r)
	promoted, _ := d.DB.Program.PromotedExhibitors(ctx, expo.ID, "", 8)
	featured, _ := d.DB.Exhibitors.ListPublic(ctx, expo.ID, db.ListPublicFilter{Limit: 8})
	cats, _ := d.DB.Venue.ListCategories(ctx)
	boothCounts, _ := d.DB.Venue.CountBooths(ctx, expo.ID)
	exhCounts, _ := d.DB.Exhibitors.Counts(ctx, expo.ID)

	d.Render(w, r, "home", "Home", homeData{
		Promoted:   promoted,
		Featured:   featured,
		Categories: cats,
		Booths:     boothCounts,
		Exhibitors: exhCounts,
		FeeFmt:     fmtThousands(expo.FeeRWF),
	})
}

// ---------- Stands list ----------

type standsData struct {
	Rows       []domain.PublicExhibitor
	Categories []domain.Category
	Query      string
	CategoryID int
	Pager      PageMeta
}

func (d *Deps) StandsList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	catID, _ := strconv.Atoi(r.URL.Query().Get("cat"))
	page, _ := strconv.Atoi(r.URL.Query().Get("p"))
	if page < 1 {
		page = 1
	}

	expo := d.Expo(r)
	filter := db.ListPublicFilter{Query: q, CategoryID: catID, Limit: pageSize, Offset: (page - 1) * pageSize}
	total, _ := d.DB.Exhibitors.CountPublic(ctx, expo.ID, filter)
	pager := BuildPageMeta(r, page, pageSize, total, "q", "cat")
	// Re-fetch using the clamped page so out-of-range URLs still show real data.
	filter.Offset = (pager.Page - 1) * pageSize
	rows, err := d.DB.Exhibitors.ListPublic(ctx, expo.ID, filter)
	if err != nil {
		d.Log.Error("list public", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	cats, _ := d.DB.Venue.ListCategories(ctx)

	pd := standsData{
		Rows: rows, Categories: cats,
		Query: q, CategoryID: catID, Pager: pager,
	}

	// HTMX partial: return just the results block.
	if r.Header.Get("HX-Request") == "true" {
		d.Render(w, r, "stands_partial", "Stands", pd)
		return
	}
	d.Render(w, r, "stands", "Stands", pd)
}

// ---------- Storefront ----------

type storefrontData struct {
	E           domain.PublicExhibitor
	ContactName string
	Products    []domain.Product
	Offers      []domain.Offer
	Images      []domain.ExhibitorImage
}

func (d *Deps) StandsShow(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))
	e, err := d.DB.Exhibitors.PublicByBoothCode(r.Context(), d.Expo(r).ID, code)
	d.renderStorefront(w, r, e, err)
}

// StandBySlug serves the same storefront for approved exhibitors that have no
// booth assigned yet (no booth code to link by).
func (d *Deps) StandBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(chi.URLParam(r, "slug"))
	e, err := d.DB.Exhibitors.PublicBySlug(r.Context(), d.Expo(r).ID, slug)
	d.renderStorefront(w, r, e, err)
}

func (d *Deps) renderStorefront(w http.ResponseWriter, r *http.Request, e domain.PublicExhibitor, err error) {
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		d.Log.Error("storefront", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	ctx := r.Context()
	products, err := d.DB.Exhibitors.ListProducts(ctx, e.ID)
	if err != nil {
		d.Log.Error("storefront products", "err", err)
	}
	offers, _ := d.DB.Exhibitors.ListOffers(ctx, e.ID)
	offers = slices.DeleteFunc(offers, func(o domain.Offer) bool {
		return o.HiddenAt != nil || (o.ValidUntil != nil && o.ValidUntil.Before(time.Now().Truncate(24*time.Hour)))
	})
	images, _ := d.DB.Exhibitors.ListImages(ctx, e.ID)
	contactName := ""
	if owner, ownerErr := d.DB.Users.ByID(ctx, e.UserID); ownerErr == nil {
		contactName = owner.DisplayName
	}

	d.Render(w, r, "storefront", e.Name, storefrontData{
		E: e, ContactName: contactName, Products: products, Offers: offers, Images: images,
	})
}

// ---------- Search (HTMX-first; also standalone) ----------

func (d *Deps) Search(w http.ResponseWriter, r *http.Request) {
	// Search is just the stands list with q pre-populated.
	http.Redirect(w, r, d.Base(r)+"/stands?"+r.URL.Query().Encode(), http.StatusSeeOther)
}

// ---------- Sponsors ----------

type sponsorTierGroup struct {
	Key  string // tier id, used for the i18n label sp.tier_<key>
	Rows []domain.Sponsor
}

type sponsorsData struct {
	Tiers         []sponsorTierGroup // paying tiers in rank order, non-empty only
	Institutional []domain.Sponsor
}

func (d *Deps) Sponsors(w http.ResponseWriter, r *http.Request) {
	sponsors, err := d.DB.Program.ListActiveSponsors(r.Context(), d.Expo(r).ID)
	if err != nil {
		d.Log.Error("list sponsors", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	pd := sponsorsData{}
	for _, tier := range []string{"title", "platinum", "gold", "silver", "partner"} {
		var g sponsorTierGroup
		g.Key = tier
		for _, s := range sponsors {
			if s.Tier == tier {
				g.Rows = append(g.Rows, s)
			}
		}
		if len(g.Rows) > 0 {
			pd.Tiers = append(pd.Tiers, g)
		}
	}
	for _, s := range sponsors {
		if s.Tier == "institutional" {
			pd.Institutional = append(pd.Institutional, s)
		}
	}
	d.Render(w, r, "sponsors", "sp.title", pd)
}

// ---------- About page ----------

func (d *Deps) About(w http.ResponseWriter, r *http.Request) {
	d.Render(w, r, "about", "about.title", nil)
}

// ---------- Live page ----------

type liveData struct {
	KPIs      db.KPIs
	TopBooths []db.BoothRank
}

func (d *Deps) LivePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	expo := d.Expo(r)
	kpis, _ := d.DB.Analytics.KPIs(ctx, expo.ID)
	top, _ := d.DB.Analytics.TopBooths24h(ctx, expo.ID, 10)
	pd := liveData{KPIs: kpis, TopBooths: top}

	if r.Header.Get("HX-Request") == "true" {
		d.Render(w, r, "live_partial", "Happening now", pd)
		return
	}
	d.Render(w, r, "live", "Happening now", pd)
}

// NotFound is the fallback for any route chi couldn't match. Renders the
// styled 404 page instead of a bare "404 page not found".
func (d *Deps) NotFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	d.Render(w, r, "error_404", "Not found", nil)
}
