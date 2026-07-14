package auth

import (
	"bytes"
	"crypto/sha256"
	"testing"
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
