package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/http/view"
)

// myDashboardData is a small envelope for the exhibitor dashboard.
type myDashboardData struct {
	E     domain.Exhibitor
	Stats db.ExhibitorStats
	Booth *domain.Booth

	// Plot this profile holds: code + status ("reserved" = pending an
	// organiser's approval, "assigned" = confirmed). Empty when none.
	BoothCode   string
	BoothStatus string

	NumProducts int
	NumOffers   int
	NumImages   int
	LeadStats   db.LeadStats
	Done, Total int
	Pct         int
	Paid        bool

	// Profiles across expos; the dashboard shows a switcher when > 1.
	Profiles []domain.Exhibitor
	// Fairs the user has no profile at yet — drives the "join" card.
	OtherExpos []domain.Expo
}

// currentExhibitor returns the user's profile for the working expo (resolved
// by myExpoMW from the my_expo cookie / their first profile).
func (d *Deps) currentExhibitor(r *http.Request) (domain.Exhibitor, error) {
	sess := d.Session(r)
	if sess == nil {
		return domain.Exhibitor{}, errors.New("no session")
	}
	expo := d.Expo(r)
	if expo == nil {
		return domain.Exhibitor{}, errors.New("no expo context")
	}
	return d.DB.Exhibitors.ByUserAndExpo(r.Context(), sess.UserID, expo.ID)
}

// MyExpoSwitch is retained for compatibility, but the exhibitor console is
// intentionally pinned to RITF for now.
func (d *Deps) MyExpoSwitch(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: "my_expo", Value: consoleExpoID, Path: "/my",
		MaxAge: 180 * 24 * 3600, SameSite: http.SameSiteLaxMode, HttpOnly: true,
	})
	http.Redirect(w, r, "/my", http.StatusSeeOther)
}

// MyJoinExpo creates the user's profile at a second fair (name and slug are
// carried over from an existing profile) and switches the console to it.
func (d *Deps) MyJoinExpo(w http.ResponseWriter, r *http.Request) {
	sess := d.Session(r)
	id := r.PostFormValue("expo")
	if id != consoleExpoID || !d.knownExpo(r.Context(), id) {
		http.Redirect(w, r, "/my", http.StatusSeeOther)
		return
	}
	if _, err := d.DB.Exhibitors.ByUserAndExpo(r.Context(), sess.UserID, id); err == nil {
		// Already there — just switch.
		d.MyExpoSwitch(w, r)
		return
	}
	profiles, err := d.DB.Exhibitors.ListByUser(r.Context(), sess.UserID)
	if err != nil || len(profiles) == 0 {
		http.Redirect(w, r, "/my", http.StatusSeeOther)
		return
	}
	src := profiles[0]
	if _, err := d.DB.Exhibitors.Create(r.Context(), id, sess.UserID, src.Name, src.Slug, src.ContactRole, nil); err != nil {
		d.Log.Error("join expo", "err", err)
		d.RedirectFlash(w, r, "/my", "Could not join the fair. Please try again.")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "my_expo", Value: id, Path: "/my",
		MaxAge: 180 * 24 * 3600, SameSite: http.SameSiteLaxMode, HttpOnly: true,
	})
	http.Redirect(w, r, "/my", http.StatusSeeOther)
}

func (d *Deps) MyDashboard(w http.ResponseWriter, r *http.Request) {
	if d.exhibitorNeedsOnboarding(r.Context(), d.Session(r).UserID) {
		http.Redirect(w, r, "/my/onboarding", http.StatusSeeOther)
		return
	}
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Redirect(w, r, "/my/profile?flash=Please+complete+your+profile", http.StatusSeeOther)
		return
	}
	stats, _ := d.DB.Analytics.ExhibitorStats(r.Context(), e.ID)
	products, _ := d.DB.Exhibitors.ListProducts(r.Context(), e.ID)
	offers, _ := d.DB.Exhibitors.ListOffers(r.Context(), e.ID)
	images, _ := d.DB.Exhibitors.ListImages(r.Context(), e.ID)
	leadStats, _ := d.DB.Leads.Stats(r.Context(), e.ID)

	profiles, _ := d.DB.Exhibitors.ListByUser(r.Context(), d.Session(r).UserID)
	profiles = slices.DeleteFunc(profiles, func(p domain.Exhibitor) bool { return p.ExpoID != consoleExpoID })
	data := myDashboardData{
		E: e, Stats: stats,
		NumProducts: len(products), NumOffers: len(offers), NumImages: len(images),
		LeadStats: leadStats, Profiles: profiles,
	}
	if code, status, found, err := d.DB.Venue.BoothForExhibitor(r.Context(), e.ID); err == nil && found {
		data.BoothCode, data.BoothStatus = code, status
	}
	if e.ApprovedAt != nil {
		data.Paid = true
	} else if _, err := d.DB.Payments.SuccessByUser(r.Context(), d.Session(r).UserID, e.ExpoID); err == nil {
		data.Paid = true
	}
	steps := []bool{
		e.Description != "", e.Phone != "", e.Location != "", e.LogoURL != "",
		len(products) > 0, len(offers) > 0, len(images) > 0,
	}
	data.Total = len(steps)
	for _, ok := range steps {
		if ok {
			data.Done++
		}
	}
	if data.Total > 0 {
		data.Pct = data.Done * 100 / data.Total
	}
	d.RenderApp(w, r, "my_dashboard", "My stand", data)
}

