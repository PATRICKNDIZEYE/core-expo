package db

import "testing"

func TestRegistrationCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		id   int64
		want string
	}{
		{id: 1, want: "001EXPO2026"},
		{id: 42, want: "042EXPO2026"},
		{id: 1000, want: "1000EXPO2026"},
	}
	for _, tt := range tests {
		if got := registrationCode(tt.id); got != tt.want {
			t.Errorf("registrationCode(%d) = %q, want %q", tt.id, got, tt.want)
		}
	}
}

func TestParseRegistrationCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		id   int64
		ok   bool
	}{
		{name: "canonical", raw: "001EXPO2026", id: 1, ok: true},
		{name: "canonical lowercase", raw: "042expo2026", id: 42, ok: true},
		{name: "canonical with whitespace", raw: " 007EXPO2026 ", id: 7, ok: true},
		{name: "legacy numeric code", raw: "001", id: 1, ok: true},
		{name: "empty", raw: "", ok: false},
		{name: "suffix only", raw: "EXPO2026", ok: false},
		{name: "wrong suffix", raw: "001EXPO2025", ok: false},
		{name: "zero", raw: "000EXPO2026", ok: false},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			id, ok := parseRegistrationCode(tt.raw)
			if id != tt.id || ok != tt.ok {
				t.Fatalf("parseRegistrationCode(%q) = (%d, %v), want (%d, %v)", tt.raw, id, ok, tt.id, tt.ok)
			}
		})
	}
}
