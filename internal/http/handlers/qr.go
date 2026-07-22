package handlers

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	qrcode "github.com/skip2/go-qrcode"
)

// QRSign renders a printable A4/A5-friendly page with an inline SVG QR code
// pointing at the storefront URL. Physical stands print this and stick it up.
// Inline SVG keeps the QR crisp at any zoom or print DPI — no raster fuzz.
type qrPageData struct {
	Code    string
	Target  string
	Name    string
	Zone    string
	SVG     string
	PrintCSS bool
}

func (d *Deps) QRSign(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))
	expo := d.Expo(r)
	// Look up the exhibitor for a nicer print label. If missing, still render
	// the QR — a bare code is useful for un-assigned booths too.
	name := ""
	zone := ""
	if e, err := d.DB.Exhibitors.PublicByBoothCode(r.Context(), expo.ID, code); err == nil {
		name = e.Name
		zone = e.ZoneID
	} else if b, err := d.DB.Venue.BoothByCode(r.Context(), expo.ID, code); err == nil {
		zone = b.ZoneID
	}

	// Prefer the visitor guide app deep link — scanning at the fair should open
	// the map + storefront, not this CMS. Falls back to our own storefront for
	// expos without a guide deployment.
	target := guideStandURL(expo.ID, code)
	if target == "" {
		target = publicBaseURL(r) + "/" + expo.ID + "/stands/" + code
	}

	svg, err := renderQRSVG(target, 260)
	if err != nil {
		d.Log.Error("qr encode", "err", err)
		http.Error(w, "qr error", 500)
		return
	}
	d.Render(w, r, "qr", "Stand "+code, qrPageData{
		Code: code, Target: target, Name: name, Zone: zone, SVG: svg, PrintCSS: true,
	})
}

// renderQRSVG builds an SVG QR from a boolean bitmap. Rects-per-module keeps
// the file small and the rendering pixel-perfect at any print size.
func renderQRSVG(text string, sizePx int) (string, error) {
	q, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return "", err
	}
	q.DisableBorder = true
	bitmap := q.Bitmap()
	n := len(bitmap)
	if n == 0 {
		return "", fmt.Errorf("empty bitmap")
	}
	quiet := 4 // 4 modules of quiet zone recommended by the QR spec
	total := n + 2*quiet
	var buf bytes.Buffer
	fmt.Fprintf(&buf,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" shape-rendering="crispEdges">`,
		sizePx, sizePx, total, total)
	buf.WriteString(`<rect width="100%" height="100%" fill="#fff"/>`)
	for y, row := range bitmap {
		for x, on := range row {
			if !on {
				continue
			}
			fmt.Fprintf(&buf, `<rect x="%d" y="%d" width="1" height="1" fill="#000"/>`, x+quiet, y+quiet)
		}
	}
	buf.WriteString(`</svg>`)
	return buf.String(), nil
}

// publicBaseURL builds a canonical origin from the request. Honours common
// reverse-proxy headers so the QR encodes the user-visible URL even when the
// app terminates behind nginx/caddy.
func publicBaseURL(r *http.Request) string {
	scheme := "http"
	if v := r.Header.Get("X-Forwarded-Proto"); v != "" {
		scheme = v
	} else if r.TLS != nil {
		scheme = "https"
	}
	host := r.Host
	if v := r.Header.Get("X-Forwarded-Host"); v != "" {
		host = v
	}
	return scheme + "://" + host
}
