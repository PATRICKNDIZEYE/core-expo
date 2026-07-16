package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// ---------- Expo switchers (cookie-scoped context) ----------

// AdminExpoSwitch flips the admin console to another fair. The choice lives in
// a cookie so each admin tab/browser can look at a different expo.
func (d *Deps) AdminExpoSwitch(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	id := r.PostFormValue("expo")
	if !d.knownExpo(r.Context(), id) {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "admin_expo", Value: id, Path: "/admin",
		MaxAge: 180 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: requestSecure(r),
	})
	back := r.Referer()
	if back == "" || !strings.Contains(back, "/admin") {
		back = "/admin"
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

// ---------- Per-expo settings ----------

type adminSettingsData struct {
	E        domain.Expo
	Expos    []domain.Expo
	StartsOn string // yyyy-mm-dd for <input type=date>, "" when unset
	EndsOn   string
}

func (d *Deps) AdminSettings(w http.ResponseWriter, r *http.Request) {
	expo := d.Expo(r)
	expos, _ := d.DB.Expos.List(r.Context())
	data := adminSettingsData{E: *expo, Expos: expos}
	if expo.StartsOn != nil {
		data.StartsOn = expo.StartsOn.Format("2006-01-02")
	}
	if expo.EndsOn != nil {
		data.EndsOn = expo.EndsOn.Format("2006-01-02")
	}
	d.RenderApp(w, r, "admin_settings", "Settings", data)
}

func (d *Deps) AdminSettingsSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	e := *d.Expo(r) // settings always edit the expo the console is switched to

	name := strings.TrimSpace(r.PostFormValue("name"))
	short := strings.TrimSpace(r.PostFormValue("short_name"))
	if name == "" || short == "" {
		d.RedirectFlash(w, r, "/admin/settings", "Name and short name are required")
		return
	}
	e.Name, e.ShortName = name, short
	e.Tagline = strings.TrimSpace(r.PostFormValue("tagline"))
	e.Venue = strings.TrimSpace(r.PostFormValue("venue"))
	e.MapsQuery = strings.TrimSpace(r.PostFormValue("maps_query"))

	parseDate := func(k string) (*time.Time, bool) {
		v := strings.TrimSpace(r.PostFormValue(k))
		if v == "" {
			return nil, true
		}
		t, err := time.ParseInLocation("2006-01-02", v, kigaliTZ)
		if err != nil {
			return nil, false
		}
		return &t, true
	}
	starts, ok1 := parseDate("starts_on")
	ends, ok2 := parseDate("ends_on")
	if !ok1 || !ok2 {
		d.RedirectFlash(w, r, "/admin/settings", "Dates must be yyyy-mm-dd")
		return
	}
	if starts != nil && ends != nil && ends.Before(*starts) {
		d.RedirectFlash(w, r, "/admin/settings", "End date must not be before the start date")
		return
	}
	e.StartsOn, e.EndsOn = starts, ends

	fee, err := strconv.ParseInt(strings.TrimSpace(r.PostFormValue("fee_rwf")), 10, 64)
	if err != nil || fee < 0 || fee > 100_000_000 {
		d.RedirectFlash(w, r, "/admin/settings", "Fee must be a whole RWF amount")
		return
	}
	e.FeeRWF = fee

	if err := d.DB.Expos.Update(r.Context(), e); err != nil {
		d.Log.Error("expo settings save", "err", err)
		d.RedirectFlash(w, r, "/admin/settings", "Could not save settings")
		return
	}
	d.RedirectFlash(w, r, "/admin/settings", "Settings saved")
}
