package handlers

import "testing"

func TestParseYoInfoBusinessNumber(t *testing.T) {
	tests := []struct {
		raw   string
		want  int
		valid bool
	}{
		{"", 0, true}, {"50000", 0, false}, {"50001", 50001, true},
		{"99999", 99999, true}, {"100000", 0, false}, {"50A01", 0, false},
	}
	for _, tc := range tests {
		got, err := parseYoInfoBusinessNumber(tc.raw)
		if !tc.valid && err == nil {
			t.Errorf("%q accepted", tc.raw)
			continue
		}
		if !tc.valid {
			continue
		}
		if err != nil {
			t.Errorf("%q rejected: %v", tc.raw, err)
			continue
		}
		if tc.raw == "" && got != nil {
			t.Errorf("blank = %v, want nil", *got)
		}
		if tc.raw != "" && (got == nil || *got != tc.want) {
			t.Errorf("%q = %v, want %d", tc.raw, got, tc.want)
		}
	}
}
