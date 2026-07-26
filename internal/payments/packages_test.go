package payments

import "testing"

func TestRITFRegistrationAndKTStarterPrices(t *testing.T) {
	registration, ok := RITFPackage("starter")
	if !ok {
		t.Fatal("registration Starter package is missing")
	}
	if registration.AmountRWF != 50000 {
		t.Fatalf("registration Starter amount = %d, want 50000", registration.AmountRWF)
	}

	kt, ok := RITFPackage("kt_starter")
	if !ok {
		t.Fatal("Kigali Today Starter package is missing")
	}
	if kt.AmountRWF != 1000000 {
		t.Fatalf("Kigali Today Starter amount = %d, want 1000000", kt.AmountRWF)
	}
}
