package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

const (
	dealDraftExpoID = "ritf"
	dealPublicURL   = "https://expo.yoguide.africa/deal"
)

type dealCreatePage struct {
	Step             int
	Business         string
	Body             string
	Details          string
	Badge            string
	Accent           string
	ValidUntil       string
	Error            string
	Prefill          string
	BoostKTPress     bool
	BoostKTRadio     bool
	BoostKigaliToday bool
	BoostSocials     bool
	BoostServices    []dealBoostService
	IsSubscriber     bool
}

type dealSavedPage struct {
	Draft         domain.DealDraft
	Token         string
	Order         *domain.DealBoostOrder
	LatestPayment *domain.DealBoostPayment
	Enabled       bool
}

var dealDraftLimiter = struct {
	sync.Mutex
	windows map[string]*leadWindow
}{windows: map[string]*leadWindow{}}

// dealDraftAllow permits five anonymous drafts per IP per minute. The draft
// token is unguessable, but this keeps the public form from becoming a cheap
// database-flooding endpoint.
func dealDraftAllow(ip string) bool {
	dealDraftLimiter.Lock()
	defer dealDraftLimiter.Unlock()
	now := time.Now()
	if len(dealDraftLimiter.windows) > 10000 {
		for k, v := range dealDraftLimiter.windows {
			if now.Sub(v.start) > time.Minute {
				delete(dealDraftLimiter.windows, k)
			}
		}
	}
	wnd := dealDraftLimiter.windows[ip]
	if wnd == nil || now.Sub(wnd.start) > time.Minute {
		dealDraftLimiter.windows[ip] = &leadWindow{start: now, count: 1}
		return true
	}
	wnd.count++
	return wnd.count <= 5
}

func dealPrefillJSON(p dealCreatePage) string {
	boosts := make([]string, 0, 4)
	if p.BoostKTPress {
		boosts = append(boosts, "kt_press")
	}
	if p.BoostKTRadio {
		boosts = append(boosts, "kt_radio")
	}
	if p.BoostKigaliToday {
		boosts = append(boosts, "kigali_today")
	}
	if p.BoostSocials {
		boosts = append(boosts, "socials")
	}
	prices := make(map[string]int64, len(dealBoostServices))
	for _, service := range dealBoostServices {
		prices[service.Code] = service.PriceRWF
	}
	b, _ := json.Marshal(map[string]any{
		"step":     p.Step,
		"business": p.Business, "body": p.Body, "details": p.Details,
		"badge": p.Badge, "accent": p.Accent,
		"boosts": boosts, "prices": prices, "subscriber": p.IsSubscriber,
	})
	return string(b)
}

func (d *Deps) DealCreateForm(w http.ResponseWriter, r *http.Request) {
	_, subscriber := d.dealBoostSubscriber(r)
	p := dealCreatePage{Step: 1, Accent: "sunset", BoostServices: dealBoostServices, IsSubscriber: subscriber}
	p.Prefill = dealPrefillJSON(p)
	d.RenderWith(w, r, "deal_create", "Create your RITF deal", p, "auth", nil)
}

