package handlers

import (
	"testing"
	"time"
)

func TestParseKigaliDateTime(t *testing.T) {
	got, err := parseKigaliDateTime("2026-08-04T14:30")
	if err != nil || got == nil {
		t.Fatalf("parseKigaliDateTime returned %v, %v", got, err)
	}
	_, offset := got.Zone()
	if got.Hour() != 14 || got.Minute() != 30 || offset != 2*60*60 {
		t.Fatalf("parsed Kigali time = %v", got)
	}
	if got.UTC().Format(time.RFC3339) != "2026-08-04T12:30:00Z" {
		t.Fatalf("UTC instant = %s", got.UTC().Format(time.RFC3339))
	}
}

func TestValidPublicationURL(t *testing.T) {
	for _, raw := range []string{"", "https://www.kigalitoday.com/story", "http://radio.example/audio"} {
		if !validPublicationURL(raw) {
			t.Fatalf("expected valid publication URL %q", raw)
		}
	}
	for _, raw := range []string{"kigalitoday.com/story", "javascript:alert(1)", "https://"} {
		if validPublicationURL(raw) {
			t.Fatalf("expected invalid publication URL %q", raw)
		}
	}
}
