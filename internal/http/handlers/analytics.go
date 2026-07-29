package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/db"
)

// Allowed event kinds. Anything else is rejected at ingest.
var allowedEventKinds = map[string]struct{}{
	"view_home":          {},
	"view_storefront":    {},
	"view_stands":        {},
	"view_map":           {},
	"view_events":        {},
	"search":             {},
	"directions":         {},
	"journey_step":       {},
	"live_view":          {},
	"category_filter":    {},
	"share_stand":        {},
	"widget_impression":  {},
	"widget_open":        {},
	"widget_item_view":   {},
	"widget_item_engage": {},
	"widget_scroll":      {},
	"widget_click":       {},
	"widget_dismiss":     {},
	"visit":              {},
	"audience_selected":  {},
	"enter_expo":         {},
	"view_product":       {},
	"view_place":         {},
	"route_end":          {},
	"share_app":          {},
}

var analyticsSourceClean = regexp.MustCompile(`[^a-zA-Z0-9._:-]+`)

// ingestPayload is the JSON body the browser can POST to /a/e.
type ingestPayload struct {
	Kind        string         `json:"kind"`
	Expo        string         `json:"expo,omitempty"`
	BoothCode   string         `json:"booth,omitempty"`
	ExhibitorID string         `json:"exhibitor,omitempty"` // UUID string
	CategoryID  int            `json:"category,omitempty"`
	Meta        map[string]any `json:"meta,omitempty"`
	SessionID   string         `json:"session,omitempty"`
}

func (d *Deps) AnalyticsPreflight(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.WriteHeader(http.StatusNoContent)
}

// AnalyticsIngest receives events from the browser via HTMX or a plain fetch().
// It's designed to be dirt-cheap: parse the body, validate, enqueue, done.
// Persistence happens asynchronously in the Ingestor.
func (d *Deps) AnalyticsIngest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	// Limit body size to prevent abuse. 4 KiB is plenty for a beacon.
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		http.Error(w, "bad body", 400)
		return
	}
	var p ingestPayload
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	if _, ok := allowedEventKinds[p.Kind]; !ok {
		http.Error(w, "bad kind", 400)
		return
	}

	e := db.EventRow{
		Kind:        p.Kind,
		SessionHash: d.VisitorHash(r),
		OccurredAt:  time.Now().UTC(),
		NetworkHash: auth.HMACVisitor(d.Cfg.SessionKey, "analytics-network:"+clientIP(r)),
	}
	e.DeviceType, e.OSFamily, e.Browser = analyticsDevice(r.UserAgent())
	e.Source = analyticsSource(p.Meta, r)
	// Third-party cookie blocking is normal on publisher sites. The widget
	// supplies its own random local identifier so unique-session analytics stay
	// useful without collecting a phone, email, IP or publisher account.
	if validWidgetSession(p.SessionID) {
		e.SessionHash = auth.HMACVisitor(d.Cfg.SessionKey, "widget:"+p.SessionID)
	}
	// The expo dimension must pass the FK, so validate against the known set;
	// bad values are dropped rather than failing the whole ingest batch.
	if p.Expo != "" && d.knownExpo(r.Context(), p.Expo) {
		e.ExpoID = &p.Expo
	}
	if p.BoothCode != "" {
		c := strings.ToUpper(p.BoothCode)
		e.BoothCode = &c
	}
	if p.ExhibitorID != "" {
		if id, err := uuid.Parse(p.ExhibitorID); err == nil {
			e.ExhibitorID = &id
		}
	}
	if p.CategoryID > 0 {
		e.CategoryID = &p.CategoryID
	}
	if p.Meta != nil {
		if b, err := json.Marshal(p.Meta); err == nil {
			e.Meta = b
		}
	}
	if d.Ing != nil {
		d.Ing.Push(e)
	}
	w.WriteHeader(http.StatusNoContent)
}

func analyticsSource(meta map[string]any, r *http.Request) string {
	source := ""
	if raw, ok := meta["source"].(string); ok {
		source = raw
	}
	if source == "" {
		if ref := r.Referer(); ref != "" {
			source = "referrer"
		} else {
			source = "direct-or-existing-qr"
		}
	}
	source = strings.Trim(analyticsSourceClean.ReplaceAllString(source, "-"), "-.")
	if len(source) > 64 {
		source = source[:64]
	}
	if source == "" {
		return "unknown"
	}
	return strings.ToLower(source)
}

