package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/http/view"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

const onboardingFinalStep = 5

type onboardingStepItem struct {
	Number int
	Key    string
}

type onboardingData struct {
	E            domain.Exhibitor
	ContactName  string
	State        domain.OnboardingState
	Step         int
	FurthestStep int
	Progress     int
	Steps        []onboardingStepItem
	SubcatOpts   []view.Option
	SubcatSel    string
	ProductCount int
	Paid         bool
	ReferralCode string
	Package      payments.ExhibitorPackage
}

func onboardingDisplayStep(raw string, furthest int) int {
	if furthest < 1 {
		furthest = 1
	}
	if furthest > onboardingFinalStep {
		furthest = onboardingFinalStep
	}
	requested, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || requested < 1 || requested > furthest {
		return furthest
	}
	return requested
}

func onboardingSteps() []onboardingStepItem {
	return []onboardingStepItem{
		{Number: 1, Key: "ob.step_contact"},
		{Number: 2, Key: "ob.step_business"},
		{Number: 3, Key: "ob.step_logo"},
		{Number: 4, Key: "ob.step_product"},
		{Number: 5, Key: "ob.step_payment"},
	}
}

func profileUpdateFromExhibitor(e domain.Exhibitor) db.ProfileUpdate {
	return db.ProfileUpdate{
		Name: e.Name, ContactRole: e.ContactRole, Tagline: e.Tagline,
		Description: e.Description, Phone: e.Phone, Hours: e.Hours,
		Location: e.Location, Website: e.Website, LogoURL: e.LogoURL,
		Instagram: e.Instagram, Facebook: e.Facebook, X: e.X,
		TikTok: e.TikTok, WhatsApp: e.WhatsApp, SubcategoryID: e.SubcategoryID,
	}
}

// nextOnboardingStep contains the forward-only progression rules separately
// from persistence so every entry point resumes at the same unfinished step.
func nextOnboardingStep(e domain.Exhibitor, u domain.User, productCount int, state domain.OnboardingState) int {
	switch state.CurrentStep {
	case 1:
		if strings.TrimSpace(u.DisplayName) != "" && e.ContactRole != "" && e.Phone != "" {
			return 2
		}
	case 2:
		if e.Description != "" && e.Location != "" && e.SubcategoryID != nil {
			return 3
		}
	case 3:
		if e.LogoURL != "" || state.LogoSkipped {
			return 4
		}
	case 4:
		if productCount > 0 || state.ProductSkipped {
			return 5
		}
	}
	return state.CurrentStep
}

// exhibitorNeedsOnboarding is the single redirect decision used after login
// and on the dashboard. A successful payment or an explicit organiser
// approval both complete the access gate — an approved exhibitor must never
// be bounced back into checkout just to reach their dashboard.
func (d *Deps) exhibitorNeedsOnboarding(ctx context.Context, userID uuid.UUID) bool {
	e, err := d.DB.Exhibitors.ByUserAndExpo(ctx, userID, consoleExpoID)
	if err != nil {
		return false
	}
	if e.ApprovedAt != nil {
		return false
	}
	if _, err := d.DB.Payments.SuccessByUser(ctx, userID, e.ExpoID); err == nil {
		return false
	}
	state, err := d.DB.Onboarding.State(ctx, e.ID)
	return err == nil && state.CompletedAt == nil
}

func (d *Deps) onboardingPaymentReady(ctx context.Context, e domain.Exhibitor) bool {
	if _, err := d.DB.Payments.SuccessByUser(ctx, e.UserID, e.ExpoID); err == nil {
		return true
	}
	state, err := d.DB.Onboarding.State(ctx, e.ID)
	return err == nil && state.CurrentStep >= onboardingFinalStep
}

func (d *Deps) reconcileOnboarding(
	ctx context.Context,
	e domain.Exhibitor,
	u domain.User,
	products []domain.Product,
	paid bool,
	state domain.OnboardingState,
) domain.OnboardingState {
	if paid {
		_ = d.DB.Onboarding.Complete(ctx, e.ID)
		if refreshed, err := d.DB.Onboarding.State(ctx, e.ID); err == nil {
			return refreshed
		}
		return state
	}
	for {
		next := nextOnboardingStep(e, u, len(products), state)
		if next == state.CurrentStep {
			break
		}
		if err := d.DB.Onboarding.Advance(ctx, e.ID, next); err != nil {
			break
		}
		state.CurrentStep = next
	}
	return state
}