// ---------- Uploads (shared by profile logo, product photos, gallery) ----------

// allowedMime maps the file's content-type header to a safe extension.
var allowedMime = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

var errBadImageType = errors.New("unsupported image type")
var errBannerNeedsCrop = errors.New("banner must be cropped to 1600x900 JPEG")

// saveUpload stores the multipart file under UploadDir/<exhibitor>/ and returns
// its public /uploads/... URL. Returns ("", nil) when the field was left empty.
func (d *Deps) saveUpload(r *http.Request, exhibitorID string, field string) (string, error) {
	file, hdr, err := r.FormFile(field)
	if errors.Is(err, http.ErrMissingFile) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	_ = file.Close()
	return d.saveUploadHeader(hdr, exhibitorID)
}

// saveUploads stores every file submitted under a multi-file field and
// returns their public URLs. An empty field yields (nil, nil).
func (d *Deps) saveUploads(r *http.Request, exhibitorID string, field string) ([]string, error) {
	if r.MultipartForm == nil {
		return nil, nil
	}
	var urls []string
	for _, hdr := range r.MultipartForm.File[field] {
		u, err := d.saveUploadHeader(hdr, exhibitorID)
		if err != nil {
			return urls, err
		}
		urls = append(urls, u)
	}
	return urls, nil
}

