package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/i18n"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

// ---------- Business: pay for a YoExpoGuide visibility package ----------
// The fee and reference prefix are per-expo settings (expos.fee_rwf,
// expos.ref_prefix), editable in /admin/settings.

type myPayData struct {
	E                domain.Exhibitor
	FeeFmt           string
	Enabled          bool
	Packages         []payments.ExhibitorPackage
	Paid             *domain.Payment // successful payment, if any
	PaidFmt          string
	PaidPackage      string
	Latest           *domain.Payment // most recent attempt (any status)
	ShowForm         bool
	Phone            string
	Email            string
	IsRITF           bool
	BackURL          string
	HomeURL          string
	VisibilityActive bool
	Boost            *domain.DealBoostOrder
	BoostFmt         string
	SelectedPackage  payments.ExhibitorPackage
}

func (d *Deps) visibilityCheckout(ctx context.Context, e domain.Exhibitor) (bool, *domain.DealBoostOrder) {
	active := e.ApprovedAt != nil
	if !active {
		_, err := d.DB.Payments.SuccessByUser(ctx, e.UserID, e.ExpoID)
		active = err == nil
	}
	var boost *domain.DealBoostOrder
	if order, err := d.DB.DealBoosts.UnpaidByExhibitor(ctx, e.ID); err == nil {
		boost = &order
	}
	return active, boost
}

func (d *Deps) MyPay(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Redirect(w, r, "/my/profile?flash=Please+complete+your+profile", http.StatusSeeOther)
		return
	}
	active, boost := d.visibilityCheckout(r.Context(), e)
	if active && boost == nil {
		http.Redirect(w, r, "/my", http.StatusSeeOther)
		return
	}
	if !active && !d.onboardingPaymentReady(r.Context(), e) {
		d.RedirectFlash(w, r, "/my/onboarding", "ob.payment_last")
		return
	}
	sess := d.Session(r)
	expo := d.Expo(r)
	data := myPayData{E: e, FeeFmt: fmtThousands(expo.FeeRWF), Enabled: d.Pay.Enabled(), Phone: e.Phone, Email: sess.Email, IsRITF: expo.ID == "ritf", BackURL: "/my/onboarding?step=5", HomeURL: "/ritf", VisibilityActive: active, Boost: boost}
	if boost != nil {
		data.BoostFmt = fmtThousands(boost.TotalRWF)
	}
	if data.IsRITF {
		data.Packages = payments.RITFPackages
		data.SelectedPackage, _ = payments.RITFPackage("starter")
		if state, err := d.DB.Onboarding.State(r.Context(), e.ID); err == nil {
			if selected, ok := payments.RITFPackage(state.SelectedPackageCode); ok {
				data.SelectedPackage = selected
			}
		}
	}
	if p, err := d.DB.Payments.LatestByUser(r.Context(), sess.UserID, expo.ID); err == nil {
		data.Latest = &p
	}
	pendingShown := data.Latest != nil && data.Latest.Status == payments.StatusPending
	data.ShowForm = data.Paid == nil && (!pendingShown || r.URL.Query().Get("retry") == "1")
	d.RenderWith(w, r, "my_pay", "Payment", data, "checkout", nil)
}

