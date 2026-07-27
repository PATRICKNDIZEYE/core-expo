package handlers

import (
	"os"
	"strings"
	"testing"
)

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
	} {
		if !strings.Contains(source, required) {
			t.Errorf("widget is missing %q", required)
		}
	}
}
