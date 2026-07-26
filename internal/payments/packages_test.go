package payments

import (
	"strings"
	"testing"
)

func TestVisibilityAndKTStarterPrices(t *testing.T) {
	visibility, ok := RITFPackage("starter")
	if !ok {
		t.Fatal("visibility Starter package is missing")
	}
	if visibility.AmountRWF != 50000 {
		t.Fatalf("visibility Starter amount = %d, want 50000", visibility.AmountRWF)
	}
	if strings.Contains(strings.ToLower(visibility.Name), "ritf") || strings.Contains(strings.ToLower(visibility.Name), "registration") {
		t.Fatalf("visibility Starter name implies official registration: %q", visibility.Name)
	}

	kt, ok := RITFPackage("kt_starter")
	if !ok {
		t.Fatal("Kigali Today Starter package is missing")
	}
	if kt.AmountRWF != 1000000 {
		t.Fatalf("Kigali Today Starter amount = %d, want 1000000", kt.AmountRWF)
	}
}
