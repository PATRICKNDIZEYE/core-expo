package auth

import (
	"bytes"
	"crypto/sha256"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewSessionToken_ClientAndHashConsistent(t *testing.T) {
	val, hash, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	if val == "" {
		t.Fatal("empty cookie value")
	}
	// The stored hash must equal SHA-256 of the cookie value. Otherwise a
	// legitimate client cookie would fail to look up its session.
	sum := sha256.Sum256([]byte(val))
	if !bytes.Equal(sum[:], hash) {
		t.Fatalf("hash mismatch: got %x want %x", hash, sum)
	}
	// HashToken should reproduce the same result.
	if !bytes.Equal(hash, HashToken(val)) {
		t.Fatalf("HashToken diverges from NewSessionToken")
	}
}

func TestNewCSRFToken_LengthAndUniqueness(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		tok, err := NewCSRFToken()
		if err != nil {
			t.Fatal(err)
		}
		if len(tok) < 20 {
			t.Fatalf("csrf token unexpectedly short: %d", len(tok))
		}
		if seen[tok] {
			t.Fatalf("csrf token collision after %d iterations", i)
		}
		seen[tok] = true
	}
}

func TestSessionCookieCoversFullExpoSeason(t *testing.T) {
	if SessionDuration < 180*24*time.Hour {
		t.Fatalf("SessionDuration = %s, want at least 180 days", SessionDuration)
	}

	rec := httptest.NewRecorder()
	before := time.Now()
	SetSessionCookie(rec, "test-token", true)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("SetSessionCookie wrote %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.MaxAge != int(SessionDuration.Seconds()) {
		t.Fatalf("cookie MaxAge = %d, want %d", cookie.MaxAge, int(SessionDuration.Seconds()))
	}
	if cookie.Expires.Before(before.Add(SessionDuration - time.Minute)) {
		t.Fatalf("cookie expiry %s does not cover SessionDuration %s", cookie.Expires, SessionDuration)
	}
	if !cookie.HttpOnly || !cookie.Secure {
		t.Fatal("long-lived session cookie must remain HttpOnly and Secure")
	}
}

func TestHMACVisitor_Deterministic(t *testing.T) {
	key := []byte("this-is-a-fake-session-key-32-bytes")
	a := HMACVisitor(key, "visitor-abc")
	b := HMACVisitor(key, "visitor-abc")
	if !bytes.Equal(a, b) {
		t.Fatalf("HMAC should be deterministic for same input")
	}
	c := HMACVisitor(key, "visitor-xyz")
	if bytes.Equal(a, c) {
		t.Fatalf("HMAC should differ for different inputs")
	}
}
