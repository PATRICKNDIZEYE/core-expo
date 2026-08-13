package payments

import (
	"strings"
	"testing"
)

func TestDigitalBusinessCardAndKTStarterPrices(t *testing.T) {
	card, ok := RITFPackage("starter")
	if !ok {
		t.Fatal("Digital Business Card package is missing")
	}
	if card.PriceRWF != 20000 || card.VATRate != 0 || card.VATRWF != 0 || card.AmountRWF != 20000 {
		t.Fatalf("Digital Business Card invoice = base %d, VAT %d%%/%d, total %d; want 20000 with no VAT", card.PriceRWF, card.VATRate, card.VATRWF, card.AmountRWF)
	}
	if strings.Contains(strings.ToLower(card.Name), "registration") {
		t.Fatalf("optional card name implies a registration fee: %q", card.Name)
	}

	kt, ok := RITFPackage("kt_starter")
	if !ok {
		t.Fatal("Kigali Today Starter package is missing")
	}
	if kt.AmountRWF != 1000000 {
		t.Fatalf("Kigali Today Starter amount = %d, want 1000000", kt.AmountRWF)
	}
}

func TestOptionalCardIsDefaultAndMediaTiersStartAtOneMillion(t *testing.T) {
	if len(RITFPackages) == 0 || RITFPackages[0].Code != "starter" {
		t.Fatal("RWF 20,000 Digital Business Card must remain the first/default optional package")
	}
	if RITFPackages[0].AmountRWF != 20000 {
		t.Fatalf("default Digital Business Card total = %d, want 20000", RITFPackages[0].AmountRWF)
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
