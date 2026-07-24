package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// Public JSON API consumed by the yoguide PWA: the live exhibitor catalogue
// (overlaid onto the static map directory), visitor lead capture, and stand
// QR codes. All endpoints are CORS-open — the guide runs on its own origins.

type apiProduct struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Price       string `json:"price,omitempty"`
	ImageURL    string `json:"imageUrl,omitempty"`
}

type apiExhibitor struct {
	Booth       string       `json:"booth"`
	Zone        string       `json:"zone,omitempty"`
	Name        string       `json:"name"`
	Slug        string       `json:"slug"`
	ContactName string       `json:"contactName,omitempty"`
	ContactRole string       `json:"contactRole,omitempty"`
	Published   bool         `json:"published"`
	Tagline     string       `json:"tagline,omitempty"`
	Description string       `json:"description,omitempty"`
	LogoURL     string       `json:"logoUrl,omitempty"`
	Phone       string       `json:"phone,omitempty"`
	Email       string       `json:"email,omitempty"`
	WhatsApp    string       `json:"whatsapp,omitempty"`
	Website     string       `json:"website,omitempty"`
	Hours       string       `json:"hours,omitempty"`
	Location    string       `json:"location,omitempty"`
	Instagram   string       `json:"instagram,omitempty"`
	Facebook    string       `json:"facebook,omitempty"`
	X           string       `json:"x,omitempty"`
	TikTok      string       `json:"tiktok,omitempty"`
	Category    string       `json:"category,omitempty"`
	Subcategory string       `json:"subcategory,omitempty"`
	Products    []apiProduct `json:"products"`
	Images      []string     `json:"images"`
}

// formatRWF renders cents as "RWF 5,000,000" — the display string yoguide
// shows verbatim on product cards.
func formatRWF(cents int64) string {
	s := strconv.FormatInt(cents/100, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	out := "RWF " + b.String()
	if neg {
		out = "RWF -" + b.String()
	}
	return out
}

// ApiExhibitors is GET /api/exhibitors?expo=ritf — every exhibitor with a
// booth. Approved entries carry the full profile, gallery and products even
// when unpaid; unapproved entries remain name-only.
func (d *Deps) ApiExhibitors(w http.ResponseWriter, r *http.Request) {
	expoID := r.URL.Query().Get("expo")
	if expoID == "" {
		expoID = "ritf"
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !d.knownExpo(r.Context(), expoID) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "unknown expo"})
		return
	}
	list, err := d.DB.Exhibitors.ListCatalogue(r.Context(), expoID)
	if err != nil {
		d.Log.Error("api exhibitors", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "server error"})
		return
	}
	base := publicBaseURL(r)
	abs := func(u string) string {
		if strings.HasPrefix(u, "/") {
			return base + u
		}
		return u
	}
	out := make([]apiExhibitor, 0, len(list))
	for _, ce := range list {
		if !ce.Published {
			out = append(out, apiExhibitor{
				Booth:    ce.BoothCode,
				Zone:     ce.ZoneID,
				Name:     ce.Name,
				Slug:     ce.Slug,
				Products: []apiProduct{},
			})
			continue
		}
		ae := apiExhibitor{
			Published:   true,
			Booth:       ce.BoothCode,
			Zone:        ce.ZoneID,
			Name:        ce.Name,
			Slug:        ce.Slug,
			ContactName: ce.ContactName,
			ContactRole: ce.ContactRole,
			Tagline:     ce.Tagline,
			Description: ce.Description,
			LogoURL:     abs(ce.LogoURL),
			Phone:       ce.Phone,
			Email:       ce.Email,
			WhatsApp:    ce.WhatsApp,
			Website:     ce.Website,
			Hours:       ce.Hours,
			Location:    ce.Location,
			Instagram:   ce.Instagram,
			Facebook:    ce.Facebook,
			X:           ce.X,
			TikTok:      ce.TikTok,
			Category:    ce.CategoryName,
			Subcategory: ce.SubcategoryLabel,
			Products:    []apiProduct{},
			Images:      []string{},
		}
		images, err := d.DB.Exhibitors.ListImages(r.Context(), ce.ID)
		if err != nil {
			d.Log.Error("api exhibitors images", "err", err, "exhibitor", ce.ID)
		} else {
			for _, img := range images {
				ae.Images = append(ae.Images, abs(img.URL))
			}
		}
		products, err := d.DB.Exhibitors.ListProducts(r.Context(), ce.ID)
		if err != nil {
			d.Log.Error("api exhibitors products", "err", err, "exhibitor", ce.ID)
			continue
		}
		for _, p := range products {
			ap := apiProduct{Name: p.Name, Description: p.Description}
			if p.PriceCents != nil {
				ap.Price = formatRWF(*p.PriceCents)
			}
			if len(p.Images) > 0 {
				ap.ImageURL = abs(p.Images[0].URL)
			}
			ae.Products = append(ae.Products, ap)
		}
		out = append(out, ae)
	}
	w.Header().Set("Cache-Control", "public, max-age=120")
	_ = json.NewEncoder(w).Encode(out)
}

