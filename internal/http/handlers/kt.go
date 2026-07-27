package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

type ktDashboardPage struct {
	Rows             []db.AdminBoostOrderRow
	Totals           db.AdminBoostTotals
	CollectedFmt     string
	PaymentStatus    string
	FulfilmentStatus string
	Channel          string
	Query            string
}

func (d *Deps) KTDashboard(w http.ResponseWriter, r *http.Request) {
	paymentStatus := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("payment")))
	switch paymentStatus {
	case payments.StatusSuccess, payments.StatusPending, payments.StatusFailed, "UNPAID", "":
	default:
		paymentStatus = payments.StatusSuccess
	}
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
	validChannel := channel == ""
	for _, service := range dealBoostServices {
		if service.Code == channel {
			validChannel = true
			break
		}
	}
	if !validChannel {
		channel = ""
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(query)) > 80 {
		query = string([]rune(query)[:80])
	}
	expo := d.Expo(r)
	totals, _ := d.DB.DealBoosts.AdminTotals(r.Context(), expo.ID)
	rows, err := d.DB.DealBoosts.AdminList(r.Context(), expo.ID, paymentStatus, fulfilment, channel, query, 300)
	if err != nil {
		d.Log.Error("kt promotion workspace", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	loc, _ := time.LoadLocation("Africa/Kigali")
	if loc != nil {
		for i := range rows {
			if rows[i].ScheduledFor != nil {
				local := rows[i].ScheduledFor.In(loc)
				rows[i].ScheduledFor = &local
			}
		}
	}
	d.RenderApp(w, r, "kt_dashboard", "KT promotion workspace", ktDashboardPage{
		Rows: rows, Totals: totals, CollectedFmt: fmtThousands(totals.CollectedRWF),
		PaymentStatus: paymentStatus, FulfilmentStatus: fulfilment, Channel: channel, Query: query,
	})
}

func parseKigaliDateTime(raw string) (*time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	loc, err := time.LoadLocation("Africa/Kigali")
	if err != nil {
		loc = time.Local
	}
	parsed, err := time.ParseInLocation("2006-01-02T15:04", raw, loc)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func validPublicationURL(raw string) bool {
	if raw == "" {
		return true
	}
	u, err := url.ParseRequestURI(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func (d *Deps) KTRequestStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	status := strings.ToLower(strings.TrimSpace(r.PostFormValue("status")))
	switch status {
	case "ready", "scheduled", "completed", "cancelled":
	default:
		d.RedirectFlash(w, r, "/kt", "Choose a valid delivery status.")
		return
	}
	scheduledFor, err := parseKigaliDateTime(r.PostFormValue("scheduled_for"))
	if err != nil || (status == "scheduled" && scheduledFor == nil) {
		d.RedirectFlash(w, r, "/kt", "Choose the Kigali date and time before marking this request scheduled.")
		return
	}
	note := strings.TrimSpace(r.PostFormValue("internal_note"))
	if len([]rune(note)) > 1200 {
		d.RedirectFlash(w, r, "/kt", "Keep the internal note under 1,200 characters.")
		return
	}
	publicationURL := strings.TrimSpace(r.PostFormValue("publication_url"))
	if len(publicationURL) > 500 || !validPublicationURL(publicationURL) {
		d.RedirectFlash(w, r, "/kt", "Enter a complete http:// or https:// publication link.")
		return
	}
	if err := d.DB.DealBoosts.UpdateFulfilment(r.Context(), d.Expo(r).ID, id, db.BoostFulfilmentUpdate{
		Status: status, ScheduledFor: scheduledFor, InternalNote: note,
		PublicationURL: publicationURL, ActorUserID: d.Session(r).UserID,
		UpdateOperationalDetails: true,
	}); err != nil {
		d.Log.Info("kt request update", "id", id, "err", err)
		d.RedirectFlash(w, r, "/kt", "Only confirmed paid requests can enter the KT delivery workflow.")
		return
	}
	d.RedirectFlash(w, r, "/kt", "Promotion request updated.")
}
