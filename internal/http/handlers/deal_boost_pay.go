package handlers

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

func dealToken(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "token"))
}

func (d *Deps) dealAndBoostOrder(r *http.Request) (domain.DealDraft, domain.DealBoostOrder, error) {
	token, err := dealToken(r)
	if err != nil {
		return domain.DealDraft{}, domain.DealBoostOrder{}, db.ErrNotFound
	}
	draft, err := d.DB.DealDrafts.OpenByToken(r.Context(), token)
	if err != nil {
		return draft, domain.DealBoostOrder{}, err
	}
	order, err := d.DB.DealBoosts.ByDraft(r.Context(), token)
	return draft, order, err
}

type dealBoostCheckoutPage struct {
	Draft         domain.DealDraft
	Token         string
	Order         domain.DealBoostOrder
	LatestPayment *domain.DealBoostPayment
	Enabled       bool
	ShowForm      bool
	PayerName     string
	PayerEmail    string
	Phone         string
	BackURL       string
	HomeURL       string
}

// DealBoostCheckout presents the same focused checkout experience as the
// YoExpoGuide package payment while preserving the promotion order ledger.
func (d *Deps) DealBoostCheckout(w http.ResponseWriter, r *http.Request) {
	draft, order, err := d.dealAndBoostOrder(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	savedURL := "/deal/saved/" + draft.Token.String()
	if order.PaymentStatus == payments.StatusSuccess {
		http.Redirect(w, r, savedURL, http.StatusSeeOther)
		return
	}
	// New promotion orders are settled only after the draft is attached to an
	// exhibitor account. This keeps visibility and optional promotion in one
	// server-priced checkout and prevents a small boost from publishing alone.
	if order.PaymentStatus != payments.StatusPending {
		http.Redirect(w, r, savedURL, http.StatusSeeOther)
		return
	}
	page := dealBoostCheckoutPage{
		Draft: draft, Token: draft.Token.String(), Order: order, Enabled: d.Pay.Enabled(),
		ShowForm: true, PayerName: draft.BusinessName, BackURL: savedURL, HomeURL: "/ritf",
	}
	if sess := d.Session(r); sess != nil {
		page.PayerName = sess.DisplayName
		page.PayerEmail = sess.Email
		if u, uerr := d.DB.Users.ByID(r.Context(), sess.UserID); uerr == nil && u.Phone != nil {
			page.Phone = *u.Phone
		}
	}
	if latest, perr := d.DB.DealBoosts.LatestPayment(r.Context(), order.ID); perr == nil {
		d.refreshDealBoostPayment(r, &latest)
		page.LatestPayment = &latest
		page.ShowForm = latest.Status != payments.StatusPending
	}
	d.RenderWith(w, r, "deal_checkout", "Promotion payment", page, "checkout", nil)
}

// DealBoostPay starts a gateway attempt for the server-priced order attached
// to this unguessable draft token. The submitted form never carries an amount.
func (d *Deps) DealBoostPay(w http.ResponseWriter, r *http.Request) {
	draft, order, err := d.dealAndBoostOrder(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	saved := "/deal/saved/" + draft.Token.String()
	if order.PaymentStatus == payments.StatusSuccess {
		http.Redirect(w, r, saved, http.StatusSeeOther)
		return
	}
	// Kept for reconciliation of old in-flight attempts only. All new orders
	// continue through account onboarding and /my/pay.
	http.Redirect(w, r, saved, http.StatusSeeOther)
}

func (d *Deps) refreshDealBoostPayment(r *http.Request, p *domain.DealBoostPayment) {
	if p.Status != payments.StatusPending {
		return
	}
	if p.RefID != "" || strings.HasPrefix(p.TID, "cs_") {
		if st, err := d.Pay.PaymentStatus(r.Context(), p.RefID, p.TID); err == nil {
			if st.RID != "" && st.RID != p.RefID {
				if d.DB.DealBoosts.SetPaymentRefs(r.Context(), p.ID, st.RID, p.TID) == nil {
					p.RefID = st.RID
				}
			}
			if st.Status == payments.StatusSuccess || st.Status == payments.StatusFailed {
				if d.DB.DealBoosts.SetPaymentStatus(r.Context(), p.ID, st.Status) == nil {
					p.Status = st.Status
				}
				return
			}
		}
	}
}

type dealBoostStatusPage struct {
	Token   string
	Order   domain.DealBoostOrder
	Payment domain.DealBoostPayment
}

func (d *Deps) DealBoostStatus(w http.ResponseWriter, r *http.Request) {
	_, order, err := d.dealAndBoostOrder(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	p, err := d.DB.DealBoosts.LatestPayment(r.Context(), order.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	d.refreshDealBoostPayment(r, &p)
	if p.Status != payments.StatusPending {
		w.Header().Set("HX-Refresh", "true")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	d.Render(w, r, "deal_boost_status", "Boost payment", dealBoostStatusPage{
		Token: order.DraftToken.String(), Order: order, Payment: p,
	})
}

func (d *Deps) DealBoostReturn(w http.ResponseWriter, r *http.Request) {
	_, order, err := d.dealAndBoostOrder(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if p, err := d.DB.DealBoosts.LatestPayment(r.Context(), order.ID); err == nil {
		d.refreshDealBoostPayment(r, &p)
	}
	http.Redirect(w, r, "/deal/saved/"+order.DraftToken.String(), http.StatusSeeOther)
}

func (d *Deps) refreshBoostOnSaved(r *http.Request, page *dealSavedPage) {
	if page.Order == nil || page.LatestPayment == nil || page.LatestPayment.Status != payments.StatusPending {
		return
	}
	d.refreshDealBoostPayment(r, page.LatestPayment)
	if page.LatestPayment.Status != payments.StatusPending {
		if order, err := d.DB.DealBoosts.ByDraft(r.Context(), page.Draft.Token); err == nil {
			page.Order = &order
		}
	}
}
