package handlers

import "testing"

func TestNormalizeCardSlug(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
		ok   bool
	}{
		{name: "already safe", raw: "inyange-industries", want: "inyange-industries", ok: true},
		{name: "friendly input", raw: "  Inyange Industries!  ", want: "inyange-industries", ok: true},
		{name: "reserved route", raw: "Admin", ok: false},
		{name: "reserved redirect", raw: "Edupoto", ok: false},
		{name: "too short", raw: "ab", ok: false},
		{name: "empty", raw: "---", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := normalizeCardSlug(tt.raw)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("normalizeCardSlug(%q) = (%q, %v), want (%q, %v)", tt.raw, got, ok, tt.want, tt.ok)
			}
		})
	}
}
