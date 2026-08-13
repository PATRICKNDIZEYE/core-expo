package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"time"
)

const (
	SessionCookieName = "expo_hub_sid"
	// Expo users should not have to sign in again during the event. This
	// persistent lifetime comfortably covers the full Expo season while the
	// user can still end it immediately by signing out.
	SessionDuration   = 180 * 24 * time.Hour
	sessionTokenBytes = 32
	csrfTokenBytes    = 24
)

const AdminSessionCookieName = "expo_hub_admin_sid"

func SetAdminSessionCookie(w http.ResponseWriter, value string, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: AdminSessionCookieName, Value: value, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, Expires: time.Now().Add(SessionDuration), MaxAge: int(SessionDuration.Seconds())})
}

func ClearAdminSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: AdminSessionCookieName, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: -1})
}

// NewSessionToken returns (cookie value, sha256(cookie value)) so the plain
// value goes to the client and only the hash is stored server-side.
func NewSessionToken() (cookieValue string, hash []byte, err error) {
	raw := make([]byte, sessionTokenBytes)
	if _, err = rand.Read(raw); err != nil {
		return "", nil, err
	}
	cookieValue = base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(cookieValue))
	return cookieValue, sum[:], nil
}

// HashToken returns the sha256 of a raw session cookie value.
func HashToken(cookieValue string) []byte {
	sum := sha256.Sum256([]byte(cookieValue))
	return sum[:]
}

// NewCSRFToken produces a URL-safe random string for form submissions.
func NewCSRFToken() (string, error) {
	raw := make([]byte, csrfTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// SetSessionCookie writes the session cookie with sensible security flags.
// In dev (http) Secure is off; otherwise it's on.
func SetSessionCookie(w http.ResponseWriter, value string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(SessionDuration),
		MaxAge:   int(SessionDuration.Seconds()),
	})
}

// ClearSessionCookie tells the browser to forget its session immediately.
func ClearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// ReadSessionCookie returns the raw cookie value if present.
func ReadSessionCookie(r *http.Request) (string, error) {
	c, err := r.Cookie(SessionCookieName)
	if err != nil {
		return "", err
	}
	if c.Value == "" {
		return "", errors.New("empty session cookie")
	}
	return c.Value, nil
}
