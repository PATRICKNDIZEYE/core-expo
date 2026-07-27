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

func TestRITFStarterIsDefaultAndMediaTiersStartAtOneMillion(t *testing.T) {
	if len(RITFPackages) == 0 || RITFPackages[0].Code != "starter" {
		t.Fatal("RWF 50,000 visibility Starter must remain the first/default RITF package")
	}
	if RITFPackages[0].AmountRWF != 50000 {
		t.Fatalf("default Starter amount = %d, want 50000", RITFPackages[0].AmountRWF)
	}
	for _, pkg := range RITFPackages[1:] {
		if pkg.AmountRWF < 1000000 {
			t.Errorf("optional media package %q amount = %d; want at least 1000000", pkg.Code, pkg.AmountRWF)
		}
	}
}

func TestEveryRITFPackageHasLocalizedCheckoutDetails(t *testing.T) {
	for _, pkg := range RITFPackages {
		for _, lang := range []string{"en", "rw", "fr"} {
			detail, ok := pkg.Details[lang]
			if !ok {
				t.Errorf("package %q is missing %s details", pkg.Code, lang)
				continue
			}
			if strings.TrimSpace(detail.Summary) == "" {
				t.Errorf("package %q has no %s summary", pkg.Code, lang)
			}
			if len(detail.Includes) == 0 {
				t.Errorf("package %q has no %s inclusions", pkg.Code, lang)
			}
			for i, item := range detail.Includes {
				if strings.TrimSpace(item) == "" {
					t.Errorf("package %q has an empty %s inclusion at %d", pkg.Code, lang, i)
				}
			}
			if pkg.Code != "starter" && pkg.Code != "kt_starter" && strings.TrimSpace(detail.Foundation) == "" {
				t.Errorf("tiered package %q has no %s foundation copy", pkg.Code, lang)
			}
		}
	}
}
