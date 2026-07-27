package templates

import (
	"os"
	"strings"
	"testing"
)

func TestDealComposerIsARealFourStepFlow(t *testing.T) {
	t.Parallel()
	sourceBytes, err := os.ReadFile("pages/deal_create.html")
	if err != nil {
		t.Fatal(err)
	}
	source := string(sourceBytes)
	for _, required := range []string{
		`data-composer-step="1"`, `data-composer-step="2"`,
		`data-composer-step="3"`, `data-composer-step="4"`,
		`@click="nextStep"`, `@click="previousStep"`,
		`href="/"`, `x-show="step === 4"`,
	} {
		if !strings.Contains(source, required) {
			t.Errorf("deal composer is missing %q", required)
		}
	}
}
