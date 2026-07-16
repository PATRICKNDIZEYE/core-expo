package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/http/view"
)

// exhibitorOptions shapes approved exhibitors for the searchable combobox.
func exhibitorOptions(exs []domain.PublicExhibitor) []view.Option {
	opts := make([]view.Option, 0, len(exs))
	for _, e := range exs {
		label := e.Name
		if e.BoothCode != "" {
			label += " (" + e.BoothCode + ")"
		}
		opts = append(opts, view.Option{Value: e.ID.String(), Label: label})
	}
	return opts
}

// ---- sponsors --------------------------------------------------------------

var sponsorTiers = []string{"title", "platinum", "gold", "silver", "partner", "institutional"}

type adminSponsorsData struct {
	Rows          []domain.Sponsor
	Tiers         []string
	ExhibitorOpts []view.Option // approved, for optional stand linking
}

func (d *Deps) AdminSponsors(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	expoID := d.Expo(r).ID
	rows, err := d.DB.Program.ListSponsorsAdmin(ctx, expoID)
	if err != nil {
		d.Log.Error("admin sponsors", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	exhibitors, _ := d.DB.Exhibitors.ListPublic(ctx, expoID, db.ListPublicFilter{Limit: 500})
	d.RenderApp(w, r, "admin_sponsors", "Sponsors", adminSponsorsData{
		Rows: rows, Tiers: sponsorTiers, ExhibitorOpts: exhibitorOptions(exhibitors),
	})
}

func sponsorFromForm(r *http.Request) (domain.Sponsor, string) {
	s := domain.Sponsor{
		Name:     strings.TrimSpace(r.PostFormValue("name")),
		Tier:     r.PostFormValue("tier"),
		LogoURL:  strings.TrimSpace(r.PostFormValue("logo_url")),
		Website:  strings.TrimSpace(r.PostFormValue("website")),
		Blurb:    strings.TrimSpace(r.PostFormValue("blurb")),
		IsActive: r.PostFormValue("is_active") != "",
	}
	s.DisplayOrder, _ = strconv.Atoi(r.PostFormValue("display_order"))
	if id, err := uuid.Parse(r.PostFormValue("exhibitor_id")); err == nil {
		s.ExhibitorID = &id
	}
	if s.Name == "" {
		return s, "Name is required."
	}
	valid := false
	for _, t := range sponsorTiers {
		if s.Tier == t {
			valid = true
			break
		}
	}
	if !valid {
		return s, "Pick a valid tier."
	}
	return s, ""
}

func (d *Deps) AdminSponsorCreate(w http.ResponseWriter, r *http.Request) {
	s, msg := sponsorFromForm(r)
	if msg != "" {
		d.RedirectFlash(w, r, "/admin/sponsors", msg)
		return
	}
	if u, err := d.saveUpload(r, "sponsors", "logo"); err != nil {
		d.RedirectFlash(w, r, "/admin/sponsors", "Logo upload failed — use JPG, PNG or WebP.")
		return
	} else if u != "" {
		s.LogoURL = u
	}
	s.ExpoID = d.Expo(r).ID
	if err := d.DB.Program.CreateSponsor(r.Context(), s); err != nil {
		d.Log.Error("create sponsor", "err", err)
		d.RedirectFlash(w, r, "/admin/sponsors", "Could not save — is the name already used?")
		return
	}
	d.RedirectFlash(w, r, "/admin/sponsors", "Sponsor added.")
}

func (d *Deps) AdminSponsorUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s, msg := sponsorFromForm(r)
	if msg != "" {
		d.RedirectFlash(w, r, "/admin/sponsors", msg)
		return
	}
	if u, err := d.saveUpload(r, "sponsors", "logo"); err != nil {
		d.RedirectFlash(w, r, "/admin/sponsors", "Logo upload failed — use JPG, PNG or WebP.")
		return
	} else if u != "" {
		s.LogoURL = u
	}
	s.ID = id
	if err := d.DB.Program.UpdateSponsor(r.Context(), s); err != nil {
		d.Log.Error("update sponsor", "err", err)
		d.RedirectFlash(w, r, "/admin/sponsors", "Could not update sponsor.")
		return
	}
	d.RedirectFlash(w, r, "/admin/sponsors", "Sponsor updated.")
}

func (d *Deps) AdminSponsorDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := d.DB.Program.DeleteSponsor(r.Context(), id); err != nil && !errors.Is(err, db.ErrNotFound) {
		d.Log.Error("delete sponsor", "err", err)
		d.RedirectFlash(w, r, "/admin/sponsors", "Could not delete sponsor.")
		return
	}
	d.RedirectFlash(w, r, "/admin/sponsors", "Sponsor removed.")
}