func analyticsDevice(userAgent string) (device, osName, browser string) {
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "bot"), strings.Contains(ua, "crawler"), strings.Contains(ua, "spider"):
		device = "bot"
	case strings.Contains(ua, "ipad"), strings.Contains(ua, "tablet"),
		strings.Contains(ua, "android") && !strings.Contains(ua, "mobile"):
		device = "tablet"
	case strings.Contains(ua, "mobile"), strings.Contains(ua, "iphone"), strings.Contains(ua, "android"):
		device = "mobile"
	default:
		device = "desktop"
	}
	switch {
	case strings.Contains(ua, "android"):
		osName = "Android"
	case strings.Contains(ua, "iphone"), strings.Contains(ua, "ipad"), strings.Contains(ua, "ipod"):
		osName = "iOS"
	case strings.Contains(ua, "windows"):
		osName = "Windows"
	case strings.Contains(ua, "mac os"), strings.Contains(ua, "macintosh"):
		osName = "macOS"
	case strings.Contains(ua, "linux"):
		osName = "Linux"
	default:
		osName = "Other"
	}
	switch {
	case strings.Contains(ua, "edg/"), strings.Contains(ua, "edgios"):
		browser = "Edge"
	case strings.Contains(ua, "opr/"), strings.Contains(ua, "opera"):
		browser = "Opera"
	case strings.Contains(ua, "crios"), strings.Contains(ua, "chrome"):
		browser = "Chrome"
	case strings.Contains(ua, "fxios"), strings.Contains(ua, "firefox"):
		browser = "Firefox"
	case strings.Contains(ua, "safari"):
		browser = "Safari"
	default:
		browser = "Other"
	}
	return
}

func validWidgetSession(v string) bool {
	if len(v) < 12 || len(v) > 80 {
		return false
	}
	for _, r := range v {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// AnalyticsSSE streams live events to any admin subscriber. Uses Server-Sent
// Events so a single long-lived HTTP connection carries a firehose of updates.
// A stuck browser cannot backpressure the ingest path — LiveBus.Publish drops
// on slow subscribers.
func (d *Deps) AnalyticsSSE(w http.ResponseWriter, r *http.Request) {
	sess := d.Session(r)
	if sess == nil || sess.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // nginx: don't buffer

	ch, cancel := d.Live.Subscribe()
	defer cancel()

	// Initial hello — lets the client detect a good connection.
	fmt.Fprintf(w, "event: hello\ndata: {\"ok\":true}\n\n")
	flusher.Flush()

	pingT := time.NewTicker(15 * time.Second)
	defer pingT.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case e, ok := <-ch:
			if !ok {
				return
			}
			payload := map[string]any{
				"kind":    e.Kind,
				"at":      e.OccurredAt.Format(time.RFC3339),
				"visitor": shortAnalyticsHash(e.SessionHash, 4),
				"network": shortAnalyticsHash(e.NetworkHash, 3),
				"device":  e.DeviceType,
				"os":      e.OSFamily,
				"browser": e.Browser,
				"source":  e.Source,
			}
			if e.BoothCode != nil {
				payload["booth"] = *e.BoothCode
			}
			if e.ExhibitorID != nil {
				payload["exhibitor"] = e.ExhibitorID.String()
			}
			if e.CategoryID != nil {
				payload["category"] = *e.CategoryID
			}
			if len(e.Meta) > 0 {
				var meta map[string]any
				if json.Unmarshal(e.Meta, &meta) == nil {
					payload["meta"] = meta
				}
			}
			b, _ := json.Marshal(payload)
			fmt.Fprintf(w, "event: e\ndata: %s\n\n", b)
			flusher.Flush()
		case <-pingT.C:
			// Comment line keeps middleboxes from closing the connection.
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func shortAnalyticsHash(value []byte, bytes int) string {
	if len(value) < bytes {
		return "—"
	}
	return strings.ToUpper(fmt.Sprintf("%x", value[:bytes]))
}
