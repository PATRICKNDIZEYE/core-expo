package handlers

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/http/templates"
	"github.com/patrickndizeye/expo-hub/internal/http/view"
)

func TestLocalizeDrawMessage(t *testing.T) {
	message := "Email verified. Complete one verified task to unlock your official ticket."
	if got := localizeDrawMessage("rw", message); got != "Email yawe yemejwe. Kora kimwe mu bisabwa kandi kigenzurwe kugira ngo ubone itike yawe." {
		t.Fatalf("rw message = %q", got)
	}
	if got := localizeDrawMessage("fr", message); got != "E-mail vérifié. Effectuez une action vérifiable pour obtenir votre billet officiel." {
		t.Fatalf("fr message = %q", got)
	}
	if got := localizeDrawMessage("en", message); got != message {
		t.Fatalf("en message = %q", got)
	}
}

func TestLocalizeDrawMessageLeavesUnknownCopyAlone(t *testing.T) {
	const message = "Prize details supplied by organiser"
	if got := localizeDrawMessage("rw", message); got != message {
		t.Fatalf("unknown message = %q", got)
	}
}

func TestDrawStepTwoIsFullyRenderedInKinyarwandaWithBrandIcons(t *testing.T) {
	registry, err := templates.Load()
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	now := time.Now()
	page := drawPage{
		Campaign: &db.DrawCampaign{Status: "open", PrizeRW: "Igihembo cya Expo 2026"},
		Entry:    &db.DrawEntry{VerifiedAt: &now, Status: "verified", RiskStatus: "clear"},
		Tasks: []drawTaskView{{DrawTask: db.DrawTask{
			Channel: "whatsapp", Verification: "qualified_referral", TitleRW: "Sangiza inshuti kuri WhatsApp",
			InstructionsRW: "Ohereza link yawe bwite.", TicketsAwarded: 1,
		}}},
	}
	var rendered bytes.Buffer
	if err := registry.Render(&rendered, "draw", &view.Data{Lang: "rw", Title: "Expo 2026 Draw", Page: page}); err != nil {
		t.Fatalf("render draw: %v", err)
	}
	html := rendered.String()
	for _, wanted := range []string{
		"Intambwe ya 2 muri 3", "Kora kimwe muri ibi kandi kigenzurwe", "Nturatangira",
		"Sangiza link yawe", "Sangiza inshuti kuri WhatsApp", "<svg viewBox=\"0 0 24 24\">",
	} {
		if !strings.Contains(html, wanted) {
			t.Fatalf("rendered page is missing %q", wanted)
		}
	}
	for _, unwanted := range []string{"Complete one verified task", ">Not started<", ">RITF 2026"} {
		if strings.Contains(html, unwanted) {
			t.Fatalf("rendered Kinyarwanda page still contains %q", unwanted)
		}
	}
}