// ---- promotions ------------------------------------------------------------

var promotionSlots = []string{"home_hero", "featured", "category_top"}

type adminPromotionsData struct {
	Rows          []domain.Promotion
	Slots         []string
	ExhibitorOpts []view.Option
	Now           time.Time
}

func (d *Deps) AdminPromotions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	expoID := d.Expo(r).ID
	rows, err := d.DB.Program.ListPromotionsAdmin(ctx, expoID)
	if err != nil {
		d.Log.Error("admin promotions", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	exhibitors, _ := d.DB.Exhibitors.ListPublic(ctx, expoID, db.ListPublicFilter{Limit: 500})
	d.RenderApp(w, r, "admin_promotions", "Promotions", adminPromotionsData{
		Rows: rows, Slots: promotionSlots, ExhibitorOpts: exhibitorOptions(exhibitors), Now: time.Now(),
	})
}

func (d *Deps) AdminPromotionCreate(w http.ResponseWriter, r *http.Request) {
	exhID, err := uuid.Parse(r.PostFormValue("exhibitor_id"))
	if err != nil {
		d.RedirectFlash(w, r, "/admin/promotions", "Pick an exhibitor.")
		return
	}
	slot := r.PostFormValue("slot")
	valid := false
	for _, s := range promotionSlots {
		if slot == s {
			valid = true
			break
		}
	}
	if !valid {
		d.RedirectFlash(w, r, "/admin/promotions", "Pick a valid slot.")
		return
	}
	starts, err1 := time.ParseInLocation("2006-01-02T15:04", r.PostFormValue("starts_at"), kigaliTZ)
	ends, err2 := time.ParseInLocation("2006-01-02T15:04", r.PostFormValue("ends_at"), kigaliTZ)
	if err1 != nil || err2 != nil || !ends.After(starts) {
		d.RedirectFlash(w, r, "/admin/promotions", "End must be after start.")
		return
	}
	if err := d.DB.Program.CreatePromotion(r.Context(), d.Expo(r).ID, exhID, slot, starts, ends); err != nil {
		d.Log.Error("create promotion", "err", err)
		d.RedirectFlash(w, r, "/admin/promotions", "Could not create promotion.")
		return
	}
	d.RedirectFlash(w, r, "/admin/promotions", "Promotion created.")
}

func (d *Deps) AdminPromotionDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := d.DB.Program.DeletePromotion(r.Context(), id); err != nil && !errors.Is(err, db.ErrNotFound) {
		d.Log.Error("delete promotion", "err", err)
		d.RedirectFlash(w, r, "/admin/promotions", "Could not delete promotion.")
		return
	}
	d.RedirectFlash(w, r, "/admin/promotions", "Promotion ended.")
}

// ---- programme -------------------------------------------------------------

var eventKinds = []string{"ceremony", "forum", "workshop", "launch", "b2b", "entertainment"}
var eventAudiences = []string{"all", "trade", "vip", "youth"}

type adminEventsData struct {
	Rows      []domain.ProgramEvent
	Kinds     []string
	Audiences []string
}

