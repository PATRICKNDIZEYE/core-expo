package i18n

import (
	"strings"
	"testing"
)

func TestExhibitorOfferCopyUsesPromosiyoNotPrice(t *testing.T) {
	keys := []string{
		"Offers", "nav.offers", "dash.c_offer", "of.kicker", "of.add", "of.addbtn",
		"of.none", "of.none_sub", "of.headline", "of.image", "of.valid_hint",
		"of.publish", "of.deal_tag", "of.edit_title", "of.back", "Deal published",
	}
	for _, key := range keys {
		got := strings.ToLower(T("rw", key))
		if !strings.Contains(got, "promosiyo") {
			t.Errorf("T(rw, %q) = %q; want promosiyo wording", key, got)
		}
		if strings.Contains(got, "ibiciro byihariye") || strings.Contains(got, "igiciro cyihariye") {
			t.Errorf("T(rw, %q) = %q; offer copy must not be presented as a price", key, got)
		}
	}
}

func TestProductPriceCopyStillUsesIgiciro(t *testing.T) {
	if got := T("rw", "pr.price"); got != "Igiciro" {
		t.Fatalf("product price label = %q", got)
	}
}

func TestVisibilitySalesCopyDoesNotOfferRITFStandRegistration(t *testing.T) {
	visibilityKeys := []string{
		"nav.book", "cta.register", "login.reg", "map.claim", "plan.exhibit_v", "ob.registration_starter",
	}
	for _, key := range visibilityKeys {
		got := strings.ToLower(T("en", key))
		if !strings.Contains(got, "yoexpoguide") && key != "login.reg" {
			t.Errorf("T(en, %q) = %q; want explicit YoExpoGuide scope", key, got)
		}
		for _, forbidden := range []string{"register your stand", "book your stand", "claim this plot", "ritf registration starter"} {
			if strings.Contains(got, forbidden) {
				t.Errorf("T(en, %q) = %q; contains forbidden stand-registration promise %q", key, got, forbidden)
			}
		}
	}

}

func TestImageCropControlsAreTranslated(t *testing.T) {
	keys := []string{
		"crop.title", "crop.help", "crop.camera", "crop.rotate", "crop.zoom",
		"crop.cancel", "crop.use", "crop.progress", "crop.ready",
		"crop.error_type", "crop.error_open", "crop.error_save",
	}
	for _, lang := range []string{"en", "rw", "fr"} {
		for _, key := range keys {
			if got := strings.TrimSpace(T(lang, key)); got == "" || got == key {
				t.Errorf("T(%q, %q) = %q; want translated crop control", lang, key, got)
			}
		}
	}
}

func TestOptionalMediaPackageCopyIsTranslated(t *testing.T) {
	keys := []string{
		"pay.starter_default", "pay.starter_help", "pay.kt_optional",
		"pay.kt_optional_help", "pay.kt_view", "pay.kt_selected", "pay.err_package",
		"pay.view_details", "pay.details_title", "pay.included", "pay.close_details", "pay.select_package",
	}
	for _, lang := range []string{"en", "rw", "fr"} {
		for _, key := range keys {
			if got := strings.TrimSpace(T(lang, key)); got == "" || got == key {
				t.Errorf("T(%q, %q) = %q; want translated payment-package copy", lang, key, got)
			}
		}
	}
}

func TestRegistrationLetterBodyIsTranslated(t *testing.T) {
	keys := []string{
		"reg.letter.eyebrow", "reg.letter.free", "reg.letter.free_sub",
		"reg.letter.greeting", "reg.letter.headline", "reg.letter.lede",
		"reg.letter.body", "reg.letter.included",
		"reg.letter.find_h", "reg.letter.find_d",
		"reg.letter.show_h", "reg.letter.show_d",
		"reg.letter.remember_h", "reg.letter.remember_d",
		"reg.letter.optional", "reg.letter.card_h", "reg.letter.card_d",
		"reg.letter.card_note", "reg.letter.after_h", "reg.letter.after_d",
		"reg.letter.closing", "reg.letter.signoff", "reg.letter.ready",
	}
	for _, lang := range []string{"en", "rw", "fr"} {
		for _, key := range keys {
			if got := strings.TrimSpace(T(lang, key)); got == "" || got == key {
				t.Errorf("T(%q, %q) = %q; want translated registration-letter copy", lang, key, got)
			}
		}
	}
}
