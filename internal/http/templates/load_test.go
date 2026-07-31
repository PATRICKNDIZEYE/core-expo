package templates

import "testing"

func TestLoadParsesAllPages(t *testing.T) {
	reg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, page := range []string{
		"my_dashboard", "my_profile", "my_products", "my_offers",
		"my_analytics", "my_account", "my_account_delete", "my_qr", "my_leads", "storefront",
		"map", "map_booth_card", "sponsors", "events", "event_show", "business_number_pending",
		"admin_sponsors", "admin_promotions", "admin_events", "admin_event_show",
		"admin_product_day",
		"admin_booths_plan", "admin_floorplan",
	} {
		if _, ok := reg.sets[page]; !ok {
			t.Errorf("missing page template %q", page)
		}
	}
}
