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

func TestOnboardingFinalStepOffersFreeFinishAndOptionalCard(t *testing.T) {
	page, err := files.ReadFile("pages/my_onboarding.html")
	if err != nil {
		t.Fatalf("read onboarding page: %v", err)
	}
	html := string(page)
	for _, want := range []string{`name="intent" value="free"`, `name="intent" value="business_card"`, `t .Lang "ob.free_cta"`, `t .Lang "ob.pay_cta"`} {
		if !strings.Contains(html, want) {
			t.Errorf("onboarding final step is missing %q", want)
		}
	}
}

func TestRegistrationShowsReadableFreeTrialLetterModal(t *testing.T) {
	page, err := files.ReadFile("pages/register.html")
	if err != nil {
		t.Fatalf("read registration page: %v", err)
	}
	html := string(page)
	for _, want := range []string{`id="free-trial-announcement"`, `Be seen. Be found. Be remembered.`, `Digital Business Card and Visitor Book`, `RWF 20,000`, `Your stall keeps working all year`, `data-close-announcement`, `announcement.showModal()`} {
		if !strings.Contains(html, want) {
			t.Errorf("registration announcement is missing %q", want)
		}
	}
	if strings.Contains(html, "<iframe") || strings.Contains(html, "letter-to-exhibitor-free-trial.pdf") {
		t.Fatal("registration announcement must render readable HTML instead of a PDF viewer")
	}
}
