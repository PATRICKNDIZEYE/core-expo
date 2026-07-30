package templates

import (
	"bytes"
	"strings"
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/http/view"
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
	for _, want := range []string{`id="free-trial-announcement"`, `t .Lang "reg.letter.free"`, `t .Lang "reg.letter.headline"`, `t .Lang "reg.letter.included"`, `t .Lang "reg.letter.card_h"`, `RWF 20,000`, `data-close-announcement`, `announcement.showModal()`} {
		if !strings.Contains(html, want) {
			t.Errorf("registration announcement is missing %q", want)
		}
	}
	if strings.Contains(html, "<iframe") || strings.Contains(html, "letter-to-exhibitor-free-trial.pdf") {
		t.Fatal("registration announcement must render readable HTML instead of a PDF viewer")
	}
	if strings.Contains(html, `lang="en"`) {
		t.Fatal("registration announcement body must follow the selected page language")
	}
	for _, verboseSection := range []string{`t .Lang "reg.letter.lede"`, `t .Lang "reg.letter.after_h"`, `t .Lang "reg.letter.after_d"`, `t .Lang "reg.letter.closing"`} {
		if strings.Contains(html, verboseSection) {
			t.Errorf("compact registration announcement still renders verbose section %q", verboseSection)
		}
	}
}

func TestRegistrationLetterRendersInSelectedLanguage(t *testing.T) {
	registry, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	tests := []struct {
		lang string
		want []string
	}{
		{lang: "en", want: []string{"FREE", "Your place on YoExpoGuide is on us.", "The only optional extra"}},
		{lang: "rw", want: []string{"UBUNTU", "Umwanya wawe kuri YoExpoGuide turawugutangiye.", "Icyishyurwa ku bushake gusa"}},
		{lang: "fr", want: []string{"GRATUIT", "Votre présence sur YoExpoGuide est offerte.", "Le seul supplément facultatif"}},
	}

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			data := view.New("Register", map[string]any{
				"ShowFreeTrialAnnouncement": true,
			})
			data.Layout = "onboarding"
			data.Lang = tt.lang
			data.LangURL = map[string]string{"rw": "?lang=rw", "en": "?lang=en", "fr": "?lang=fr"}

			var rendered bytes.Buffer
			if err := registry.Render(&rendered, "register", data); err != nil {
				t.Fatalf("Render: %v", err)
			}
			html := rendered.String()
			for _, want := range tt.want {
				if !strings.Contains(html, want) {
					t.Errorf("rendered registration letter is missing %q", want)
				}
			}
		})
	}
}
