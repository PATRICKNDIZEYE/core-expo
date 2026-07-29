package templates

import (
	"strings"
	"testing"
)

func TestOnboardingLayoutLoadsAlpineAndCloaksDynamicContent(t *testing.T) {
	layout, err := files.ReadFile("layouts/onboarding.html")
	if err != nil {
		t.Fatalf("read onboarding layout: %v", err)
	}
	html := string(layout)
	for _, want := range []string{`[x-cloak]{display:none!important}`, `/static/vendor/alpine.js`} {
		if !strings.Contains(html, want) {
			t.Errorf("onboarding layout is missing %q", want)
		}
	}
}

func TestRegistrationCodeFieldHasOneCompactDynamicStatus(t *testing.T) {
	page, err := files.ReadFile("pages/my_onboarding.html")
	if err != nil {
		t.Fatalf("read onboarding page: %v", err)
	}
	html := string(page)
	for _, want := range []string{
		`placeholder="XXXEXPO2026"`,
		`x-data="registrationCodeLookup($el.dataset.initialCode)"`,
		`data-registration-code-status x-cloak`,
		`<strong x-text="name"></strong>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("registration-code interaction is missing %q", want)
		}
	}
	if strings.Count(html, "data-registration-code-status") != 1 {
		t.Fatal("registration code should render exactly one status container")
	}
	if strings.Contains(html, `t .Lang "ob.agent_help"`) || strings.Contains(html, `t .Lang "ob.agent_found"`) {
		t.Fatal("registration code field still renders repetitive helper text")
	}
}