// ApiStandQR is GET /api/qr.svg?expo=ritf&booth=A1 — an SVG QR encoding the
// stand exhibitor's digital business card, embeddable from any origin.
func (d *Deps) ApiStandQR(w http.ResponseWriter, r *http.Request) {
	expoID := r.URL.Query().Get("expo")
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("booth")))
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if expoID == "" || code == "" || !d.knownExpo(r.Context(), expoID) {
		http.Error(w, "expo and booth required", http.StatusBadRequest)
		return
	}
	target := ""
	if e, err := d.DB.Exhibitors.PublicByBoothCode(r.Context(), expoID, code); err == nil {
		target = cardURL(e.Slug)
	}
	if target == "" {
		target = publicBaseURL(r) + "/" + expoID + "/stands/" + code
	}
	svg, err := renderQRSVG(target, 280)
	if err != nil {
		d.Log.Error("api qr encode", "err", err)
		http.Error(w, "qr error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write([]byte(svg))
}

// --- lead capture ---

// leadLimiter is a small fixed-window per-IP rate limit so the open endpoint
// can't be trivially flooded. 10 submissions per minute per IP.
var leadLimiter = struct {
	sync.Mutex
	windows map[string]*leadWindow
}{windows: map[string]*leadWindow{}}

type leadWindow struct {
	start time.Time
	count int
}

func leadAllow(ip string) bool {
	leadLimiter.Lock()
	defer leadLimiter.Unlock()
	now := time.Now()
	if len(leadLimiter.windows) > 10000 {
		for k, v := range leadLimiter.windows {
			if now.Sub(v.start) > time.Minute {
				delete(leadLimiter.windows, k)
			}
		}
	}
	wnd := leadLimiter.windows[ip]
	if wnd == nil || now.Sub(wnd.start) > time.Minute {
		leadLimiter.windows[ip] = &leadWindow{start: now, count: 1}
		return true
	}
	wnd.count++
	return wnd.count <= 10
}

type leadPayload struct {
	Expo   string `json:"expo"`
	Booth  string `json:"booth"`
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
	Intent string `json:"intent"`
	Note   string `json:"note"`
}

var leadIntents = map[string]bool{
	"call": true, "appointment": true, "quote": true, "catalogue": true,
	"buy": true, "partnership": true, "other": true,
}

// ApiLeadPreflight answers the CORS preflight for POST /api/leads.
func (d *Deps) ApiLeadPreflight(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Max-Age", "86400")
	w.WriteHeader(http.StatusNoContent)
}

// ApiLeadCreate is POST /api/leads — a visitor sharing their contact details
// with a stand from the guide app.
func (d *Deps) ApiLeadCreate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fail := func(status int, msg string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}
	if !leadAllow(clientIP(r)) {
		fail(http.StatusTooManyRequests, "too many submissions, try again shortly")
		return
	}
	var p leadPayload
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		fail(http.StatusBadRequest, "invalid JSON")
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	p.Phone = strings.TrimSpace(p.Phone)
	p.Email = strings.TrimSpace(p.Email)
	p.Note = strings.TrimSpace(p.Note)
	intentProvided := strings.TrimSpace(p.Intent) != ""
	p.Intent = strings.ToLower(strings.TrimSpace(p.Intent))
	if p.Intent == "" {
		p.Intent = "other"
	}
	p.Booth = strings.ToUpper(strings.TrimSpace(p.Booth))
	p.Slug = strings.ToLower(strings.TrimSpace(p.Slug))
	if p.Slug == "" && (p.Expo == "" || p.Booth == "") {
		fail(http.StatusBadRequest, "card slug or expo and booth required")
		return
	}
	if p.Name == "" {
		fail(http.StatusBadRequest, "name required")
		return
	}
	if p.Phone == "" && p.Email == "" {
		fail(http.StatusBadRequest, "phone or email required")
		return
	}
	if !leadIntents[p.Intent] {
		fail(http.StatusBadRequest, "invalid intent")
		return
	}
	if intentProvided && p.Intent == "other" && p.Note == "" {
		fail(http.StatusBadRequest, "message required for other intent")
		return
	}
	if len(p.Slug) > 200 || len(p.Name) > 200 || len(p.Phone) > 200 || len(p.Email) > 200 || len(p.Intent) > 40 || len(p.Note) > 2000 {
		fail(http.StatusBadRequest, "field too long")
		return
	}
	lead := domain.Lead{Name: p.Name, Phone: p.Phone, Email: p.Email, Intent: p.Intent, Note: p.Note}
	if p.Slug != "" {
		card, err := d.DB.Exhibitors.CardBySlug(r.Context(), p.Slug)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				fail(http.StatusNotFound, "business card not found")
				return
			}
			d.Log.Error("api lead card lookup", "err", err)
			fail(http.StatusInternalServerError, "server error")
			return
		}
		lead.ExpoID = card.ExpoID
		lead.ExhibitorID = card.ID
	} else {
		if !d.knownExpo(r.Context(), p.Expo) {
			fail(http.StatusNotFound, "unknown expo")
			return
		}
		ex, err := d.DB.Exhibitors.PublicByBoothCode(r.Context(), p.Expo, p.Booth)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				fail(http.StatusNotFound, "no exhibitor at this stand")
				return
			}
			d.Log.Error("api lead lookup", "err", err)
			fail(http.StatusInternalServerError, "server error")
			return
		}
		lead.ExpoID = p.Expo
		lead.ExhibitorID = ex.ID
	}
	if err := d.DB.Leads.Create(r.Context(), lead); err != nil {
		d.Log.Error("api lead create", "err", err)
		fail(http.StatusInternalServerError, "server error")
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}
