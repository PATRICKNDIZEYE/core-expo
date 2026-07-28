package db

import "testing"

func TestRegistrationCodesStartAtThreeDigits(t *testing.T) {
	tests := map[int64]string{1: "001", 9: "009", 10: "010", 999: "999", 1000: "1000"}
	for id, want := range tests {
		if got := registrationCode(id); got != want {
			t.Fatalf("registrationCode(%d) = %q, want %q", id, got, want)
		}
	}
	for _, raw := range []string{"001", " 010 ", "1000"} {
		if _, ok := parseRegistrationCode(raw); !ok {
			t.Fatalf("parseRegistrationCode(%q) rejected a valid code", raw)
		}
	}
	for _, raw := range []string{"", "000", "-1", "abc"} {
		if _, ok := parseRegistrationCode(raw); ok {
			t.Fatalf("parseRegistrationCode(%q) accepted an invalid code", raw)
		}
	}
}
