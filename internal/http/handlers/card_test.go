package handlers

import (
	"strings"
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

func TestBuildCardVCardIncludesContactPersonAndBusinessDetails(t *testing.T) {
	c := db.CardRow{
		PublicExhibitor: domain.PublicExhibitor{Exhibitor: domain.Exhibitor{
			Name: "Acme, Rwanda", Slug: "acme", ContactRole: "Sales; Director",
			Tagline: "Built locally", Phone: "+250 788 000 000",
			WhatsApp: "+250 788 111 111", Location: "Kigali; Rwanda",
			Website: "https://acme.rw",
		}},
		ContactName: "Aline Uwase",
		Email:       "aline@acme.rw",
	}

	got := buildCardVCard(c)
	for _, want := range []string{
		"FN:Aline Uwase\r\n",
		"ORG:Acme\\, Rwanda\r\n",
		"TITLE:Sales\\; Director\r\n",
		"TEL;TYPE=CELL,VOICE:+250 788 000 000\r\n",
		"EMAIL;TYPE=WORK:aline@acme.rw\r\n",
		"ADR;TYPE=WORK:;;Kigali\\; Rwanda;;;;\r\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("vCard missing %q:\n%s", want, got)
		}
	}
}
