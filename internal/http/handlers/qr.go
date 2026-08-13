package handlers

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	qrcode "github.com/yeqown/go-qrcode/v2"
)

// QRSign renders a printable A4/A5-friendly page with an inline SVG QR code
// pointing at the storefront URL. Physical stands print this and stick it up.
// Inline SVG keeps the QR crisp at any zoom or print DPI — no raster fuzz.
type qrPageData struct {
	Code     string
	Target   string
	Name     string
	Zone     string
	SVG      string
	PrintCSS bool
}

func (d *Deps) QRSign(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))
	expo := d.Expo(r)
	// Look up the exhibitor for the print label and card slug. If missing,
	// still render the QR — a bare code is useful for un-assigned booths too.
	name := ""
	zone := ""
	target := ""
	if e, err := d.DB.Exhibitors.PublicByBoothCode(r.Context(), expo.ID, code); err == nil {
		name = e.Name
		zone = e.ZoneID
		// Scanning opens the exhibitor's digital business card — one clean
		// screen with contacts and a save button, not the CMS.
		target = exhibitorCardURL(e.Exhibitor)
	} else if b, err := d.DB.Venue.BoothByCode(r.Context(), expo.ID, code); err == nil {
		zone = b.ZoneID
	}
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
	bitmap, err := encodeQRBitmap(text)
	if err != nil {
		return "", err
	}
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

func encodeQRBitmap(text string) ([][]bool, error) {
	q, err := qrcode.NewWith(text, qrcode.WithErrorCorrectionLevel(qrcode.ErrorCorrectionMedium))
	if err != nil {
		return nil, err
	}
	collector := &qrBitmapWriter{}
	if err := q.Save(collector); err != nil {
		return nil, err
	}
	return collector.bitmap, nil
}

type qrBitmapWriter struct{ bitmap [][]bool }

func (w *qrBitmapWriter) Write(matrix qrcode.Matrix) error {
	w.bitmap = matrix.Bitmap()
	return nil
}

func (w *qrBitmapWriter) Close() error { return nil }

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
