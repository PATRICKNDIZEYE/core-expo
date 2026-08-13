package handlers

import (
	"net/http"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// ---------- Business-card QR (share/print from the exhibitor app) ----------

type myQRData struct {
	E         domain.Exhibitor
	BoothCode string
	Target    string
	SVG       string
}

func (d *Deps) MyQR(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	// The QR is the exhibitor's digital business card — it exists with or
	// without a stand assignment; the booth code is just label garnish.
	data := myQRData{E: e, Target: exhibitorCardURL(e)}
	if code, _, found, err := d.DB.Venue.BoothForExhibitor(r.Context(), e.ID); err == nil && found {
		data.BoothCode = code
	}
	svg, err := renderQRSVG(data.Target, 280)
	if err != nil {
		d.Log.Error("my qr encode", "err", err)
		http.Error(w, "qr error", 500)
		return
	}
	data.SVG = svg
	d.RenderApp(w, r, "my_qr", "My QR code", data)
}

// ---------- Leads (visitors who shared their details) ----------

type myLeadsData struct {
	E        domain.Exhibitor
	Leads    []domain.Lead
	Intent   string
	Sort     string
	Filtered int64
	Total    int64
}

func (d *Deps) MyLeads(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	intent := r.URL.Query().Get("intent")
	if intent != "" && !leadIntents[intent] {
		intent = ""
	}
	sort := r.URL.Query().Get("sort")
	if sort != "oldest" && sort != "intent" {
		sort = "newest"
	}
	leads, err := d.DB.Leads.ListByExhibitor(r.Context(), e.ID, db.LeadFilter{
		Intent: intent, Sort: sort, Limit: 500,
	})
	if err != nil {
		d.Log.Error("list leads", "err", err)
	}
	filtered, _ := d.DB.Leads.Count(r.Context(), e.ID, intent)
	stats, _ := d.DB.Leads.Stats(r.Context(), e.ID)
	d.RenderApp(w, r, "my_leads", "Leads", myLeadsData{
		E: e, Leads: leads, Intent: intent, Sort: sort, Filtered: filtered, Total: stats.Total,
	})
}
