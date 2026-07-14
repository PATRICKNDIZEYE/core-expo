package templates

import "testing"

func TestLoadParsesAllPages(t *testing.T) {
	reg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, page := range []string{
		"my_dashboard", "my_profile", "my_products", "my_offers",
		"my_analytics", "my_account", "my_account_delete", "storefront",
	} {
		if _, ok := reg.sets[page]; !ok {
			t.Errorf("missing page template %q", page)
		}
	}
}