func (d *Deps) DealCreateSubmit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, int64(d.Cfg.UploadMaxMB+1)<<20)
	if err := r.ParseMultipartForm(int64(d.Cfg.UploadMaxMB) << 20); err != nil {
		http.Error(w, "The form or image is too large.", http.StatusBadRequest)
		return
	}
	p := dealCreatePage{
		Step:          4,
		Business:      strings.TrimSpace(r.PostFormValue("business")),
		Body:          strings.TrimSpace(r.PostFormValue("body")),
		Details:       strings.TrimSpace(r.PostFormValue("details")),
		Badge:         strings.TrimSpace(r.PostFormValue("badge")),
		Accent:        strings.TrimSpace(r.PostFormValue("accent")),
		ValidUntil:    strings.TrimSpace(r.PostFormValue("valid_until")),
		BoostServices: dealBoostServices,
	}
	subscriberUserID, subscriber := d.dealBoostSubscriber(r)
	p.IsSubscriber = subscriber
	quote := quoteDealBoost(r.PostForm["boost_channel"], subscriber)
	boostChannels := quote.Channels
	p.BoostKTPress = boostAllowedSelected(boostChannels, "kt_press")
	p.BoostKTRadio = boostAllowedSelected(boostChannels, "kt_radio")
	p.BoostKigaliToday = boostAllowedSelected(boostChannels, "kigali_today")
	p.BoostSocials = boostAllowedSelected(boostChannels, "socials")
	if !offerAccents[p.Accent] {
		p.Accent = "sunset"
	}
	p.Prefill = dealPrefillJSON(p)
	fail := func(msg string) {
		p.Error = msg
		d.RenderWith(w, r, "deal_create", "Create your RITF deal", p, "auth", nil)
	}

	// Honeypot: browsers never show this field, while generic form bots tend to
	// fill it. Pretend the submission worked without retaining the payload.
	if r.PostFormValue("website") != "" {
		http.Redirect(w, r, "/deal", http.StatusSeeOther)
		return
	}
	if !dealDraftAllow(clientIP(r)) {
		fail("Too many submissions from this connection. Please wait one minute and try again.")
		return
	}
	if p.Business == "" || p.Body == "" {
		p.Step = 1
		p.Prefill = dealPrefillJSON(p)
		fail("Business name and deal headline are required.")
		return
	}
	if len([]rune(p.Business)) > 120 || len([]rune(p.Body)) > 140 || len([]rune(p.Details)) > 800 {
		p.Step = 1
		p.Prefill = dealPrefillJSON(p)
		fail("Please shorten the business name, headline or details.")
		return
	}
	if len([]rune(p.Badge)) > 24 {
		p.Step = 2
		p.Prefill = dealPrefillJSON(p)
		fail("The badge can contain at most 24 characters.")
		return
	}

	var validUntil *time.Time
	if p.ValidUntil != "" {
		parsed, err := time.Parse("2006-01-02", p.ValidUntil)
		today := time.Now().Format("2006-01-02")
		max := time.Now().AddDate(1, 0, 0).Format("2006-01-02")
		if err != nil || p.ValidUntil < today || p.ValidUntil > max {
			p.Step = 2
			p.Prefill = dealPrefillJSON(p)
			fail("Choose an expiry date between today and one year from now.")
			return
		}
		validUntil = &parsed
	}

	imageURL, err := d.saveUpload(r, "deal-drafts", "image")
	if err != nil {
		p.Step = 2
		p.Prefill = dealPrefillJSON(p)
		fail("Use a JPG, PNG or WebP image within the upload limit.")
		return
	}

	draft, err := d.DB.DealDrafts.Create(r.Context(), db.DealDraftInput{
		ExpoID: dealDraftExpoID, Business: p.Business, Body: p.Body,
		Details: p.Details, ImageURL: imageURL, Badge: p.Badge, Accent: p.Accent, ValidUntil: validUntil, BoostChannels: boostChannels,
		BoostSubtotalRWF: quote.SubtotalRWF, BoostDiscountPercent: quote.DiscountPercent,
		BoostDiscountRWF: quote.DiscountRWF, BoostTotalRWF: quote.TotalRWF,
		SubscriberUserID: subscriberUserID,
	})
	if err != nil {
		d.Log.Error("create anonymous deal draft", "err", err)
		fail("We could not save your deal. Please try again.")
		return
	}
	http.Redirect(w, r, "/deal/saved/"+draft.Token.String(), http.StatusSeeOther)
}

func boostAllowedSelected(channels []string, want string) bool {
	for _, channel := range channels {
		if channel == want {
			return true
		}
	}
	return false
}

func (d *Deps) DealSaved(w http.ResponseWriter, r *http.Request) {
	token, err := uuid.Parse(chi.URLParam(r, "token"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	draft, err := d.DB.DealDrafts.OpenByToken(r.Context(), token)
	if err != nil {
		if !errors.Is(err, db.ErrNotFound) {
			d.Log.Error("load anonymous deal draft", "err", err)
		}
		http.NotFound(w, r)
		return
	}
	page := dealSavedPage{Draft: draft, Token: token.String(), Enabled: d.Pay.Enabled()}
	if order, oerr := d.DB.DealBoosts.ByDraft(r.Context(), token); oerr == nil {
		page.Order = &order
		if latest, perr := d.DB.DealBoosts.LatestPayment(r.Context(), order.ID); perr == nil {
			page.LatestPayment = &latest
		}
	}
	d.refreshBoostOnSaved(r, &page)
	d.RenderWith(w, r, "deal_saved", "Your deal is ready", page, "auth", nil)
}

func (d *Deps) DealQR(w http.ResponseWriter, r *http.Request) {
	svg, err := renderQRSVG(dealPublicURL, 720)
	if err != nil {
		d.Log.Error("deal funnel qr encode", "err", err)
		http.Error(w, "qr error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Content-Disposition", `inline; filename="ritf-publish-your-deal.svg"`)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write([]byte(svg))
}

// MyDealDraftClaim handles an already-registered exhibitor who scans the same
// QR. The saved page remains the confirmation screen and this authenticated
// POST attaches the draft without forcing a second account.
func (d *Deps) MyDealDraftClaim(w http.ResponseWriter, r *http.Request) {
	e, err := d.currentExhibitor(r)
	if err != nil {
		http.Error(w, "profile not found", http.StatusBadRequest)
		return
	}
	token, err := uuid.Parse(r.PostFormValue("deal"))
	if err != nil {
		d.RedirectFlash(w, r, "/my/offers", "That deal draft is no longer available.")
		return
	}
	if err := d.DB.DealDrafts.Claim(r.Context(), token, e.ID); err != nil {
		d.Log.Info("claim deal draft for existing exhibitor", "err", err)
		d.RedirectFlash(w, r, "/my/offers", "That deal draft is no longer available.")
		return
	}
	d.redirectAfterOfferSave(w, r, e, "/my/offers")
}
