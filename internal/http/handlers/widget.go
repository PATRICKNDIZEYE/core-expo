package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/db"
)

type widgetConfig struct {
	Enabled   bool              `json:"enabled"`
	Expo      string            `json:"expo"`
	IntroMode string            `json:"introMode"`
	Labels    map[string]string `json:"labels"`
	TargetURL string            `json:"targetUrl"`
	FeedURL   string            `json:"feedUrl"`
	QRURL     string            `json:"qrUrl"`
	Product   *apiProductDay    `json:"product,omitempty"`
	RefreshIn int               `json:"refreshIn"`
}

// WidgetConfig is fetched by every partner embed. It is deliberately small
// and briefly cached: KT can rotate the opening creative without asking every
// publisher to replace its script tag.
func (d *Deps) WidgetConfig(w http.ResponseWriter, r *http.Request) {
	expoID := strings.TrimSpace(r.URL.Query().Get("expo"))
	if expoID == "" {
		expoID = consoleExpoID
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=180")
	if !d.knownExpo(r.Context(), expoID) {
		http.Error(w, `{"error":"unknown expo"}`, http.StatusNotFound)
		return
	}
	expo, err := d.DB.Expos.ByID(r.Context(), expoID)
	if err != nil {
		d.Log.Error("widget config", "err", err)
		http.Error(w, `{"error":"server error"}`, http.StatusInternalServerError)
		return
	}
	base := publicBaseURL(r)
	cfg := widgetConfig{
		Enabled: expo.WidgetEnabled, Expo: expo.ID, IntroMode: expo.WidgetIntroMode,
		Labels:    map[string]string{"rw": expo.WidgetLabelRW, "en": expo.WidgetLabelEN, "fr": expo.WidgetLabelFR},
		TargetURL: expo.WidgetTargetURL,
		FeedURL:   base + "/api/yoinfo/posts?expo=" + url.QueryEscape(expo.ID),
		QRURL:     base + "/api/widget/qr.svg?expo=" + url.QueryEscape(expo.ID),
		RefreshIn: 120,
	}
	if expo.WidgetIntroMode != "qr" {
		if fp, ferr := d.DB.Program.CurrentFeaturedProduct(r.Context(), expoID, time.Now().In(kigaliTZ)); ferr == nil {
			imageURL := fp.ImageURL
			if strings.HasPrefix(imageURL, "/") {
				imageURL = base + imageURL
			}
			product := apiProductDayProduct{Name: fp.ProductName, Description: fp.ProductDescription, ImageURL: imageURL}
			if fp.PriceCents != nil {
				product.Price = formatRWF(*fp.PriceCents)
			}
			cfg.Product = &apiProductDay{
				ID: fp.ID, Date: fp.FeatureDate.Format("2006-01-02"), Eyebrow: fp.Eyebrow,
				Note: fp.Note, Booth: fp.BoothCode, Product: product,
				Exhibitor: apiProductDayExhibitor{Name: fp.ExhibitorName, Slug: fp.ExhibitorSlug},
			}
		} else if !errors.Is(ferr, db.ErrNotFound) {
			d.Log.Error("widget product", "err", ferr)
		}
	}
	_ = json.NewEncoder(w).Encode(cfg)
}

// WidgetQR is an Expo QR creative, not a tracking redirect. The destination is
// visible in KT settings and the SVG stays crisp on both desktop and mobile.
func (d *Deps) WidgetQR(w http.ResponseWriter, r *http.Request) {
	expoID := strings.TrimSpace(r.URL.Query().Get("expo"))
	if expoID == "" {
		expoID = consoleExpoID
	}
	expo, err := d.DB.Expos.ByID(r.Context(), expoID)
	if err != nil || !expo.WidgetEnabled {
		http.NotFound(w, r)
		return
	}
	target := widgetQRTarget(expo.WidgetTargetURL, r.URL.Query().Get("post"), r.URL.Query().Get("lang"))
	svg, err := renderQRSVG(target, 320)
	if err != nil {
		http.Error(w, "qr error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(svg))
}

func widgetQRTarget(base, postID, lang string) string {
	target, err := url.Parse(base)
	if err != nil {
		return base
	}
	query := target.Query()
	postID = strings.TrimSpace(postID)
	if validWidgetPostID(postID) {
		query.Set("view", "yoinfo")
		query.Set("post", postID)
	}
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "rw" || lang == "en" || lang == "fr" {
		query.Set("lang", lang)
	}
	target.RawQuery = query.Encode()
	return target.String()
}

func validWidgetPostID(value string) bool {
	if value == "" || len(value) > 120 {
		return false
	}
	for _, r := range value {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// WidgetPreview is the single link sent to KT. It demonstrates the live
// campaign and contains the stable installation snippet for any web platform.
func (d *Deps) WidgetPreview(w http.ResponseWriter, r *http.Request) {
	base := publicBaseURL(r)
	scriptURL := base + "/static/js/yoinfo-widget.js"
	snippet := `<script async src="` + scriptURL + `" data-expo="ritf" data-lang="rw"></script>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = fmt.Fprintf(w, `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>YoInfo KT widget</title><style>body{margin:0;font:16px/1.55 system-ui,sans-serif;background:#f5f3f7;color:#18131b}.wrap{max-width:900px;margin:auto;padding:42px 20px}.card{background:white;border:1px solid #e9e2eb;border-radius:22px;padding:26px;box-shadow:0 18px 50px #34143a12}h1{margin:0 0 8px;font-size:clamp(28px,5vw,48px)}p{color:#675d69}code{display:block;overflow:auto;padding:16px;border-radius:12px;background:#171219;color:#fff;font-size:13px}.pill{display:inline-block;padding:6px 10px;border-radius:999px;background:#f7e8f3;color:#9d086c;font-weight:800;font-size:12px}.hint{margin-top:18px;padding:14px;border-left:4px solid #c1027d;background:#fff7fc}</style></head><body><main class="wrap"><section class="card"><span class="pill">LIVE PREVIEW</span><h1>Expo Rwanda 2026 promotion widget</h1><p>This page always loads the production campaign. Add the line below once before the closing &lt;/body&gt; tag on any KT website. Product, QR and promoted posts then update centrally.</p><code>%s</code><p class="hint">Use the launcher at the bottom-right. On a phone the first creative opens as a bottom sheet; on a large screen it stays compact.</p></section></main>%s</body></html>`, template.HTMLEscapeString(snippet), snippet)
}
