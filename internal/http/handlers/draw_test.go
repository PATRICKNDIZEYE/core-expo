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
	message := "Phone verified. Complete one verified task to unlock your official ticket."
	if got := localizeDrawMessage("rw", message); got != "Nimero yawe yemejwe. Kora kimwe mu bisabwa kugira ngo ubone itike yawe." {
		t.Fatalf("rw message = %q", got)
	}
	if got := localizeDrawMessage("fr", message); got != "Numéro vérifié. Effectuez une action vérifiable pour obtenir votre billet officiel." {
		t.Fatalf("fr message = %q", got)
	}
	if got := localizeDrawMessage("en", message); got != message {
		t.Fatalf("en message = %q", got)
	}
}

func TestDrawEntryCollectsOnlyRwandanMobileMoney(t *testing.T) {
	registry, err := templates.Load()
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	page := drawPage{Campaign: &db.DrawCampaign{Status: "open", Description: "Join the draw"}}
	var rendered bytes.Buffer
	if err := registry.Render(&rendered, "draw", &view.Data{Lang: "en", Title: "Expo 2026 Draw", Page: page}); err != nil {
		t.Fatalf("render draw: %v", err)
	}
	html := rendered.String()
	for _, wanted := range []string{`name="country_code"`, `value="+250"`, `name="phone"`, "Only verified Rwandan Mobile Money numbers"} {
		if !strings.Contains(html, wanted) {
			t.Fatalf("rendered page is missing %q", wanted)
		}
	}
	for _, unwanted := range []string{`name="email"`, "/draw/verify", "Verify your email"} {
		if strings.Contains(html, unwanted) {
			t.Fatalf("rendered draw still contains %q", unwanted)
		}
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
		Campaign: &db.DrawCampaign{Status: "open", PrizeRW: "Igihembo cya Expo 2026", ShareMessageRW: "Ubutumwa bwa Kinyarwanda"},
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
		"Sangiza link yawe", "Sangiza inshuti kuri WhatsApp", "Ubutumwa bwa Kinyarwanda",
		"<svg viewBox=\"0 0 24 24\">",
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

func TestDrawShareMessageFollowsSelectedLanguage(t *testing.T) {
	registry, err := templates.Load()
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	now := time.Now()
	campaign := &db.DrawCampaign{
		Status: "open", ShareMessage: "English campaign message",
		ShareMessageRW: "Ubutumwa bwa Kinyarwanda", ShareMessageFR: "Message français",
	}
	page := drawPage{
		Campaign: campaign,
		Entry:    &db.DrawEntry{VerifiedAt: &now, Status: "verified", RiskStatus: "clear"},
		Tasks: []drawTaskView{{DrawTask: db.DrawTask{
			Channel: "whatsapp", Verification: "qualified_referral", Title: "Share",
		}}},
	}
	for _, tc := range []struct {
		lang, wanted string
	}{
		{"en", campaign.ShareMessage},
		{"rw", campaign.ShareMessageRW},
		{"fr", campaign.ShareMessageFR},
	} {
		var rendered bytes.Buffer
		if err := registry.Render(&rendered, "draw", &view.Data{Lang: tc.lang, Page: page}); err != nil {
			t.Fatalf("render draw in %s: %v", tc.lang, err)
		}
		if !strings.Contains(rendered.String(), `<div id="draw-share-message" hidden>`+tc.wanted+`</div>`) {
			t.Fatalf("%s draw does not use its campaign share message", tc.lang)
		}
	}
}

func TestDrawStepTwoShowsLiveServerBackedProgress(t *testing.T) {
	registry, err := templates.Load()
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	now := time.Now()
	page := drawPage{
		Campaign: &db.DrawCampaign{Status: "open"},
		Entry:    &db.DrawEntry{VerifiedAt: &now, Status: "verified", RiskStatus: "clear"},
		Progress: db.DrawEntryProgress{RequiredTasks: 1, LinkOpens: 1},
	}
	var rendered bytes.Buffer
	if err := registry.Render(&rendered, "draw", &view.Data{Lang: "en", Title: "Expo 2026 Draw", Page: page}); err != nil {
		t.Fatalf("render draw: %v", err)
	}
	html := rendered.String()
	for _, wanted := range []string{
		"Your draw progress", "Phone verified", "Link opens", "0 / 1", "Check progress",
		"/draw/status", "They still need to register and verify their Mobile Money number",
		"Progress is saved on this phone", "setInterval", "draw-share-started",
	} {
		if !strings.Contains(html, wanted) {
			t.Fatalf("rendered progress page is missing %q", wanted)
		}
	}
}

func TestDrawReferralPreviewPromotesOffersAndOpensYoInfo(t *testing.T) {
	registry, err := templates.Load()
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	page := drawReferralPage{
		Destination: "https://ritf.yoguide.africa/?view=yoinfo&draw=1&lang=en",
		ReferralURL: "https://expo.yoguide.africa/draw/r/example?via=whatsapp&lang=en",
	}
	var rendered bytes.Buffer
	if err := registry.Render(&rendered, "draw_referral", &view.Data{Lang: "en", Page: page}); err != nil {
		t.Fatalf("render referral preview: %v", err)
	}
	html := rendered.String()
	for _, wanted := range []string{
		"<title>Expo 2026 OFFERS</title>",
		`property="og:title" content="Expo 2026 OFFERS"`,
		"Product of the Day, news and visitor updates",
		"view=yoinfo&amp;draw=1&amp;lang=en",
		"Rwanda International Trade Fair basket logo",
	} {
		if !strings.Contains(html, wanted) {
			t.Fatalf("rendered referral preview is missing %q", wanted)
		}
	}
	if strings.Contains(html, "Expo 2026 Draw</title>") {
		t.Fatal("referral preview still uses the draw title")
	}
}

func TestSocialPreviewBotDetection(t *testing.T) {
	for _, ua := range []string{
		"facebookexternalhit/1.1", "WhatsApp/2.26", "Twitterbot/1.0",
		"LinkedInBot/1.0", "TelegramBot (like TwitterBot)", "Slackbot-LinkExpanding 1.0",
	} {
		if !isSocialPreviewBot(ua) {
			t.Fatalf("preview user agent was not detected: %q", ua)
		}
	}
	if isSocialPreviewBot("Mozilla/5.0 (iPhone) AppleWebKit Mobile Safari") {
		t.Fatal("normal mobile browser was incorrectly detected as a preview bot")
	}
}
