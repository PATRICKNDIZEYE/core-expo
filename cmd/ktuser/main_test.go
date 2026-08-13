package main

import "testing"

func TestValidOperatorPassword(t *testing.T) {
	tests := []struct {
		password string
		valid    bool
	}{
		{"LongEnough2026", true},
		{"twelveletters", false},
		{"123456789012", false},
		{"Short1", false},
		{"Kwamamaza2026Secure", true},
	}
	for _, tt := range tests {
		if got := validOperatorPassword(tt.password); got != tt.valid {
			t.Fatalf("validOperatorPassword(%q)=%v want %v", tt.password, got, tt.valid)
		}
	}
}
