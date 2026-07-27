package handlers

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

var dealBoostPayLimiter = struct {
	sync.Mutex
	windows map[string]*leadWindow
}{windows: map[string]*leadWindow{}}

func dealBoostPayAllow(ip string) bool {
	dealBoostPayLimiter.Lock()
	defer dealBoostPayLimiter.Unlock()
	now := time.Now()
	if len(dealBoostPayLimiter.windows) > 10000 {
		for key, value := range dealBoostPayLimiter.windows {
			if now.Sub(value.start) > time.Minute {
				delete(dealBoostPayLimiter.windows, key)
			}
		}
	}
	wnd := dealBoostPayLimiter.windows[ip]
	if wnd == nil || now.Sub(wnd.start) > time.Minute {
		dealBoostPayLimiter.windows[ip] = &leadWindow{start: now, count: 1}
		return true
	}
	wnd.count++
	return wnd.count <= 5
}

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
	back := saved + "/checkout"
	if order.PaymentStatus == payments.StatusSuccess {
		http.Redirect(w, r, saved, http.StatusSeeOther)
		return
	}
	if !d.Pay.Enabled() {
		d.RedirectFlash(w, r, back, "Online payment is temporarily unavailable. Please try again shortly.")
		return
	}
	if !dealBoostPayAllow(clientIP(r)) {
		d.RedirectFlash(w, r, back, "Too many payment attempts. Please wait one minute and try again.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	payerName := strings.TrimSpace(r.PostFormValue("payer_name"))
	payerEmail := strings.ToLower(strings.TrimSpace(r.PostFormValue("payer_email")))
	if payerName == "" || len([]rune(payerName)) > 120 {
		d.RedirectFlash(w, r, back, "Enter the name of the person making the payment.")
		return
	}
	if payerEmail != "" && (!emailRe.MatchString(payerEmail) || len(payerEmail) > 200) {
		d.RedirectFlash(w, r, back, "Enter a valid email address or leave it blank.")
		return
	}
	local, msisdn, ok := normalizeRWPhone(r.PostFormValue("phone"))
	if !ok {
		d.RedirectFlash(w, r, back, "Enter a valid Rwanda mobile number.")
		return
	}
	method := r.PostFormValue("method")
	if method != "cc" {
		method = "momo"
	}
	if method == "cc" && payerEmail == "" {
		d.RedirectFlash(w, r, back, "Enter a valid email address for card payment.")
		return
	}
	gatewayEmail := payerEmail
	if gatewayEmail == "" {
		gatewayEmail = msisdn + "@yoexpoguide.rw"
	}

	attempt, err := d.DB.DealBoosts.CreatePayment(r.Context(), domain.DealBoostPayment{
		OrderID: order.ID, AmountRWF: order.TotalRWF, Currency: "RWF", Method: method,
		PayerName: payerName, PayerEmail: payerEmail, MSISDN: msisdn,
		CustomerRef: randomRef("RITF-BOOST-"),
	})
	if err != nil {
		d.Log.Info("boost payment create", "order", order.ID, "err", err)
		d.RedirectFlash(w, r, back, "A payment is already being processed. Wait for it to finish before retrying.")
		return
	}
	req := payments.InitiateReq{
		Email: gatewayEmail, CName: payerName, Amount: order.TotalRWF,
		CNumber: local, MSISDN: msisdn, Currency: "RWF", PMethod: method,
		CustomerRef: attempt.CustomerRef, Details: "RITF offer promotion", ChargesIncluded: true,
	}
	if method == "cc" {
		ret := absURL(r, saved+"/return")
		req.RedirectURL, req.RetURL = ret, ret
	}
	res, err := d.Pay.Start(r.Context(), req)
	if err != nil {
		_ = d.DB.DealBoosts.SetPaymentStatus(r.Context(), attempt.ID, payments.StatusFailed)
		d.Log.Error("boost xentripay initiate", "order", order.ID, "err", err)
		d.RedirectFlash(w, r, back, "The payment could not be started. Please try again.")
		return
	}
	if err := d.DB.DealBoosts.SetPaymentRefs(r.Context(), attempt.ID, res.RefID, res.TID); err != nil {
		d.Log.Error("boost payment refs", "payment", attempt.ID, "err", err)
	}
	if method == "cc" && res.URL != "" {
		http.Redirect(w, r, res.URL, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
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
