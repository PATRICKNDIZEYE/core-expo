package templates

import (
	"os"
	"strings"
	"testing"
)

func TestAdminExhibitorRowHasProtectedDeleteAction(t *testing.T) {
	raw, err := os.ReadFile("partials/admin_exhibitor_row.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	for _, want := range []string{
		`action="/admin/exhibitors/{{ $row.ID }}/delete"`,
		`name="csrf"`,
		`return confirm(`,
		`This cannot be undone.`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("delete action is missing %q", want)
		}
	}
}

func TestHomeAudienceGatewayRemembersRITFExhibitors(t *testing.T) {
	raw, err := os.ReadFile("pages/home.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	for _, want := range []string{
		`yoguide-audience-2026`,
		`params.get("audience")`,
		`selected === "exhibitor"`,
		`(not .User)`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("audience hand-off is missing %q", want)
		}
	}
}
