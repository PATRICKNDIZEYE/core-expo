package templates

import (
	"bytes"
	"strings"
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/http/view"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

func TestPaymentRendersStarterBeforeClosedOptionalMediaPackages(t *testing.T) {
	registry, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	data := view.New("Payment", map[string]any{
		"Paid":            nil,
		"Latest":          nil,
		"ShowForm":        true,
		"Enabled":         true,
		"IsRITF":          true,
		"Packages":        payments.RITFPackages,
		"SelectedPackage": payments.RITFPackages[0],
		"Phone":           "0788000000",
		"Email":           "",
	})
	data.Layout = "checkout"
	data.Lang = "en"
	data.CSRF = "test-csrf"
	data.LangURL = map[string]string{"rw": "?lang=rw", "en": "?lang=en", "fr": "?lang=fr"}

	var rendered bytes.Buffer
	if err := registry.Render(&rendered, "my_pay", data); err != nil {
		t.Fatalf("Render: %v", err)
	}
	html := rendered.String()
	starterAt := strings.Index(html, "value=\"starter\"")
	optionalAt := strings.Index(html, "<details x-ref=\"ktPackages\"")
	ktAt := strings.Index(html, "value=\"kt_starter\"")
	if starterAt < 0 || optionalAt < 0 || ktAt < 0 {
		t.Fatalf("rendered payment form is missing Starter or optional KT package controls")
	}
	if !(starterAt < optionalAt && optionalAt < ktAt) {
		t.Fatalf("package order = starter:%d optional:%d kt:%d; want Starter before closed optional section", starterAt, optionalAt, ktAt)
	}
	if !strings.Contains(html[starterAt:optionalAt], "checked") {
		t.Fatal("RWF 20,000 Digital Business Card radio is not selected by default")
	}
	openingTagEnd := strings.Index(html[optionalAt:], ">")
	if openingTagEnd < 0 {
		t.Fatal("optional KT details element has no closing bracket")
	}
	if strings.Contains(html[optionalAt:optionalAt+openingTagEnd], " open") {
		t.Fatal("optional KT package section must be collapsed initially")
	}
	if !strings.Contains(html, "/static/img/brand/yoexpo-guide.png") {
		t.Fatal("Starter package is missing the YoExpoGuide logo")
	}
	if count := strings.Count(html, "/static/img/kigali-today.webp"); count < len(payments.RITFPackages) {
		t.Fatalf("rendered %d Kigali Today logos; want branding on the optional package choices and summary", count)
	}
	if strings.Contains(html, "legal.visibility") || strings.Contains(html, "Visibility service only") {
		t.Fatal("checkout still renders a visibility disclaimer")
	}
	if !strings.Contains(html, `href="/my/onboarding?step=5"`) {
		t.Fatal("checkout is missing the Back link to registration review")
	}
	if !strings.Contains(html, `href="/ritf"`) {
		t.Fatal("checkout is missing a Home link")
	}
	if count := strings.Count(html, "data-package-details=\""); count != len(payments.RITFPackages) {
		t.Fatalf("rendered %d package detail actions; want %d", count, len(payments.RITFPackages))
	}
	if count := strings.Count(html, "data-package-details-panel=\""); count != len(payments.RITFPackages) {
		t.Fatalf("rendered %d package detail panels; want %d", count, len(payments.RITFPackages))
	}
	for _, want := range []string{">View details</span>", "role=\"dialog\"", "What is included", "Select this package"} {
		if !strings.Contains(html, want) {
			t.Errorf("checkout package details are missing %q", want)
		}
	}
	for _, want := range []string{"RWF 20,000", "money(baseAmount + boostAmount)", "baseAmount:20000", "boostAmount:0"} {
		if !strings.Contains(html, want) {
			t.Errorf("Digital Business Card invoice is missing %q", want)
		}
	}
	if strings.Contains(html, "+ 18% VAT") {
		t.Fatal("Digital Business Card checkout must not add VAT")
	}
}

func TestPaymentRendersBoostOnlyForActiveExhibitor(t *testing.T) {
	registry, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	boost := domain.DealBoostOrder{Channels: []string{"kt_press", "socials"}, TotalRWF: 4000}
	data := view.New("Payment", map[string]any{
		"Paid": nil, "Latest": nil, "ShowForm": true, "Enabled": true,
		"IsRITF": true, "VisibilityActive": true, "Boost": &boost,
		"BoostFmt": "4,000", "Phone": "0788000000", "Email": "",
	})
	data.Layout = "checkout"
	data.Lang = "en"
	data.CSRF = "test-csrf"
	data.LangURL = map[string]string{"rw": "?lang=rw", "en": "?lang=en", "fr": "?lang=fr"}

	var rendered bytes.Buffer
	if err := registry.Render(&rendered, "my_pay", data); err != nil {
		t.Fatalf("Render: %v", err)
	}
	html := rendered.String()
	for _, want := range []string{"Your YoExpoGuide visibility is already active", "Selected deal promotion", "RWF 4,000", "packageCode:'boost_only'", "baseAmount:0", "boostAmount:4000", "Widget · Social media"} {
		if !strings.Contains(html, want) {
			t.Errorf("boost-only checkout is missing %q", want)
		}
	}
	if strings.Contains(html, "value=\"starter\"") {
		t.Fatal("active exhibitor boost checkout must not offer another visibility package")
	}
}

func TestPaymentOpensAndSelectsCarriedKTPackage(t *testing.T) {
	registry, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	selected := payments.RITFPackages[4] // Gold
	data := view.New("Payment", map[string]any{
		"Paid": nil, "Latest": nil, "ShowForm": true, "Enabled": true,
		"IsRITF": true, "Packages": payments.RITFPackages,
		"SelectedPackage": selected, "Phone": "0788000000", "Email": "",
	})
	data.Layout = "checkout"
	data.Lang = "en"
	data.CSRF = "test-csrf"
	data.LangURL = map[string]string{"rw": "?lang=rw", "en": "?lang=en", "fr": "?lang=fr"}

	var rendered bytes.Buffer
	if err := registry.Render(&rendered, "my_pay", data); err != nil {
		t.Fatalf("Render: %v", err)
	}
	html := rendered.String()
	for _, want := range []string{
		"packageCode:'gold'",
		"packageName:'Gold'",
		"baseAmount:3500000",
		`<details x-ref="ktPackages" @toggle="ktOpen=$el.open" open`,
		`value="gold"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("carried Gold package render is missing %q", want)
		}
	}
	goldAt := strings.Index(html, `value="gold"`)
	if goldAt < 0 || !strings.Contains(html[goldAt:goldAt+500], "checked") {
		t.Fatal("carried Gold package radio is not selected")
	}
}
