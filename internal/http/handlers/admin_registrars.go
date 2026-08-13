package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type adminRegistrarsPage struct {
	Rows          []adminRegistrarRow
	Registrations int64
	Paid          int64
	CollectedFmt  string
}

type adminRegistrarRow struct {
	domain.RegistrationAgentReport
	CollectedFmt string
}

func (d *Deps) AdminRegistrars(w http.ResponseWriter, r *http.Request) {
	rows, err := d.DB.Referrals.Report(r.Context(), d.Expo(r).ID)
	if err != nil {
		d.Log.Error("registration team report", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	var page adminRegistrarsPage
	var collected int64
	for _, row := range rows {
		page.Rows = append(page.Rows, adminRegistrarRow{
			RegistrationAgentReport: row,
			CollectedFmt:            fmtThousands(row.CollectedRWF),
		})
		page.Registrations += row.Registrations
		page.Paid += row.Paid
		collected += row.CollectedRWF
	}
	page.CollectedFmt = fmtThousands(collected)
	d.RenderApp(w, r, "admin_registrars", "Registration team", page)
}

func (d *Deps) AdminRegistrarCreate(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PostFormValue("name"))
	phone := strings.TrimSpace(r.PostFormValue("phone"))
	if name == "" {
		d.RedirectFlash(w, r, "/admin/registrars", "Enter the team member's name.")
		return
	}
	agent, err := d.DB.Referrals.CreateAgent(r.Context(), d.Expo(r).ID, name, phone)
	if err != nil {
		d.Log.Error("create registration agent", "err", err)
		d.RedirectFlash(w, r, "/admin/registrars", "Could not create the registration code.")
		return
	}
	d.RedirectFlash(w, r, "/admin/registrars", "Registration code "+agent.Code+" created.")
}

func (d *Deps) AdminRegistrarStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	active := r.PostFormValue("active") == "1"
	if err := d.DB.Referrals.SetAgentActive(r.Context(), d.Expo(r).ID, id, active); err != nil {
		d.RedirectFlash(w, r, "/admin/registrars", "Could not update that registration code.")
		return
	}
	d.RedirectFlash(w, r, "/admin/registrars", "Registration team member updated.")
}