func (d *Deps) MyOnboarding(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", http.StatusInternalServerError)
		return
	}
	u, err := d.DB.Users.ByID(r.Context(), e.UserID)
	if err != nil {
		http.Error(w, "account not found", http.StatusInternalServerError)
		return
	}
	state, err := d.DB.Onboarding.State(r.Context(), e.ID)
	if err != nil {
		d.Log.Error("load onboarding", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	products, _ := d.DB.Exhibitors.ListProducts(r.Context(), e.ID)
	_, payErr := d.DB.Payments.SuccessByUser(r.Context(), e.UserID, e.ExpoID)
	paid := payErr == nil
	state = d.reconcileOnboarding(r.Context(), e, u, products, paid, state)
	completed := paid || state.CompletedAt != nil || e.ApprovedAt != nil
	displayStep := onboardingDisplayStep(r.URL.Query().Get("step"), state.CurrentStep)

	subs, _ := d.DB.Venue.ListSubcategories(r.Context(), e.ExpoID)
	opts := make([]view.Option, 0, len(subs))
	for _, sc := range subs {
		opts = append(opts, view.Option{
			Value: strconv.Itoa(sc.ID),
			Label: fmt.Sprintf("%s · %s", sc.CategoryName, sc.Label),
		})
	}
	sel := ""
	if e.SubcategoryID != nil {
		sel = strconv.Itoa(*e.SubcategoryID)
	}
	progress := (state.CurrentStep - 1) * 100 / onboardingFinalStep
	if completed {
		progress = 100
	}
	referralCode, _ := d.DB.Referrals.CodeForExhibitor(r.Context(), e.ID)
	pkg, ok := payments.RITFPackage(state.SelectedPackageCode)
	if !ok {
		pkg, _ = payments.RITFPackage("starter")
	}
	d.RenderWith(w, r, "my_onboarding", "ob.title", onboardingData{
		E: e, ContactName: u.DisplayName, State: state,
		Step: displayStep, FurthestStep: state.CurrentStep, Progress: progress, Steps: onboardingSteps(),
		SubcatOpts: opts, SubcatSel: sel, ProductCount: len(products), Paid: completed,
		ReferralCode: referralCode, Package: pkg,
	}, "onboarding", nil)
}

func (d *Deps) MyOnboardingContact(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", http.StatusInternalServerError)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	contactName := strings.TrimSpace(r.PostFormValue("contact_name"))
	contactRole := strings.TrimSpace(r.PostFormValue("contact_role"))
	phoneRaw := strings.TrimSpace(r.PostFormValue("phone"))
	phone := normalizePhone(phoneRaw)
	if contactName == "" || contactRole == "" || phone == "" {
		d.RedirectFlash(w, r, "/my/onboarding?step=1", "ob.err_contact")
		return
	}
	upd := profileUpdateFromExhibitor(e)
	upd.ContactRole = contactRole
	upd.Phone = "+" + phone
	if upd.WhatsApp == "" {
		upd.WhatsApp = upd.Phone
	}
	if err := d.DB.Exhibitors.UpdateProfile(r.Context(), e.ID, upd); err != nil {
		d.Log.Error("onboarding contact", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	if err := d.DB.Users.UpdateDisplayName(r.Context(), e.UserID, contactName); err != nil {
		d.Log.Error("onboarding contact name", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	_ = d.DB.Onboarding.Advance(r.Context(), e.ID, 2)
	d.RedirectFlash(w, r, "/my/onboarding?step=2", "ob.saved")
}

func (d *Deps) MyOnboardingBusiness(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", http.StatusInternalServerError)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	description := strings.TrimSpace(r.PostFormValue("description"))
	location := strings.TrimSpace(r.PostFormValue("location"))
	subcategoryID, _ := strconv.Atoi(r.PostFormValue("subcategory_id"))
	validSubcategory := false
	if subs, err := d.DB.Venue.ListSubcategories(r.Context(), e.ExpoID); err == nil {
		for _, sc := range subs {
			if sc.ID == subcategoryID {
				validSubcategory = true
				break
			}
		}
	}
	if name == "" || description == "" || location == "" || !validSubcategory {
		d.RedirectFlash(w, r, "/my/onboarding?step=2", "ob.err_business")
		return
	}
	upd := profileUpdateFromExhibitor(e)
	upd.Name = name
	upd.Tagline = strings.TrimSpace(r.PostFormValue("tagline"))
	upd.Description = description
	upd.Location = location
	upd.SubcategoryID = &subcategoryID
	if err := d.DB.Exhibitors.UpdateProfile(r.Context(), e.ID, upd); err != nil {
		d.Log.Error("onboarding business", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	_ = d.DB.Onboarding.Advance(r.Context(), e.ID, 3)
	d.RedirectFlash(w, r, "/my/onboarding?step=3", "ob.saved")
}

func (d *Deps) MyOnboardingLogo(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", http.StatusInternalServerError)
		return
	}
	if err := r.ParseMultipartForm(int64(d.Cfg.UploadMaxMB) << 20); err != nil {
		d.RedirectFlash(w, r, "/my/onboarding?step=3", "ob.err_image")
		return
	}
	logoURL, err := d.saveUpload(r, e.ID.String(), "logo")
	if err != nil || logoURL == "" {
		if err != nil && !errors.Is(err, errBadImageType) {
			d.Log.Error("onboarding logo", "err", err)
		}
		d.RedirectFlash(w, r, "/my/onboarding?step=3", "ob.err_image")
		return
	}
	upd := profileUpdateFromExhibitor(e)
	upd.LogoURL = logoURL
	if err := d.DB.Exhibitors.UpdateProfile(r.Context(), e.ID, upd); err != nil {
		d.Log.Error("onboarding save logo", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	_ = d.DB.Onboarding.Advance(r.Context(), e.ID, 4)
	d.RedirectFlash(w, r, "/my/onboarding?step=4", "ob.saved")
}

func (d *Deps) MyOnboardingLogoSkip(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err == nil {
		_ = d.DB.Onboarding.SkipLogo(r.Context(), e.ID)
	}
	d.RedirectFlash(w, r, "/my/onboarding?step=4", "ob.skipped")
}

func (d *Deps) MyOnboardingProduct(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", http.StatusInternalServerError)
		return
	}
	if err := r.ParseMultipartForm(int64(d.Cfg.UploadMaxMB) << 20); err != nil {
		d.RedirectFlash(w, r, "/my/onboarding?step=4", "ob.err_product")
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	if name == "" {
		d.RedirectFlash(w, r, "/my/onboarding?step=4", "ob.err_product")
		return
	}
	var priceCents *int64
	if raw := strings.TrimSpace(r.PostFormValue("price")); raw != "" {
		if value, err := strconv.ParseInt(raw, 10, 64); err == nil && value >= 0 {
			cents := value * 100
			priceCents = &cents
		}
	}
	urls, err := d.saveUploads(r, e.ID.String(), "images")
	if err != nil {
		d.RedirectFlash(w, r, "/my/onboarding?step=4", "ob.err_image")
		return
	}
	product, err := d.DB.Exhibitors.CreateProduct(r.Context(), domain.Product{
		ExhibitorID: e.ID,
		Name:        name,
		Description: strings.TrimSpace(r.PostFormValue("description")),
		PriceCents:  priceCents,
		Currency:    "RWF",
	})
	if err != nil {
		d.Log.Error("onboarding product", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	if err := d.DB.Exhibitors.AddProductImages(r.Context(), product.ID, e.ID, urls); err != nil {
		d.Log.Error("onboarding product images", "err", err)
	}
	_ = d.DB.Onboarding.Advance(r.Context(), e.ID, 5)
	d.RedirectFlash(w, r, "/my/onboarding?step=5", "ob.saved")
}

func (d *Deps) MyOnboardingProductSkip(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err == nil {
		_ = d.DB.Onboarding.SkipProduct(r.Context(), e.ID)
	}
	d.RedirectFlash(w, r, "/my/onboarding?step=5", "ob.skipped")
}

func (d *Deps) MyOnboardingReferral(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", http.StatusInternalServerError)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	code := strings.TrimSpace(r.PostFormValue("registration_code"))
	if code != "" {
		agent, err := d.DB.Referrals.ActiveByCode(r.Context(), e.ExpoID, code)
		if err != nil {
			d.RedirectFlash(w, r, "/my/onboarding?step=5", "ob.agent_invalid")
			return
		}
		if err := d.DB.Referrals.SetExhibitorAgent(r.Context(), e.ID, agent.ID); err != nil {
			d.Log.Error("save registration referral", "exhibitor", e.ID, "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
	}
	if r.PostFormValue("intent") == "business_card" {
		if err := d.DB.Onboarding.SetSelectedPackage(r.Context(), e.ID, "starter"); err != nil {
			d.Log.Error("select digital business card", "exhibitor", e.ID, "err", err)
		}
		http.Redirect(w, r, "/my/pay?onboarding=1", http.StatusSeeOther)
		return
	}
	if err := d.DB.Onboarding.CompleteFree(r.Context(), e.ID); err != nil {
		d.Log.Error("complete free onboarding", "exhibitor", e.ID, "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/my/onboarding?completed=1", http.StatusSeeOther)
}

// MyOnboardingReferralLookup confirms a field registration code while the
// exhibitor types it. The response deliberately exposes only the agent's
// display name and canonical code.
func (d *Deps) MyOnboardingReferralLookup(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	agent, err := d.DB.Referrals.ActiveByCode(r.Context(), e.ExpoID, r.URL.Query().Get("code"))
	if errors.Is(err, db.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "registration code not found"})
		return
	}
	if err != nil {
		d.Log.Error("lookup registration referral", "exhibitor", e.ID, "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "registration code lookup unavailable"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{
		"code": agent.Code,
		"name": agent.Name,
	})
}
