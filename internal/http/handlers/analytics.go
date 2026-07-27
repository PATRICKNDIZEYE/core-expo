package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
}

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
	}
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
				"kind": e.Kind,
				"at":   e.OccurredAt.Format(time.RFC3339),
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
