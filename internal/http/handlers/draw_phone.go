package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

var drawPhoneLookupLimiter = struct {
	sync.Mutex
	windows map[string]*leadWindow
}{windows: map[string]*leadWindow{}}

func drawPhoneLookupAllowed(ip string) bool {
	drawPhoneLookupLimiter.Lock()
	defer drawPhoneLookupLimiter.Unlock()
	now := time.Now()
	window := drawPhoneLookupLimiter.windows[ip]
	if window == nil || now.Sub(window.start) > 10*time.Minute {
		drawPhoneLookupLimiter.windows[ip] = &leadWindow{start: now, count: 1}
		return true
	}
	window.count++
	return window.count <= 12
}

func drawRWPhone(r *http.Request) (local, msisdn string, ok bool) {
	if strings.TrimSpace(r.PostFormValue("country_code")) != "+250" {
		return "", "", false
	}
	return normalizeRWPhone(r.PostFormValue("phone"))
}

func drawJSON(w http.ResponseWriter, status int, payload map[string]string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// DrawNameLookup lets the browser preview the account-holder name, but
// DrawStart repeats the validation and never trusts this response as proof.
func (d *Deps) DrawNameLookup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil || !validDrawCSRF(r) {
		drawJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request."})
		return
	}
	if !drawPhoneLookupAllowed(clientIP(r)) {
		drawJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many checks. Wait a few minutes and try again."})
		return
	}
	local, _, ok := drawRWPhone(r)
	if !ok {
		drawJSON(w, http.StatusBadRequest, map[string]string{"error": "Enter a valid Rwandan mobile number."})
		return
	}
	name, err := d.Pay.ValidateRWMobile(r.Context(), local)
	if err != nil {
		d.Log.Info("draw phone validation failed", "phone_suffix", local[len(local)-3:], "err", err)
		drawJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "We could not verify that Mobile Money number."})
		return
	}
	drawJSON(w, http.StatusOK, map[string]string{"name": name})
}
