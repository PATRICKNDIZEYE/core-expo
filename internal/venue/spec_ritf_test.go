package venue

import "testing"

// Cross-checked against yoguide's ritf-booths.ts (the extraction the client
// app renders): 798 stands, 16 zones, corridor polylines totalling 62
// segments. A drift here means the port has diverged from the source plan.

func TestRitfSpecCounts(t *testing.T) {
	s := RitfSpec()
	if len(s.FixedBooths) != 798 {
		t.Fatalf("want 798 fixed booths, got %d", len(s.FixedBooths))
	}
	zoneOK := map[string]bool{}
	for _, z := range RitfZones {
		zoneOK[z.ID] = true
	}
	seen := map[string]bool{}
	for _, fb := range s.FixedBooths {
		if seen[fb.Code] {
			t.Fatalf("duplicate booth code %q", fb.Code)
		}
		seen[fb.Code] = true
		if !zoneOK[fb.Zone] {
			t.Fatalf("booth %s: zone %q not in RitfZones", fb.Code, fb.Zone)
		}
	}
}

func TestRitfSpecValidates(t *testing.T) {
	if err := RitfSpec().Validate(); err != nil {
		t.Fatalf("RitfSpec() failed Validate(): %v", err)
	}
}

func TestRitfSpecCorridorCount(t *testing.T) {
	if n := len(RitfSpec().Corridors); n != 62 {
		t.Fatalf("want 62 corridor segments, got %d", n)
	}
}

func TestRitfSpecMainGateAtOrigin(t *testing.T) {
	s := RitfSpec()
	if s.Gate.X != 0 || s.Gate.Y != 0 {
		t.Fatalf("main gate should sit at package origin (0,0), got (%v,%v)", s.Gate.X, s.Gate.Y)
	}
	for _, p := range s.POIs {
		if p.ID == "gate" && (!almostEqual(p.X, 0) || !almostEqual(p.Y, 0)) {
			t.Fatalf("gate POI should sit at origin, got (%v,%v)", p.X, p.Y)
		}
	}
}

// The recentring is a pure translation, so booth sizes must match the source
// extraction exactly. F24-SS is the first stand in ritf-booths.ts:
// x 252.62..257.17, y 207.47..212.2, door on the south edge at x 254.9.
func TestRitfSpecKnownBoothSize(t *testing.T) {
	s := RitfSpec()
	for _, fb := range s.FixedBooths {
		if fb.Code != "F24-SS" {
			continue
		}
		if fb.Zone != "SS" {
			t.Errorf("F24-SS: zone = %q, want SS", fb.Zone)
		}
		if !almostEqual(fb.X1-fb.X0, 4.55) || !almostEqual(fb.Y1-fb.Y0, 4.73) {
			t.Errorf("F24-SS: size = %.2f x %.2f, want 4.55 x 4.73", fb.X1-fb.X0, fb.Y1-fb.Y0)
		}
		if !almostEqual(fb.DoorY, fb.Y0) || fb.DoorX < fb.X0 || fb.DoorX > fb.X1 {
			t.Errorf("F24-SS: door (%.2f,%.2f) not on the south edge of (%.2f..%.2f, %.2f)",
				fb.DoorX, fb.DoorY, fb.X0, fb.X1, fb.Y0)
		}
		return
	}
	t.Fatal("booth F24-SS not found")
}
