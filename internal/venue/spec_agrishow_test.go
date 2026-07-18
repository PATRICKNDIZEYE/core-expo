package venue

import (
	"math"
	"testing"
)

// Expected values below were cross-checked against a live run of
// generateAgriPlan() in the client app (src/layout/spec.agrishow.ts), then
// translated by subtracting the source gate offset (490, 88) — the same
// transform AgriSpec() applies. A drift here means the port has diverged
// from the source plan.

const eps2 = 1e-6

func almostEqual(a, b float64) bool { return math.Abs(a-b) < eps2 }

func TestAgriSpecCounts(t *testing.T) {
	s := AgriSpec()
	if len(s.FixedBooths) != 99 {
		t.Fatalf("want 99 fixed booths, got %d", len(s.FixedBooths))
	}
	byZone := map[string]int{}
	seen := map[string]bool{}
	for _, fb := range s.FixedBooths {
		byZone[fb.Zone]++
		if seen[fb.Code] {
			t.Fatalf("duplicate booth code %q", fb.Code)
		}
		seen[fb.Code] = true
	}
	want := map[string]int{"AA": 36, "AB": 42, "AL": 8, "AH": 8, "AD": 5}
	for zone, n := range want {
		if byZone[zone] != n {
			t.Errorf("zone %s: want %d booths, got %d", zone, n, byZone[zone])
		}
	}
}

func TestAgriSpecValidates(t *testing.T) {
	if err := AgriSpec().Validate(); err != nil {
		t.Fatalf("AgriSpec() failed Validate(): %v", err)
	}
}

func TestAgriSpecKnownCoords(t *testing.T) {
	s := AgriSpec()
	byCode := map[string]FixedBooth{}
	for _, fb := range s.FixedBooths {
		byCode[fb.Zone+"/"+fb.Code] = fb
	}

	cases := []struct {
		key            string
		x0, y0, x1, y1 float64
		doorX, doorY   float64
	}{
		// strip stand, east group row 0 (source id "25", zone "A")
		{"AA/25", -103.28125, 189.61458333333331, -98.265625, 196.09375, -103.28125, 192.85416666666663},
		// livestock stall 85 (west end of the row)
		{"AL/85", -182.96875, 185.0625, -178.640625, 195.40625, -180.8046875, 185.0625},
		// hall 6
		{"AH/6", -122.5, 50, -114.5, 58, -122.5, 54},
		// demonstration plot 1
		{"AD/D1", -366.2, 30.1, -361.2, 35.1, -363.7, 32.6},
	}
	for _, c := range cases {
		fb, ok := byCode[c.key]
		if !ok {
			t.Errorf("%s: not found", c.key)
			continue
		}
		if !almostEqual(fb.X0, c.x0) || !almostEqual(fb.Y0, c.y0) || !almostEqual(fb.X1, c.x1) || !almostEqual(fb.Y1, c.y1) {
			t.Errorf("%s: rect = (%.6f,%.6f,%.6f,%.6f), want (%.6f,%.6f,%.6f,%.6f)",
				c.key, fb.X0, fb.Y0, fb.X1, fb.Y1, c.x0, c.y0, c.x1, c.y1)
		}
		if !almostEqual(fb.DoorX, c.doorX) || !almostEqual(fb.DoorY, c.doorY) {
			t.Errorf("%s: door = (%.6f,%.6f), want (%.6f,%.6f)", c.key, fb.DoorX, fb.DoorY, c.doorX, c.doorY)
		}
	}
}

func TestAgriSpecCorridorCount(t *testing.T) {
	if n := len(AgriSpec().Corridors); n != 77 {
		t.Fatalf("want 77 corridor segments, got %d", n)
	}
}

func TestAgriSpecMainGateAtOrigin(t *testing.T) {
	s := AgriSpec()
	if s.Gate.X != 0 || s.Gate.Y != 0 {
		t.Fatalf("main gate should sit at package origin (0,0), got (%v,%v)", s.Gate.X, s.Gate.Y)
	}
}
