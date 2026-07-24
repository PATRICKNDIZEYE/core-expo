package handlers

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

const dealBoostSubscriberDiscount = 30

type dealBoostService struct {
	Code     string
	Name     string
	PriceRWF int64
}

var dealBoostServices = []dealBoostService{
	{Code: "kt_press", Name: "KT Press", PriceRWF: 1000},
	{Code: "kt_radio", Name: "KT Radio", PriceRWF: 5000},
	{Code: "kigali_today", Name: "Kigali Today", PriceRWF: 5000},
	{Code: "socials", Name: "All social channels", PriceRWF: 3000},
}

type dealBoostQuote struct {
	Channels        []string
	SubtotalRWF     int64
	DiscountPercent int
	DiscountRWF     int64
	TotalRWF        int64
}

// quoteDealBoost accepts untrusted form values, removes unknown/duplicate
// services, restores catalogue order, and calculates the bill on the server.
func quoteDealBoost(raw []string, subscriber bool) dealBoostQuote {
	wanted := make(map[string]bool, len(raw))
	for _, code := range raw {
		wanted[code] = true
	}
	var q dealBoostQuote
	for _, service := range dealBoostServices {
		if !wanted[service.Code] {
			continue
		}
		q.Channels = append(q.Channels, service.Code)
		q.SubtotalRWF += service.PriceRWF
	}
	if subscriber && q.SubtotalRWF > 0 {
		q.DiscountPercent = dealBoostSubscriberDiscount
		q.DiscountRWF = q.SubtotalRWF * dealBoostSubscriberDiscount / 100
	}
	q.TotalRWF = q.SubtotalRWF - q.DiscountRWF
	return q
}

func (d *Deps) dealBoostSubscriber(r *http.Request) (*uuid.UUID, bool) {
	sess := d.Session(r)
	if sess == nil || sess.Role != domain.RoleExhibitor {
		return nil, false
	}
	if _, err := d.DB.Payments.SuccessByUser(r.Context(), sess.UserID, dealDraftExpoID); err != nil {
		return nil, false
	}
	id := sess.UserID
	return &id, true
}
