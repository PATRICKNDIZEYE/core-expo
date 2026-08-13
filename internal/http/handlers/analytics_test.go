package handlers

import (
	"net/http/httptest"
	"testing"
)

func TestAnalyticsDevice(t *testing.T) {
	tests := []struct {
		name              string
		ua                string
		device, os, agent string
	}{
		{
			name:   "android chrome",
			ua:     "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 Chrome/126.0 Mobile Safari/537.36",
			device: "mobile", os: "Android", agent: "Chrome",
		},
		{
			name:   "iphone safari",
			ua:     "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 Version/17.5 Mobile/15E148 Safari/604.1",
			device: "mobile", os: "iOS", agent: "Safari",
		},
		{
			name:   "windows edge",
			ua:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/126.0 Safari/537.36 Edg/126.0",
			device: "desktop", os: "Windows", agent: "Edge",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device, osName, browser := analyticsDevice(tt.ua)
			if device != tt.device || osName != tt.os || browser != tt.agent {
				t.Fatalf("analyticsDevice() = %q, %q, %q", device, osName, browser)
			}
		})
	}
}

func TestAnalyticsSourceSanitisesClientValue(t *testing.T) {
	request := httptest.NewRequest("POST", "/a/e", nil)
	got := analyticsSource(map[string]any{"source": "Front QR / Gate #1"}, request)
	if got != "front-qr-gate-1" {
		t.Fatalf("analyticsSource() = %q", got)
	}
}
