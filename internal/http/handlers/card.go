package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// Digital business cards: every approved exhibitor gets a bare, chrome-less
// profile at the root of the shared domain (expo.yoguide.africa/{slug}).
// Printed and in-app QR codes point here — one scan, one screen, save the
// contact. Replaces the old per-stand guide deep links.

// cardBase is the shared cross-expo domain the cards (and their QR codes)
// live on. Event guide apps keep their own domains; cards are expo-agnostic.
const cardBase = "https://expo.yoguide.africa"

func cardURL(slug string) string {
	return cardBase + "/" + slug
}

func numberedCardURL(number int) string { return cardBase + "/b/" + strconv.Itoa(number) }

func exhibitorCardURL(e domain.Exhibitor) string {
	if e.YoInfoBusinessNumber != nil {
		return numberedCardURL(*e.YoInfoBusinessNumber)
	}
	return cardURL(e.Slug)
}

type cardPageData struct {
	C        db.CardRow
	URL      string // canonical share URL
	VCF      string // vCard download path
	LogoAbs  string // absolute logo URL for OG preview
	WhatsApp string // digits-only for wa.me
	SVG      string // QR of the card URL, shown on the card's flip side
}

// CardOrNotFound is the fallback for the /{expo} wildcard: when the first
// path segment isn't a known expo, try it as a business-card slug before
// giving up with the styled 404.
func (d *Deps) CardOrNotFound(w http.ResponseWriter, r *http.Request) {
	slug := strings.Trim(r.URL.Path, "/")
	if slug == "" || strings.Contains(slug, "/") {
		d.NotFound(w, r)
		return
	}
	c, err := d.DB.Exhibitors.CardBySlug(r.Context(), strings.ToLower(slug))
	if err != nil {
		d.NotFound(w, r)
		return
	}
	if slug != c.Slug {
		target := "/" + c.Slug
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
		return
	}
	// The card carries its own QR on the flip side for in-person exchanges;
	// if encoding ever fails the card still renders, just without the flip.
	d.renderBusinessCard(w, r, c)
}

func (d *Deps) BusinessCardByNumber(w http.ResponseWriter, r *http.Request) {
	raw := chi.URLParam(r, "number")
	number, err := strconv.Atoi(raw)
	if err != nil || len(raw) != 5 || number < 50001 || number > 99999 {
		d.NotFound(w, r)
		return
	}
	c, err := d.DB.Exhibitors.CardByBusinessNumber(r.Context(), number)
	if err != nil {
		if !errors.Is(err, db.ErrNotFound) {
			http.Error(w, "card unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		d.RenderWith(w, r, "business_number_pending", "yoInfo Business Number", struct{ Number int }{number}, "bare", nil)
		return
	}
	d.renderBusinessCard(w, r, c)
}

func (d *Deps) renderBusinessCard(w http.ResponseWriter, r *http.Request, c db.CardRow) {
	canonical := exhibitorCardURL(c.Exhibitor)
	logoAbs := ""
	if c.LogoURL != "" {
		logoAbs = c.LogoURL
		if strings.HasPrefix(logoAbs, "/") {
			logoAbs = publicBaseURL(r) + logoAbs
		}
	}
	svg, _ := renderQRSVG(canonical, 220)
	d.RenderWith(w, r, "card", c.Name, cardPageData{
		C:        c,
		URL:      canonical,
		VCF:      "/vcard/" + c.Slug,
		LogoAbs:  logoAbs,
		WhatsApp: waDigits(c.WhatsApp),
		SVG:      svg,
	}, "bare", nil)
}

// waDigits strips a phone number down to the digits wa.me links accept.
func waDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// vEscape escapes text per RFC 6350 for vCard property values.
func vEscape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

func buildCardVCard(c db.CardRow) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCARD\r\nVERSION:3.0\r\n")
	contactName := strings.TrimSpace(c.ContactName)
	if contactName == "" {
		contactName = c.Name
	}
	b.WriteString("FN:" + vEscape(contactName) + "\r\n")
	b.WriteString("ORG:" + vEscape(c.Name) + "\r\n")
	if c.ContactRole != "" {
		b.WriteString("TITLE:" + vEscape(c.ContactRole) + "\r\n")
	}
	if c.Phone != "" {
		b.WriteString("TEL;TYPE=CELL,VOICE:" + vEscape(c.Phone) + "\r\n")
	}
	if wa := waDigits(c.WhatsApp); wa != "" && c.WhatsApp != c.Phone {
		b.WriteString("TEL;TYPE=CELL:" + vEscape("+"+wa) + "\r\n")
	}
	if c.Email != "" {
		b.WriteString("EMAIL;TYPE=WORK:" + vEscape(c.Email) + "\r\n")
	}
	if c.Website != "" {
		b.WriteString("URL:" + vEscape(c.Website) + "\r\n")
	}
	if c.Location != "" {
		b.WriteString("ADR;TYPE=WORK:;;" + vEscape(c.Location) + ";;;;\r\n")
	}
	note := "Powered by YoInfo — " + cardURL(c.Slug)
	if c.Tagline != "" {
		note = c.Tagline + " — " + note
	}
	b.WriteString("NOTE:" + vEscape(note) + "\r\n")
	b.WriteString("END:VCARD\r\n")
	return b.String()
}

// CardVCF serves the "Save contact" download for a card.
func (d *Deps) CardVCF(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(chi.URLParam(r, "slug"))
	c, err := d.DB.Exhibitors.CardBySlug(r.Context(), slug)
	if err != nil {
		d.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+c.Slug+`.vcf"`)
	_, _ = w.Write([]byte(buildCardVCard(c)))
}