func (d *Deps) MyPaySubmit(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Redirect(w, r, "/my/profile?flash=Please+complete+your+profile", http.StatusSeeOther)
		return
	}
	active, boost := d.visibilityCheckout(r.Context(), e)
	if active && boost == nil {
		http.Redirect(w, r, "/my", http.StatusSeeOther)
		return
	}
	if !active && !d.onboardingPaymentReady(r.Context(), e) {
		d.RedirectFlash(w, r, "/my/onboarding", "ob.payment_last")
		return
	}
	sess := d.Session(r)
	expo := d.Expo(r)
	lang := i18n.Resolve(r)
	if !d.Pay.Enabled() {
		d.RedirectFlash(w, r, "/my/pay", i18n.T(lang, "pay.not_configured"))
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	method := r.PostFormValue("method")
	if method != "cc" {
		method = "momo"
	}
	amount := int64(0)
	packageCode := "boost_only"
	packageName := "Deal promotion"
	if !active {
		amount = expo.FeeRWF
		packageCode = "standard"
		packageName = payments.PackageName(packageCode)
	}
	if !active && expo.ID == "ritf" {
		selectedPackage := strings.TrimSpace(r.PostFormValue("package"))
		if selectedPackage == "" {
			selectedPackage = "starter"
		}
		pkg, ok := payments.RITFPackage(selectedPackage)
		if !ok {
			d.RedirectFlash(w, r, "/my/pay?retry=1", i18n.T(lang, "pay.err_package"))
			return
		}
		amount = pkg.AmountRWF
		packageCode = pkg.Code
		packageName = pkg.Name
		if err := d.DB.Onboarding.SetSelectedPackage(r.Context(), e.ID, pkg.Code); err != nil {
			d.Log.Error("save checkout package", "exhibitor", e.ID, "package", pkg.Code, "err", err)
		}
	}
	if boost != nil {
		amount += boost.TotalRWF
		if !active {
			packageName += " + deal promotion"
		}
	}
	payerEmail := sess.Email
	if method == "cc" {
		payerEmail = strings.ToLower(strings.TrimSpace(r.PostFormValue("payer_email")))
		if payerEmail == "" || !emailRe.MatchString(payerEmail) || len(payerEmail) > 200 {
			d.RedirectFlash(w, r, "/my/pay?retry=1", i18n.T(lang, "pay.err_email"))
			return
		}
	}
	local, msisdn, ok := normalizeRWPhone(r.PostFormValue("phone"))
	if !ok {
		d.RedirectFlash(w, r, "/my/pay?retry=1", i18n.T(lang, "pay.err_phone"))
		return
	}

	exhID := e.ID
	var boostID *uuid.UUID
	if boost != nil {
		boostID = &boost.ID
	}
	pmt, err := d.DB.Payments.Create(r.Context(), domain.Payment{
		UserID: sess.UserID, ExpoID: expo.ID, ExhibitorID: &exhID,
		BoostOrderID: boostID,
		Amount:       amount, PackageCode: packageCode, Currency: "RWF", Method: method, MSISDN: msisdn,
		CustomerRef: randomRef(expo.RefPrefix + "-"),
	})
	if err != nil {
		d.Log.Error("payment create", "err", err)
		d.RedirectFlash(w, r, "/my/pay?retry=1", i18n.T(lang, "pay.err_start"))
		return
	}

	// Phone-only accounts have no email; the gateway still requires one.
	if payerEmail == "" {
		payerEmail = msisdn + "@yoexpoguide.rw"
	}
	req := payments.InitiateReq{
		Email: payerEmail, CName: e.Name,
		Amount: amount, CNumber: local, MSISDN: msisdn,
		Currency: "RWF", PMethod: method,
		CustomerRef: pmt.CustomerRef, Details: packageName, ChargesIncluded: true,
	}
	if method == "cc" {
		ret := absURL(r, "/my/pay/return")
		req.RedirectURL, req.RetURL = ret, ret
	}
	res, err := d.Pay.Start(r.Context(), req)
	if err != nil {
		_ = d.DB.Payments.SetStatus(r.Context(), pmt.ID, payments.StatusFailed)
		d.Log.Error("xentripay initiate", "err", err)
		d.RedirectFlash(w, r, "/my/pay?retry=1", i18n.T(lang, "pay.err_start"))
		return
	}
	if err := d.DB.Payments.SetGatewayRefs(r.Context(), pmt.ID, res.RefID, res.TID); err != nil {
		d.Log.Error("payment refs", "err", err)
	}
	if method == "cc" && res.URL != "" {
		http.Redirect(w, r, res.URL, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/my/pay", http.StatusSeeOther)
}

// MyPayStatus is polled by HTMX while a payment is PENDING. It checks the
// gateway live so the page flips the moment the customer confirms on phone.
func (d *Deps) MyPayStatus(w http.ResponseWriter, r *http.Request) {
	sess := d.Session(r)
	p, err := d.DB.Payments.LatestByUser(r.Context(), sess.UserID, d.Expo(r).ID)
	if err != nil {
		http.Error(w, "no payment", http.StatusNotFound)
		return
	}
	d.refreshPayment(r, &p)
	if p.Status == payments.StatusSuccess {
		w.Header().Set("HX-Redirect", "/my")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	d.Render(w, r, "my_pay_status", "Payment", map[string]any{"P": p})
}

// MyPayReturn handles the card gateway redirect back to us.
func (d *Deps) MyPayReturn(w http.ResponseWriter, r *http.Request) {
	sess := d.Session(r)
	if p, err := d.DB.Payments.LatestByUser(r.Context(), sess.UserID, d.Expo(r).ID); err == nil {
		d.refreshPayment(r, &p)
		if p.Status == payments.StatusSuccess {
			http.Redirect(w, r, "/my", http.StatusSeeOther)
			return
		}
	}
	http.Redirect(w, r, "/my/pay", http.StatusSeeOther)
}

// refreshPayment pulls the live gateway status for a PENDING payment and
// persists a final SUCCESS/FAILED transition.
func (d *Deps) refreshPayment(r *http.Request, p *domain.Payment) {
	if p.Status != payments.StatusPending || (p.RefID == "" && !strings.HasPrefix(p.TID, "cs_")) {
		return
	}
	st, err := d.Pay.PaymentStatus(r.Context(), p.RefID, p.TID)
	if err != nil {
		return
	}
	if st.RID != "" && st.RID != p.RefID {
		if err := d.DB.Payments.SetGatewayRefs(r.Context(), p.ID, st.RID, p.TID); err == nil {
			p.RefID = st.RID
		}
	}
	switch st.Status {
	case payments.StatusSuccess:
		// Settles the payment AND publishes the exhibitor's listing.
		if err := d.DB.Payments.MarkSuccess(r.Context(), p.ID); err == nil {
			p.Status = st.Status
		}
	case payments.StatusFailed:
		if err := d.DB.Payments.SetStatus(r.Context(), p.ID, st.Status); err == nil {
			p.Status = st.Status
		}
	}
}

// ---------- Admin: who paid, and how much ----------

type adminPaymentsData struct {
	Rows         []db.AdminPaymentRow
	Totals       db.PaymentTotals
	CollectedFmt string
	Status       string
	Pager        PageMeta
}

func (d *Deps) AdminPayments(w http.ResponseWriter, r *http.Request) {
	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	switch status {
	case payments.StatusPending, payments.StatusSuccess, payments.StatusFailed:
	default:
		status = ""
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("p"))
	if page < 1 {
		page = 1
	}
	const size = 30

	expo := d.Expo(r)
	totals, _ := d.DB.Payments.Totals(r.Context(), expo.ID)
	total, _ := d.DB.Payments.CountFiltered(r.Context(), expo.ID, status)
	pager := BuildPageMeta(r, page, size, total, "status")

	rows, err := d.DB.Payments.ListAdmin(r.Context(), expo.ID, status, size, (pager.Page-1)*size)
	if err != nil {
		d.Log.Error("admin payments", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	d.RenderApp(w, r, "admin_payments", "Payments", adminPaymentsData{
		Rows: rows, Totals: totals, CollectedFmt: fmtThousands(totals.CollectedRWF),
		Status: status, Pager: pager,
	})
}

// ---------- helpers ----------

// normalizeRWPhone accepts 078..., 25078..., +25078... or 78... and returns
// the gateway's two required forms: 10-digit local and 12-digit msisdn.
func normalizeRWPhone(raw string) (local, msisdn string, ok bool) {
	var b strings.Builder
	for _, c := range raw {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	d := b.String()
	switch {
	case len(d) == 12 && strings.HasPrefix(d, "250"):
		local = "0" + d[3:]
	case len(d) == 10 && d[0] == '0':
		local = d
	case len(d) == 9 && d[0] == '7':
		local = "0" + d
	default:
		return "", "", false
	}
	return local, "250" + local[1:], true
}

func randomRef(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + strings.ToUpper(hex.EncodeToString(b))
}

func fmtThousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	return string(out)
}

func absURL(r *http.Request, path string) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host + path
}
