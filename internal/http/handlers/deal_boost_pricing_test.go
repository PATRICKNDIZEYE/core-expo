package handlers

import "testing"

func TestQuoteDealBoostFullPrice(t *testing.T) {
	q := quoteDealBoost([]string{"socials", "kt_radio", "kt_press", "kigali_today"}, false)
	if q.SubtotalRWF != 14000 || q.DiscountRWF != 0 || q.TotalRWF != 14000 {
		t.Fatalf("unexpected full-price quote: %+v", q)
	}
	want := []string{"kt_press", "kt_radio", "kigali_today", "socials"}
	for i := range want {
		if q.Channels[i] != want[i] {
			t.Fatalf("channels=%v want=%v", q.Channels, want)
		}
	}
}

func TestQuoteDealBoostSubscriberDiscount(t *testing.T) {
	q := quoteDealBoost([]string{"kt_press", "kt_radio", "kigali_today", "socials"}, true)
	if q.DiscountPercent != 30 || q.DiscountRWF != 4200 || q.TotalRWF != 9800 {
		t.Fatalf("unexpected subscriber quote: %+v", q)
	}
}

func TestQuoteDealBoostIndividualPrices(t *testing.T) {
	tests := []struct {
		code       string
		full, deal int64
	}{
		{code: "kt_press", full: 1000, deal: 700},
		{code: "kt_radio", full: 5000, deal: 3500},
		{code: "kigali_today", full: 5000, deal: 3500},
		{code: "socials", full: 3000, deal: 2100},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			full := quoteDealBoost([]string{tt.code}, false)
			member := quoteDealBoost([]string{tt.code}, true)
			if full.TotalRWF != tt.full || member.TotalRWF != tt.deal {
				t.Fatalf("full=%d member=%d", full.TotalRWF, member.TotalRWF)
			}
		})
	}
}

func TestQuoteDealBoostRejectsUnknownAndDuplicates(t *testing.T) {
	q := quoteDealBoost([]string{"kt_press", "kt_press", "not-a-service"}, true)
	if len(q.Channels) != 1 || q.SubtotalRWF != 1000 || q.DiscountRWF != 300 || q.TotalRWF != 700 {
		t.Fatalf("unexpected sanitised quote: %+v", q)
	}
}