func (d *Deps) saveUploadHeader(hdr *multipart.FileHeader, exhibitorID string) (string, error) {
	file, err := hdr.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()
	ext, ok := allowedMime[hdr.Header.Get("Content-Type")]
	if !ok {
		return "", errBadImageType
	}
	dir := filepath.Join(d.Cfg.UploadDir, exhibitorID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	nameBytes := make([]byte, 8)
	_, _ = rand.Read(nameBytes)
	filename := hex.EncodeToString(nameBytes) + ext
	full := filepath.Join(dir, filename)
	out, err := os.Create(full)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, file); err != nil {
		_ = out.Close()
		_ = os.Remove(full)
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	return "/uploads/" + exhibitorID + "/" + filename, nil
}

// validateCroppedBanner is the server-side guard for the profile cropper. The
// browser always exports a 1600x900 JPEG; checking it here prevents uncropped
// originals (or clients with failed JavaScript) from reintroducing banners
// that are clipped differently on visitors' phones.
func validateCroppedBanner(hdr *multipart.FileHeader) error {
	if hdr.Header.Get("Content-Type") != "image/jpeg" {
		return errBannerNeedsCrop
	}
	file, err := hdr.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	cfg, format, err := image.DecodeConfig(file)
	if err != nil || format != "jpeg" || cfg.Width != 1600 || cfg.Height != 900 {
		return errBannerNeedsCrop
	}
	return nil
}

// parseVariants reads the parallel variant_label / variant_price form arrays.
func parseVariants(r *http.Request) []domain.ProductVariant {
	labels := r.PostForm["variant_label"]
	prices := r.PostForm["variant_price"]
	var out []domain.ProductVariant
	for i, l := range labels {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		v := domain.ProductVariant{Label: l}
		if i < len(prices) {
			if p := strings.TrimSpace(prices[i]); p != "" {
				if f, err := strconv.ParseFloat(p, 64); err == nil {
					c := int64(f * 100)
					v.PriceCents = &c
				}
			}
		}
		out = append(out, v)
	}
	return out
}

// ---------- Profile (identity, contact, logo, socials, photos) ----------

type myProfileData struct {
	E           domain.Exhibitor
	Paid        bool
	ContactName string
	SubcatOpts  []view.Option
	SubcatSel   string // selected subcategory id as text ("" = none)
	Images      []domain.ExhibitorImage
}

func (d *Deps) MyProfileForm(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	subs, _ := d.DB.Venue.ListSubcategories(r.Context(), e.ExpoID)
	opts := make([]view.Option, 0, len(subs))
	for _, sc := range subs {
		opts = append(opts, view.Option{
			Value: strconv.Itoa(sc.ID),
			Label: fmt.Sprintf("Zone %s · %s (%s)", sc.ZoneID, sc.Label, sc.CategoryName),
		})
	}
	sel := ""
	if e.SubcategoryID != nil {
		sel = strconv.Itoa(*e.SubcategoryID)
	}
	images, _ := d.DB.Exhibitors.ListImages(r.Context(), e.ID)
	contactName := ""
	if u, userErr := d.DB.Users.ByID(r.Context(), e.UserID); userErr == nil {
		contactName = u.DisplayName
	}
	d.RenderApp(w, r, "my_profile", "Profile", myProfileData{E: e, Paid: d.visibilityPaid(r, e), ContactName: contactName, SubcatOpts: opts, SubcatSel: sel, Images: images})
}

func (d *Deps) MyProfileSubmit(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	if err := r.ParseMultipartForm(int64(d.Cfg.UploadMaxMB) << 20); err != nil {
		http.Error(w, "upload too large", http.StatusRequestEntityTooLarge)
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	if name == "" {
		name = e.Name
	}
	contactName := strings.TrimSpace(r.PostFormValue("contact_name"))
	contactRole := strings.TrimSpace(r.PostFormValue("contact_role"))
	if contactName == "" || contactRole == "" {
		d.RedirectFlash(w, r, "/my/profile", "Contact person name and role are required")
		return
	}
	cardSlug, validSlug := normalizeCardSlug(r.PostFormValue("slug"))
	if !validSlug {
		d.RedirectFlash(w, r, "/my/profile", "Choose a business card link between 3 and 64 letters or numbers")
		return
	}
	upd := db.ProfileUpdate{
		Name:        name,
		Slug:        cardSlug,
		ContactRole: contactRole,
		Tagline:     strings.TrimSpace(r.PostFormValue("tagline")),
		Description: strings.TrimSpace(r.PostFormValue("description")),
		Phone:       strings.TrimSpace(r.PostFormValue("phone")),
		Hours:       strings.TrimSpace(r.PostFormValue("hours")),
		Location:    strings.TrimSpace(r.PostFormValue("location")),
		Website:     strings.TrimSpace(r.PostFormValue("website")),
		Instagram:   strings.TrimSpace(r.PostFormValue("instagram")),
		Facebook:    strings.TrimSpace(r.PostFormValue("facebook")),
		X:           strings.TrimSpace(r.PostFormValue("x")),
		TikTok:      strings.TrimSpace(r.PostFormValue("tiktok")),
		WhatsApp:    strings.TrimSpace(r.PostFormValue("whatsapp")),
		LogoURL:     e.LogoURL,
	}
	if upd.Location == "" {
		d.RedirectFlash(w, r, "/my/profile", "Location is required")
		return
	}
	if v := r.PostFormValue("subcategory_id"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			upd.SubcategoryID = &n
		}
	}
	if url, err := d.saveUpload(r, e.ID.String(), "logo"); err != nil {
		if errors.Is(err, errBadImageType) {
			d.RedirectFlash(w, r, "/my/profile", "Only JPG, PNG or WebP images")
			return
		}
		d.Log.Error("logo upload", "err", err)
		http.Error(w, "storage error", 500)
		return
	} else if url != "" {
		upd.LogoURL = url
	}
	if err := d.DB.Exhibitors.UpdateProfile(r.Context(), e.ID, upd); err != nil {
		if errors.Is(err, db.ErrConflict) {
			d.RedirectFlash(w, r, "/my/profile", "That business card link is already in use")
			return
		}
		d.Log.Error("update profile", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	if err := d.DB.Users.UpdateDisplayName(r.Context(), e.UserID, contactName); err != nil {
		d.Log.Error("update contact person name", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	d.RedirectFlash(w, r, "/my/profile", "Profile saved")
}

// ---------- Products ----------

type myProductsData struct {
	E        domain.Exhibitor
	Paid     bool
	Products []domain.Product
}

func (d *Deps) MyProducts(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	products, err := d.DB.Exhibitors.ListProducts(r.Context(), e.ID)
	if err != nil {
		d.Log.Error("list products", "err", err)
	}
	d.RenderApp(w, r, "my_products", "Products", myProductsData{E: e, Paid: d.visibilityPaid(r, e), Products: products})
}

func (d *Deps) MyProductCreate(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	if err := r.ParseMultipartForm(int64(d.Cfg.UploadMaxMB) << 20); err != nil {
		http.Error(w, "upload too large", http.StatusRequestEntityTooLarge)
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	if name == "" {
		d.RedirectFlash(w, r, "/my/products", "Product name required")
		return
	}
	currency := strings.TrimSpace(r.PostFormValue("currency"))
	if currency == "" {
		currency = "RWF"
	}
	var priceCents *int64
	if v := strings.TrimSpace(r.PostFormValue("price")); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			p := int64(f * 100)
			priceCents = &p
		}
	}
	urls, err := d.saveUploads(r, e.ID.String(), "images")
	if err != nil {
		if errors.Is(err, errBadImageType) {
			d.RedirectFlash(w, r, "/my/products", "Only JPG, PNG or WebP images")
			return
		}
		d.Log.Error("product image upload", "err", err)
		http.Error(w, "storage error", 500)
		return
	}
	sortOrder, _ := strconv.Atoi(r.PostFormValue("sort_order"))

	p, err := d.DB.Exhibitors.CreateProduct(r.Context(), domain.Product{
		ExhibitorID: e.ID, Name: name, Description: strings.TrimSpace(r.PostFormValue("description")),
		PriceCents: priceCents, Currency: currency, SortOrder: sortOrder,
	})
	if err != nil {
		d.Log.Error("create product", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	if err := d.DB.Exhibitors.AddProductImages(r.Context(), p.ID, e.ID, urls); err != nil {
		d.Log.Error("add product images", "err", err)
	}
	if vs := parseVariants(r); len(vs) > 0 {
		if err := d.DB.Exhibitors.ReplaceVariants(r.Context(), p.ID, e.ID, vs); err != nil {
			d.Log.Error("save variants", "err", err)
		}
	}
	http.Redirect(w, r, "/my/products", http.StatusSeeOther)
}

func (d *Deps) MyProductUpdate(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	if err := r.ParseMultipartForm(int64(d.Cfg.UploadMaxMB) << 20); err != nil {
		http.Error(w, "upload too large", http.StatusRequestEntityTooLarge)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	name := strings.TrimSpace(r.PostFormValue("name"))
	if name == "" {
		d.RedirectFlash(w, r, "/my/products", "Product name required")
		return
	}
	currency := strings.TrimSpace(r.PostFormValue("currency"))
	if currency == "" {
		currency = "RWF"
	}
	var priceCents *int64
	if v := strings.TrimSpace(r.PostFormValue("price")); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			p := int64(f * 100)
			priceCents = &p
		}
	}
	err = d.DB.Exhibitors.UpdateProduct(r.Context(), domain.Product{
		ID: id, ExhibitorID: e.ID, Name: name,
		Description: strings.TrimSpace(r.PostFormValue("description")),
		PriceCents:  priceCents, Currency: currency,
	})
	if err != nil {
		d.Log.Error("update product", "err", err)
		http.Error(w, "server error", 500)
		return
	}

	// New photos appended, checked ones removed.
	urls, err := d.saveUploads(r, e.ID.String(), "images")
	if err != nil {
		if errors.Is(err, errBadImageType) {
			d.RedirectFlash(w, r, "/my/products", "Only JPG, PNG or WebP images")
			return
		}
		d.Log.Error("product image upload", "err", err)
		http.Error(w, "storage error", 500)
		return
	}
	if err := d.DB.Exhibitors.AddProductImages(r.Context(), id, e.ID, urls); err != nil {
		d.Log.Error("add product images", "err", err)
	}
	var removeIDs []int
	for _, v := range r.PostForm["del_image"] {
		if n, err := strconv.Atoi(v); err == nil {
			removeIDs = append(removeIDs, n)
		}
	}
	if err := d.DB.Exhibitors.DeleteProductImages(r.Context(), e.ID, removeIDs); err != nil {
		d.Log.Error("delete product images", "err", err)
	}

	if err := d.DB.Exhibitors.ReplaceVariants(r.Context(), id, e.ID, parseVariants(r)); err != nil {
		d.Log.Error("save variants", "err", err)
	}
	d.RedirectFlash(w, r, "/my/products", "Saved")
}

func (d *Deps) MyProductDelete(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	_ = d.DB.Exhibitors.DeleteProduct(r.Context(), id, e.ID)
	http.Redirect(w, r, "/my/products", http.StatusSeeOther)
}

// ---------- Offers ----------

type myOffersData struct {
	E      domain.Exhibitor
	Paid   bool
	Offers []domain.Offer
}

func (d *Deps) MyOffers(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	offers, err := d.DB.Exhibitors.ListOffers(r.Context(), e.ID)
	if err != nil {
		d.Log.Error("list offers", "err", err)
	}
	d.RenderApp(w, r, "my_offers", "Offers", myOffersData{E: e, Paid: d.visibilityPaid(r, e), Offers: offers})
}

func (d *Deps) visibilityPaid(r *http.Request, e domain.Exhibitor) bool {
	if e.ApprovedAt != nil {
		return true
	}
	_, err := d.DB.Payments.SuccessByUser(r.Context(), e.UserID, e.ExpoID)
	return err == nil
}

func (d *Deps) redirectAfterOfferSave(w http.ResponseWriter, r *http.Request, e domain.Exhibitor, destination string) {
	active, boost := d.visibilityCheckout(r.Context(), e)
	if !active && d.exhibitorNeedsOnboarding(r.Context(), e.UserID) {
		d.RedirectFlash(w, r, "/my/onboarding", "Deal saved — complete your account setup")
		return
	}
	if !active || boost != nil {
		message := "Deal saved — complete visibility payment to publish"
		if active {
			message = "Deal saved — complete your selected promotion payment"
		}
		d.RedirectFlash(w, r, "/my/pay?from=deal", message)
		return
	}
	d.RedirectFlash(w, r, destination, "Deal is live in yoInfo")
}

// offerAccents is the fixed palette an exhibitor can pick for their deal
// card. "" means the default brand look.
var offerAccents = map[string]bool{
	"": true, "sunset": true, "forest": true, "royal": true,
	"berry": true, "gold": true, "night": true,
}

// parseOfferInput reads the shared offer form fields (multipart, because of
// the optional card photo) and normalises them.
func (d *Deps) parseOfferInput(r *http.Request, exhibitorID string) (db.OfferInput, error) {
	if err := r.ParseMultipartForm(int64(d.Cfg.UploadMaxMB) << 20); err != nil {
		return db.OfferInput{}, err
	}
	in := db.OfferInput{
		Body:    strings.TrimSpace(r.PostFormValue("body")),
		Details: strings.TrimSpace(r.PostFormValue("details")),
		Badge:   strings.TrimSpace(r.PostFormValue("badge")),
	}
	if len(in.Badge) > 24 {
		in.Badge = in.Badge[:24]
	}
	if accent := r.PostFormValue("accent"); offerAccents[accent] {
		in.Accent = accent
	}
	if raw := r.PostFormValue("valid_until"); raw != "" {
		if t, err := time.Parse("2006-01-02", raw); err == nil {
			in.ValidUntil = &t
		}
	}
	url, err := d.saveUpload(r, exhibitorID, "image")
	if err != nil {
		return db.OfferInput{}, err
	}
	in.ImageURL = url
	return in, nil
}

// offerPrefillJSON seeds the Alpine live-preview state on the offer edit
// pages (exhibitor and admin share the shape with the composer).
func offerPrefillJSON(body, details, badge, accent, imageURL string) string {
	b, _ := json.Marshal(map[string]string{
		"body": body, "details": details, "badge": badge, "accent": accent, "imgUrl": imageURL,
	})
	return string(b)
}

type myOfferEditData struct {
	E       domain.Exhibitor
	O       domain.Offer
	Prefill string
	Boost   *domain.DealBoostOrder
}

func (d *Deps) MyOfferDetail(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	o, err := d.DB.Exhibitors.GetOffer(r.Context(), id, e.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	data := myOfferEditData{E: e, O: o, Prefill: offerPrefillJSON(o.Body, o.Details, o.Badge, o.Accent, o.ImageURL)}
	if boost, berr := d.DB.DealBoosts.ByOffer(r.Context(), o.ID); berr == nil {
		if boost.ScheduledFor != nil {
			if loc, lerr := time.LoadLocation("Africa/Kigali"); lerr == nil {
				local := boost.ScheduledFor.In(loc)
				boost.ScheduledFor = &local
			}
		}
		data.Boost = &boost
	}
	d.RenderApp(w, r, "my_offer_edit", "of.edit_title", data)
}

func (d *Deps) MyOfferCreate(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	in, err := d.parseOfferInput(r, e.ID.String())
	if err != nil {
		d.RedirectFlash(w, r, "/my/offers", "Could not read the form — check the image type (JPEG, PNG or WebP).")
		return
	}
	if in.Body == "" {
		http.Redirect(w, r, "/my/offers", http.StatusSeeOther)
		return
	}
	in.SortOrder, _ = strconv.Atoi(r.PostFormValue("sort_order"))
	if _, err := d.DB.Exhibitors.CreateOffer(r.Context(), e.ID, in); err != nil {
		d.Log.Error("create offer", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	d.redirectAfterOfferSave(w, r, e, "/my/offers")
}

func (d *Deps) MyOfferUpdate(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	self := "/my/offers/" + strconv.Itoa(id)
	in, err := d.parseOfferInput(r, e.ID.String())
	if err != nil {
		d.RedirectFlash(w, r, self, "Could not read the form — check the image type (JPEG, PNG or WebP).")
		return
	}
	if in.Body == "" {
		http.Redirect(w, r, self, http.StatusSeeOther)
		return
	}
	if err := d.DB.Exhibitors.UpdateOffer(r.Context(), id, e.ID, in); err != nil {
		d.Log.Error("update offer", "err", err)
	}
	d.redirectAfterOfferSave(w, r, e, self)
}

func (d *Deps) MyOfferDelete(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	_ = d.DB.Exhibitors.DeleteOffer(r.Context(), id, e.ID)
	http.Redirect(w, r, "/my/offers", http.StatusSeeOther)
}

// ---------- Gallery photos (managed inside the Profile page) ----------

func (d *Deps) MyImageUpload(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	if err := r.ParseMultipartForm(int64(d.Cfg.UploadMaxMB) << 20); err != nil {
		http.Error(w, "upload too large", http.StatusRequestEntityTooLarge)
		return
	}
	file, hdr, err := r.FormFile("file")
	if errors.Is(err, http.ErrMissingFile) {
		http.Redirect(w, r, "/my/profile?flash=Please+choose+a+photo#photos", http.StatusSeeOther)
		return
	}
	if err != nil {
		http.Error(w, "could not read upload", http.StatusBadRequest)
		return
	}
	_ = file.Close()
	if err := validateCroppedBanner(hdr); err != nil {
		if errors.Is(err, errBannerNeedsCrop) {
			http.Redirect(w, r, "/my/profile?flash=Please+crop+the+banner+before+uploading#photos", http.StatusSeeOther)
			return
		}
		d.Log.Error("validate banner upload", "err", err)
		http.Error(w, "could not read image", http.StatusBadRequest)
		return
	}
	url, err := d.saveUpload(r, e.ID.String(), "file")
	if err != nil {
		if errors.Is(err, errBadImageType) {
			http.Redirect(w, r, "/my/profile?flash=Only+JPG,+PNG+or+WebP+images#photos", http.StatusSeeOther)
			return
		}
		d.Log.Error("image upload", "err", err)
		http.Error(w, "storage error", 500)
		return
	}
	if url == "" {
		http.Redirect(w, r, "/my/profile?flash=Please+choose+a+file#photos", http.StatusSeeOther)
		return
	}
	alt := strings.TrimSpace(r.PostFormValue("alt"))
	sort, _ := strconv.Atoi(r.PostFormValue("sort_order"))
	image, err := d.DB.Exhibitors.AddImage(r.Context(), e.ID, url, alt, sort)
	if err != nil {
		d.Log.Error("add banner image", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	if err := d.DB.Exhibitors.SetBannerImage(r.Context(), image.ID, e.ID); err != nil {
		d.Log.Error("set profile banner", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/my/profile?flash=Banner+published#photos", http.StatusSeeOther)
}

func (d *Deps) MyImageDelete(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	_ = d.DB.Exhibitors.DeleteImage(r.Context(), id, e.ID)
	http.Redirect(w, r, "/my/profile#photos", http.StatusSeeOther)
}

// ---------- Analytics (own only) ----------

type myAnalyticsData struct {
	E     domain.Exhibitor
	Stats db.ExhibitorStats
	Daily []db.DayBucket
}

func (d *Deps) MyAnalytics(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", 500)
		return
	}
	stats, _ := d.DB.Analytics.ExhibitorStats(r.Context(), e.ID)
	daily, _ := d.DB.Analytics.ExhibitorDaily(r.Context(), e.ID)
	d.RenderApp(w, r, "my_analytics", "Analytics", myAnalyticsData{
		E: e, Stats: stats, Daily: daily,
	})
}