func (d *Deps) AdminEvents(w http.ResponseWriter, r *http.Request) {
	rows, err := d.DB.Program.ListEventsAdmin(r.Context(), d.Expo(r).ID)
	if err != nil {
		d.Log.Error("admin events", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	d.RenderApp(w, r, "admin_events", "Programme", adminEventsData{
		Rows: rows, Kinds: eventKinds, Audiences: eventAudiences,
	})
}

func eventFromForm(r *http.Request) (domain.ProgramEvent, string) {
	ev := domain.ProgramEvent{
		Title:       strings.TrimSpace(r.PostFormValue("title")),
		Slug:        slugify(r.PostFormValue("slug")),
		Kind:        r.PostFormValue("kind"),
		Description: strings.TrimSpace(r.PostFormValue("description")),
		Venue:       strings.TrimSpace(r.PostFormValue("venue")),
		Audience:    r.PostFormValue("audience"),
		ImageURL:    strings.TrimSpace(r.PostFormValue("image_url")),
		IsPublished: r.PostFormValue("is_published") != "",
	}
	if ev.Title == "" {
		return ev, "Title is required."
	}
	if ev.Slug == "" {
		ev.Slug = slugify(ev.Title)
	}
	kindOK, audOK := false, false
	for _, k := range eventKinds {
		if ev.Kind == k {
			kindOK = true
			break
		}
	}
	for _, a := range eventAudiences {
		if ev.Audience == a {
			audOK = true
			break
		}
	}
	if !kindOK || !audOK {
		return ev, "Pick a valid kind and audience."
	}
	var err1, err2 error
	ev.StartsAt, err1 = time.ParseInLocation("2006-01-02T15:04", r.PostFormValue("starts_at"), kigaliTZ)
	ev.EndsAt, err2 = time.ParseInLocation("2006-01-02T15:04", r.PostFormValue("ends_at"), kigaliTZ)
	if err1 != nil || err2 != nil || !ev.EndsAt.After(ev.StartsAt) {
		return ev, "End must be after start."
	}
	ev.Capacity, _ = strconv.Atoi(r.PostFormValue("capacity"))
	if ev.Capacity < 0 {
		ev.Capacity = 0
	}
	if f := strings.TrimSpace(r.PostFormValue("entry_fee")); f != "" {
		if whole, err := strconv.ParseInt(f, 10, 64); err == nil && whole > 0 {
			cents := whole * 100
			ev.EntryFeeCents = &cents
		}
	}
	return ev, ""
}

func (d *Deps) AdminEventCreate(w http.ResponseWriter, r *http.Request) {
	ev, msg := eventFromForm(r)
	if msg != "" {
		d.RedirectFlash(w, r, "/admin/events", msg)
		return
	}
	if u, err := d.saveUpload(r, "events", "image"); err != nil {
		d.RedirectFlash(w, r, "/admin/events", "Image upload failed — use JPG, PNG or WebP.")
		return
	} else if u != "" {
		ev.ImageURL = u
	}
	ev.ExpoID = d.Expo(r).ID
	if err := d.DB.Program.CreateEvent(r.Context(), ev); err != nil {
		d.Log.Error("create event", "err", err)
		d.RedirectFlash(w, r, "/admin/events", "Could not save — is the slug already used?")
		return
	}
	d.RedirectFlash(w, r, "/admin/events", "Session added to the programme.")
}

// adminEventShowData backs the per-session console page: full edit form plus
// the attendee list.
type adminEventShowData struct {
	E         domain.ProgramEvent
	Regs      []domain.ProgramRegistration
	Kinds     []string
	Audiences []string
}

func (d *Deps) AdminEventShow(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ev, err := d.DB.Program.EventByID(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		d.Log.Error("admin event show", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	regs, err := d.DB.Program.ListRegistrations(r.Context(), id)
	if err != nil {
		d.Log.Error("admin event regs", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	d.RenderApp(w, r, "admin_event_show", ev.Title, adminEventShowData{
		E: ev, Regs: regs, Kinds: eventKinds, Audiences: eventAudiences,
	})
}

func (d *Deps) AdminEventUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	self := "/admin/events/" + id.String()
	ev, msg := eventFromForm(r)
	if msg != "" {
		d.RedirectFlash(w, r, self, msg)
		return
	}
	if u, err := d.saveUpload(r, "events", "image"); err != nil {
		d.RedirectFlash(w, r, self, "Image upload failed — use JPG, PNG or WebP.")
		return
	} else if u != "" {
		ev.ImageURL = u
	}
	ev.ID = id
	if err := d.DB.Program.UpdateEvent(r.Context(), ev); err != nil {
		d.Log.Error("update event", "err", err)
		d.RedirectFlash(w, r, self, "Could not update session.")
		return
	}
	d.RedirectFlash(w, r, self, "Session updated.")
}

func (d *Deps) AdminEventRegDelete(w http.ResponseWriter, r *http.Request) {
	id, err1 := uuid.Parse(chi.URLParam(r, "id"))
	rid, err2 := uuid.Parse(chi.URLParam(r, "rid"))
	if err1 != nil || err2 != nil {
		http.NotFound(w, r)
		return
	}
	self := "/admin/events/" + id.String()
	if err := d.DB.Program.DeleteRegistration(r.Context(), id, rid); err != nil && !errors.Is(err, db.ErrNotFound) {
		d.Log.Error("delete registration", "err", err)
		d.RedirectFlash(w, r, self, "Could not remove registration.")
		return
	}
	d.RedirectFlash(w, r, self, "Registration removed — the seat is free again.")
}

func (d *Deps) AdminEventDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := d.DB.Program.DeleteEvent(r.Context(), id); err != nil && !errors.Is(err, db.ErrNotFound) {
		d.Log.Error("delete event", "err", err)
		d.RedirectFlash(w, r, "/admin/events", "Could not delete session.")
		return
	}
	d.RedirectFlash(w, r, "/admin/events", "Session removed (registrations deleted with it).")
}
