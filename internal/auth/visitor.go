package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"time"
)

const (
	VisitorCookieName = "expo_hub_vid"
	visitorTokenBytes = 16
	visitorLifetime   = 90 * 24 * time.Hour
)

// EnsureVisitorID returns a stable per-browser identifier for anonymous
// analytics. If the cookie is missing it creates one and writes it back.
// The identifier is opaque; the analytics table stores only its HMAC-SHA256
// under the session key, so the raw value is never persisted.
func EnsureVisitorID(w http.ResponseWriter, r *http.Request, secure bool) (string, error) {
	if c, err := r.Cookie(VisitorCookieName); err == nil && c.Value != "" {
		return c.Value, nil
	}
	raw := make([]byte, visitorTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	v := base64.RawURLEncoding.EncodeToString(raw)
	http.SetCookie(w, &http.Cookie{
		Name:     VisitorCookieName,
		Value:    v,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(visitorLifetime),
		MaxAge:   int(visitorLifetime.Seconds()),
	})
	return v, nil
}

// HMACVisitor returns HMAC-SHA256(visitorID) using the server key. This is
// what analytics writes to the database so the raw cookie is never stored.
func HMACVisitor(key []byte, visitorID string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(visitorID))
	return m.Sum(nil)
}
