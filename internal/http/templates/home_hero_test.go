package templates

import (
	"strings"
	"testing"
)

func TestHomeHeroHasNoKigaliTodayPowerCredit(t *testing.T) {
	page, err := files.ReadFile("pages/home.html")
	if err != nil {
		t.Fatalf("read home page: %v", err)
	}
	html := string(page)
	if strings.Contains(html, "Powered by") {
		t.Fatal("home hero still contains a Powered by credit")
	}
	if strings.Contains(html, `/static/img/kigali-today.webp`) {
		t.Fatal("home hero still contains the Kigali Today logo")
	}
}
