package handlers

import (
	"os"
	"strings"
	"testing"
)

func TestWidgetQRTargetKeepsVisitorsInsideThePlatform(t *testing.T) {
	t.Parallel()
	got := widgetQRTarget("https://ritf.yoguide.africa/?view=yoinfo", "news-offer_42", "rw")
	for _, required := range []string{"ritf.yoguide.africa", "view=yoinfo", "post=news-offer_42", "lang=rw"} {
		if !strings.Contains(got, required) {
			t.Fatalf("widgetQRTarget() = %q, missing %q", got, required)
		}
	}
	if unsafe := widgetQRTarget("https://ritf.yoguide.africa/?view=yoinfo", "https://outside.example", "xx"); strings.Contains(unsafe, "outside") || strings.Contains(unsafe, "lang=") {
		t.Fatalf("unsafe QR parameters leaked into target: %q", unsafe)
	}
}

func TestValidWidgetSession(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		in   string
		want bool
	}{
		{"random hex", "7a9f1320e4ca4fe2a376128094d3d9a1", true},
		{"url safe", "visitor_A-123456", true},
		{"too short", "short", false},
		{"markup", "visitor<script>", false},
		{"spaces", "visitor session 123", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := validWidgetSession(tc.in); got != tc.want {
				t.Fatalf("validWidgetSession(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidWidgetTargetRequiresHTTPS(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"https://ritf.yoguide.africa/?view=yoinfo", true},
		{"http://ritf.yoguide.africa/", false},
		{"javascript:alert(1)", false},
		{"/relative", false},
	} {
		if got := validWidgetTarget(tc.in); got != tc.want {
			t.Errorf("validWidgetTarget(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestWidgetShipsVerticalFeedAndOfferMeasurement(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../../web/static/js/yoinfo-widget.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(b)
	for _, required := range []string{
		"scroll-snap-type:y mandatory",
		"IntersectionObserver",
		"scrollHint",
		"widget_item_view",
		"widget_item_engage",
		"widget_scroll",
		"widget_click",
		"payload.exhibitor",
		"payload.booth",
		`destination.searchParams.set("post"`,
		"visitPlatform",
		"EXPO RWANDA 2026",
		"yi-ritf-logo",
		"yi-yoinfo-expo",
		`yoInfoExpo.appendChild(logo())`,
		`launch.appendChild(ritfLogo())`,
		"PROMOSIYO ZA EXPO",
		"PROMOSIYO YIHARIYE",
		"promotionItems",
		"promotionFeed",
		`id: "product-" + featured.id`,
		`item.presentation === "kt_package"`,
		"yi-kt-package",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("widget is missing %q", required)
		}
	}
	if strings.Contains(source, "primaryLink(item)") {
		t.Error("widget CTA can still bypass the RITF platform")
	}
	for _, unwanted := range []string{"inlineQR(", "yi-inline-qr", "Sikana ufungure Expo", "Scan to open Expo"} {
		if strings.Contains(source, unwanted) {
			t.Errorf("widget still exposes removed scan treatment %q", unwanted)
		}
	}
	if !strings.Contains(source, `item.kind === "deal"`) || strings.Contains(source, `item.kind === "news"`) {
		t.Error("widget feed is not strictly limited to promotions and deals")
	}
}
