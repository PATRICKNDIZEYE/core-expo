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
