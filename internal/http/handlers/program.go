package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/i18n"
)

// kigaliTZ groups programme entries by fair days (Kigali is UTC+02, no DST).
var kigaliTZ = time.FixedZone("CAT", 2*3600)

type eventDay struct {
	Date   time.Time
	Events []domain.ProgramEvent
}

type eventsData struct {
	Days  []eventDay
	Total int
}

func (d *Deps) EventsList(w http.ResponseWriter, r *http.Request) {
	rows, err := d.DB.Program.ListPublishedEvents(r.Context(), d.Expo(r).ID)
	if err != nil {
		d.Log.Error("list events", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	pd := eventsData{Total: len(rows)}
	for _, ev := range rows {
		lt := ev.StartsAt.In(kigaliTZ)
		day := time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, kigaliTZ)
		if n := len(pd.Days); n > 0 && pd.Days[n-1].Date.Equal(day) {
			pd.Days[n-1].Events = append(pd.Days[n-1].Events, ev)
			continue
		}
		pd.Days = append(pd.Days, eventDay{Date: day, Events: []domain.ProgramEvent{ev}})
	}
	d.Render(w, r, "events", "ev.title", pd)
}

type eventShowData struct {
	E         domain.ProgramEvent
	SpotsLeft int // -1 = unlimited
	IsFull    bool
	IsPast    bool
}

func (d *Deps) EventShow(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(chi.URLParam(r, "slug"))
	ev, err := d.DB.Program.EventBySlug(r.Context(), d.Expo(r).ID, slug)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		d.Log.Error("event show", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	pd := eventShowData{E: ev, SpotsLeft: -1, IsPast: time.Now().After(ev.EndsAt)}
	if ev.Capacity > 0 {
		pd.SpotsLeft = ev.Capacity - ev.Registered
		if pd.SpotsLeft <= 0 {
			pd.SpotsLeft = 0
			pd.IsFull = true
		}
	}
	d.Render(w, r, "event_show", ev.Title, pd)
}

func (d *Deps) EventRegister(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(chi.URLParam(r, "slug"))
	lang := i18n.Resolve(r)
	ev, err := d.DB.Program.EventBySlug(r.Context(), d.Expo(r).ID, slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	back := d.Base(r) + "/events/" + ev.Slug
	name := strings.TrimSpace(r.PostFormValue("name"))
	email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
	if name == "" || len(name) > 120 || !strings.Contains(email, "@") || len(email) > 254 {
		d.RedirectFlash(w, r, back, i18n.T(lang, "ev.flash_invalid"))
		return
	}
	switch err := d.DB.Program.RegisterForEvent(r.Context(), ev.ID, name, email); {
	case err == nil:
		d.RedirectFlash(w, r, back, i18n.T(lang, "ev.flash_ok"))
	case errors.Is(err, db.ErrEventFull):
		d.RedirectFlash(w, r, back, i18n.T(lang, "ev.flash_full"))
	case errors.Is(err, db.ErrAlreadyRegistered):
		d.RedirectFlash(w, r, back, i18n.T(lang, "ev.flash_dup"))
	default:
		d.Log.Error("event register", "err", err)
		http.Error(w, "server error", 500)
	}
}
