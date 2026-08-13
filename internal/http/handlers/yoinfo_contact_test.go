package handlers

import (
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

func TestOfferContactURL(t *testing.T) {
	cases := []struct {
		name  string
		offer domain.PublicOffer
		want  string
	}{
		{"whatsapp wins", domain.PublicOffer{WhatsApp: "+250 788 123 456", Phone: "0788999888", Website: "x.rw"}, "https://wa.me/250788123456"},
		{"phone when no whatsapp", domain.PublicOffer{Phone: "+250 788 999 888"}, "tel:+250788999888"},
		{"website when no number", domain.PublicOffer{Website: "edubox.rw"}, "https://edubox.rw"},
		{"website keeps its scheme", domain.PublicOffer{Website: "http://edubox.rw"}, "http://edubox.rw"},
		{"nothing published", domain.PublicOffer{}, ""},
		{"blank-ish fields are not contacts", domain.PublicOffer{WhatsApp: "  ", Phone: "-", Website: "   "}, ""},
		// An exhibitor typing a script URL into the website field must not
		// produce a javascript: link in the visitor feed.
		{"script url is neutralised", domain.PublicOffer{Website: "javascript:alert(1)"}, "https://javascript:alert(1)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := offerContactURL(c.offer); got != c.want {
				t.Errorf("offerContactURL() = %q, want %q", got, c.want)
			}
		})
	}
}
