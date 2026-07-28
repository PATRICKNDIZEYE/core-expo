package handlers

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

func TestPaidDraftPostIsAPublicDealWithoutUnverifiedCTA(t *testing.T) {
	expires := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	published := time.Date(2026, 7, 28, 9, 30, 0, 0, time.UTC)
	draft := domain.PublicDealDraft{
		Token: uuid.MustParse("c5c8335a-5c65-4064-9893-b0535b8b99c9"), BusinessName: "Coffee House",
		Body: "Two coffees for one", Details: "Today only", ImageURL: "/uploads/coffee.png",
		Badge: "2 for 1", Accent: "sunset", ValidUntil: &expires, PublishedAt: published,
	}
	p := paidDraftPost("ritf", draft, "Deal", func(u string) *string {
		if strings.HasPrefix(u, "/") {
			u = "https://expo.yoguide.africa" + u
		}
		return &u
	})
	if p.Kind != "deal" || p.CTAType != "none" || !p.Promoted {
		t.Fatalf("unexpected public paid draft shape: %#v", p)
	}
	if p.Author.Name != "Coffee House" || p.Content != "Today only" || p.ValidUntil != "2026-08-17" {
		t.Fatalf("paid draft lost public content: %#v", p)
	}
	if p.ImageURL == nil || *p.ImageURL != "https://expo.yoguide.africa/uploads/coffee.png" {
		t.Fatalf("image URL = %v", p.ImageURL)
	}
	if len(p.Links) != 0 || p.ContactURL != "" || p.StandCode != "" {
		t.Fatalf("paid draft must not invent a contact or stand: %#v", p)
	}
}
