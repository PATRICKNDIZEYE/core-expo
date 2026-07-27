package handlers

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

type adminBoostsPage struct {
	Rows             []db.AdminBoostOrderRow
	Totals           db.AdminBoostTotals
	CollectedFmt     string
	PaymentStatus    string
	FulfilmentStatus string
	Channel          string
}

func (d *Deps) AdminBoosts(w http.ResponseWriter, r *http.Request) {
	paymentStatus := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("payment")))
	switch paymentStatus {
	case payments.StatusSuccess, payments.StatusPending, payments.StatusFailed, "UNPAID", "":
	default:
		paymentStatus = payments.StatusSuccess
	}
	// KT's operational view opens on customers who actually paid.
	if _, present := r.URL.Query()["payment"]; !present {
		paymentStatus = payments.StatusSuccess
	}
	fulfilment := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("fulfilment")))
	switch fulfilment {
	case "ready", "scheduled", "completed", "cancelled", "":
	default:
		fulfilment = ""
	}
	channel := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("channel")))
	if channel != "" {
		valid := false
		for _, service := range dealBoostServices {
			if service.Code == channel {
				valid = true
				break
			}
		}
		if !valid {
			channel = ""
		}
	}
	expo := d.Expo(r)
	totals, _ := d.DB.DealBoosts.AdminTotals(r.Context(), expo.ID)
	rows, err := d.DB.DealBoosts.AdminList(r.Context(), expo.ID, paymentStatus, fulfilment, channel, "", 200)
	if err != nil {
		d.Log.Error("admin boost orders", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	d.RenderApp(w, r, "admin_boosts", "Deal boosts", adminBoostsPage{
		Rows: rows, Totals: totals, CollectedFmt: fmtThousands(totals.CollectedRWF),
		PaymentStatus: paymentStatus, FulfilmentStatus: fulfilment, Channel: channel,
	})
}

func (d *Deps) AdminBoostStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	status := strings.ToLower(strings.TrimSpace(r.PostFormValue("status")))
	switch status {
	case "ready", "scheduled", "completed", "cancelled":
	default:
		d.RedirectFlash(w, r, "/admin/boosts", "Choose a valid fulfilment status.")
		return
	}
	if err := d.DB.DealBoosts.UpdateFulfilment(r.Context(), d.Expo(r).ID, id, db.BoostFulfilmentUpdate{Status: status, ActorUserID: d.Session(r).UserID}); err != nil {
		d.Log.Info("admin boost status", "id", id, "err", err)
		d.RedirectFlash(w, r, "/admin/boosts", "Only paid boost orders can be moved into the KT fulfilment queue.")
		return
	}
	d.RedirectFlash(w, r, "/admin/boosts", "Boost order updated.")
}
