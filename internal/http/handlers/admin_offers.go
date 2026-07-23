package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/db"
)

// Organiser moderation of the public deal feed (yoDeals / yoInfo): every
// offer exhibitors publish through /my/offers, with hide + delete controls.

type adminOffersData struct {
	Rows []db.AdminOfferRow
}

func (d *Deps) AdminOffers(w http.ResponseWriter, r *http.Request) {
	rows, err := d.DB.Exhibitors.AdminListOffers(r.Context(), d.Expo(r).ID)
	if err != nil {
		d.Log.Error("admin offers", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	d.RenderApp(w, r, "admin_offers", "Offers", adminOffersData{Rows: rows})
}

type adminOfferEditData struct {
	Row     db.AdminOfferRow
	Prefill string
}

func (d *Deps) AdminOfferDetail(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	row, err := d.DB.Exhibitors.AdminGetOffer(r.Context(), id, d.Expo(r).ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	d.RenderApp(w, r, "admin_offer_edit", "Edit offer", adminOfferEditData{
		Row:     row,
		Prefill: offerPrefillJSON(row.Body, row.Details, row.Badge, row.Accent, row.ImageURL),
	})
}

func (d *Deps) AdminOfferUpdate(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	self := "/admin/offers/" + strconv.Itoa(id)
	row, err := d.DB.Exhibitors.AdminGetOffer(r.Context(), id, d.Expo(r).ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	in, err := d.parseOfferInput(r, row.ExhibitorID.String())
	if err != nil {
		d.RedirectFlash(w, r, self, "Could not read the form — check the image type (JPEG, PNG or WebP).")
		return
	}
	if in.Body == "" {
		d.RedirectFlash(w, r, self, "The headline cannot be empty.")
		return
	}
	if err := d.DB.Exhibitors.AdminUpdateOffer(r.Context(), id, d.Expo(r).ID, in); err != nil {
		d.Log.Error("admin update offer", "err", err)
		d.RedirectFlash(w, r, self, "Could not save the offer.")
		return
	}
	d.RedirectFlash(w, r, self, "Offer saved.")
}

func (d *Deps) AdminOfferHide(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := d.DB.Exhibitors.SetOfferHidden(r.Context(), id, d.Expo(r).ID, true); err != nil {
		d.Log.Error("hide offer", "err", err)
		d.RedirectFlash(w, r, "/admin/offers", "Could not hide the offer.")
		return
	}
	d.RedirectFlash(w, r, "/admin/offers", "Offer hidden from the public feed.")
}

func (d *Deps) AdminOfferShow(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := d.DB.Exhibitors.SetOfferHidden(r.Context(), id, d.Expo(r).ID, false); err != nil {
		d.Log.Error("unhide offer", "err", err)
		d.RedirectFlash(w, r, "/admin/offers", "Could not restore the offer.")
		return
	}
	d.RedirectFlash(w, r, "/admin/offers", "Offer restored to the public feed.")
}

func (d *Deps) AdminOfferDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := d.DB.Exhibitors.AdminDeleteOffer(r.Context(), id, d.Expo(r).ID); err != nil {
		d.Log.Error("delete offer", "err", err)
		d.RedirectFlash(w, r, "/admin/offers", "Could not delete the offer.")
		return
	}
	d.RedirectFlash(w, r, "/admin/offers", "Offer deleted.")
}
