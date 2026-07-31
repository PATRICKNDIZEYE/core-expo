// Package http wires the entire HTTP surface: middleware, routes, and handlers.
package http

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/analytics"
	"github.com/patrickndizeye/expo-hub/internal/assistant"
	"github.com/patrickndizeye/expo-hub/internal/config"
	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/http/handlers"
	"github.com/patrickndizeye/expo-hub/internal/http/templates"
	"github.com/patrickndizeye/expo-hub/internal/notify"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

// StaticDir is the on-disk location of the static asset tree relative to the
// binary's CWD. Override via Server.StaticDir if you deploy the tree elsewhere.
const defaultStaticDir = "web/static"

// Server owns the process-wide dependencies. Instantiate once, then call
// Handler() to get the http.Handler.
type Server struct {
	Cfg       config.Config
	Log       *slog.Logger
	DB        *db.Deps
	Tpl       *templates.Registry
	Ing       *analytics.Ingestor
	Live      *analytics.LiveBus
	Pay       *payments.Client
	StaticDir string // optional; defaults to "web/static"
}

// Handler assembles chi with the full middleware chain and returns a ready
// http.Handler. Splitting the middleware wiring makes tests easy.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()

	// Global chain (order matters).
	r.Use(recoverMW(s.Log))
	r.Use(loggerMW(s.Log))
	r.Use(secureHeadersMW)
	r.Use(gzipMW)
	r.Use(sessionLoaderMW(s.DB.Sessions))
	r.Use(visitorMW(!s.Cfg.IsDev()))

	// Static files: immutable cache, served via embedded FS in prod / disk in dev.
	static := s.staticHandler()
	r.Handle("/static/*", http.StripPrefix("/static/", static))

	// Exhibitor uploads live OUTSIDE the static tree (UploadDir) and are served
	// read-only here. Filenames are server-generated hex, so no traversal risk
	// beyond what FileServer already rejects.
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", uploadsHandler(s.Cfg.UploadDir)))

	// Browsers request /favicon.ico unconditionally; point it at the static set.
	r.Get("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/static/img/favicon/favicon.ico", http.StatusMovedPermanently)
	})

	// Preserve the printed Edupoto demo QR after that business card was removed.
	// The QR now opens the Inyange Industries digital business card.
	r.Get("/edupoto", redirectEdupotoToInyangeCard)
	r.Head("/edupoto", redirectEdupotoToInyangeCard)

	// Handler groups
	h := &handlers.Deps{
		Cfg:    s.Cfg,
		Log:    s.Log,
		Tpl:    s.Tpl,
		DB:     s.DB,
		Ing:    s.Ing,
		Live:   s.Live,
		Ctx:    handlerCtxAdapter{},
		Notify: notify.New(s.Cfg, s.Log),
		Pay:    s.Pay,
		AI:     assistant.New(s.Cfg.OpenRouterKey, s.Cfg.OpenRouterModel, s.Cfg.OpenRouterBaseURL, s.Cfg.OpenRouterSiteURL),
	}

	// Expo chooser: the landing page picks a fair; everything public lives
	// under /{expo}/… after that.
	r.Group(func(r chi.Router) {
		r.Use(publicCacheMW)
		r.Get("/", h.ExpoChooser)
		r.Get("/choose", h.ExpoChooser)
	})

	// Public yoInfo feed: exhibitor deals as JSON for the guide app's reader.
	r.Get("/api/yoinfo/posts", h.YoInfoPosts)
	r.Get("/api/widget/config", h.WidgetConfig)
	r.Get("/api/widget/qr.svg", h.WidgetQR)
	r.Head("/api/widget/qr.svg", h.WidgetQR)
	r.Get("/widget", h.WidgetPreview)
	r.Head("/widget", h.WidgetPreview)

	// Public catalogue API for the guide app: live exhibitor profiles, stand
	// QR codes, and visitor lead capture.
	r.Get("/api/exhibitors", h.ApiExhibitors)
	r.Get("/api/product-of-day", h.ApiProductOfDay)
	r.Get("/api/packages", h.ApiPackages)
	r.Post("/api/assistant", h.ApiAssistant)
	r.Options("/api/assistant", h.ApiAssistantPreflight)
	r.Get("/api/qr.svg", h.ApiStandQR)
	r.Post("/api/leads", h.ApiLeadCreate)
	r.Options("/api/leads", h.ApiLeadPreflight)

	// QR acquisition funnel: compose the RITF deal first, then create or use an
	// exhibitor account to attach it. These concrete routes must precede the
	// single-segment business-card fallback below.
	r.Get("/deal/qr.svg", h.DealQR)
	r.Group(func(r chi.Router) {
		r.Use(noStoreMW)
		r.Get("/deal", h.DealCreateForm)
		r.Post("/deal", h.DealCreateSubmit)
		r.Get("/deal/saved/{token}", h.DealSaved)
		r.Get("/deal/saved/{token}/checkout", h.DealBoostCheckout)
		r.Post("/deal/saved/{token}/pay", h.DealBoostPay)
		r.Get("/deal/saved/{token}/status", h.DealBoostStatus)
		r.Get("/deal/saved/{token}/return", h.DealBoostReturn)
	})

	// RITF visitor draw. Entrants remain anonymous platform users, but phone
	// verification, referral qualification, evidence review and tickets are all
	// persisted server-side.
	r.Group(func(r chi.Router) {
		r.Use(noStoreMW)
		r.Get("/draw", h.DrawPage)
		r.Get("/draw/status", h.DrawStatus)
		r.Post("/draw/name", h.DrawNameLookup)
		r.Post("/draw/start", h.DrawStart)
		r.Post("/draw/evidence", h.DrawEvidence)
		r.Get("/draw/r/{code}", h.DrawReferral)
	})

	// Legacy pre-multi-expo URLs (printed QR codes, old links, bookmarks)
	// permanently redirect to the RITF-scoped equivalents.
	for _, p := range []string{
		"/stands", "/stands/{code}", "/e/{slug}", "/map", "/map/{code}/card",
		"/search", "/sponsors", "/about", "/events", "/events/{slug}",
		"/live", "/qr/{code}",
	} {
		r.Get(p, redirectToRITF)
	}

	// Digital business card "Save contact" download (chrome-less card pages
	// themselves resolve through the /{expo} wildcard fallback below).
	r.Get("/vcard/{slug}", h.CardVCF)
	r.Get("/b/{number}", h.BusinessCardByNumber)

	// Public, read-only table-tent approval. Editing and generation remain in
	// the authenticated admin workspace.
	r.Get("/table-tents", h.PublicTableTent)
	r.Get("/table-tents/pdf", h.PublicTableTentPDF)

	// Public site, scoped to one expo. Static segments (login, my, admin, …)
	// registered on the root router take precedence over this wildcard.
	// Unknown single-segment paths are tried as business-card slugs.
	r.Route("/{expo}", func(r chi.Router) {
		r.Use(expoCtxMW(s.DB.Expos, h.CardOrNotFound))
		r.Group(func(r chi.Router) {
			r.Use(publicCacheMW)
			r.Get("/", h.Home)
			r.Get("/stands", h.StandsList)
			r.Get("/stands/{code}", h.StandsShow)
			r.Get("/e/{slug}", h.StandBySlug)
			r.Get("/map", h.MapPage)
			r.Get("/map/{code}/card", h.MapBoothCard)
			r.Get("/search", h.Search)
			r.Get("/sponsors", h.Sponsors)
			r.Get("/about", h.About)
			r.Get("/events", h.EventsList)
			r.Get("/events/{slug}", h.EventShow)
			r.Get("/live", h.LivePage)
			r.Get("/qr/{code}", h.QRSign)
		})
		// Public event registration (POST-redirect-GET, no auth needed).
		r.Post("/events/{slug}/register", h.EventRegister)
	})

	// Auth (state-changing, so csrf applied inside per-handler where relevant)
	r.Group(func(r chi.Router) {
		r.Use(noStoreMW)
		r.Get("/login", h.LoginForm)
		r.Post("/login", h.LoginSubmit)
		r.Get("/register", h.RegisterForm)
		r.Post("/register", h.RegisterSubmit)
		r.Get("/verify", h.VerifyForm)
		r.Post("/verify", h.VerifySubmit)
		r.Post("/verify/resend", h.VerifyResend)
		r.Post("/logout", h.Logout)
	})

	// Exhibitor self-service
	r.Route("/my", func(r chi.Router) {
		r.Use(requireRoleMW("exhibitor"))
		r.Use(csrfMW)
		r.Use(myExpoMW(s.DB.Exhibitors, s.DB.Expos))
		r.Get("/", h.MyDashboard)
		r.Get("/onboarding", h.MyOnboarding)
		r.Post("/onboarding/contact", h.MyOnboardingContact)
		r.Post("/onboarding/business", h.MyOnboardingBusiness)
		r.Post("/onboarding/logo", h.MyOnboardingLogo)
		r.Post("/onboarding/logo/skip", h.MyOnboardingLogoSkip)
		r.Post("/onboarding/product", h.MyOnboardingProduct)
		r.Post("/onboarding/product/skip", h.MyOnboardingProductSkip)
		r.Get("/onboarding/referral/lookup", h.MyOnboardingReferralLookup)
		r.Post("/onboarding/referral", h.MyOnboardingReferral)
		r.Post("/expo", h.MyExpoSwitch)
		r.Post("/join", h.MyJoinExpo)
		r.Get("/profile", h.MyProfileForm)
		r.Post("/profile", h.MyProfileSubmit)
		r.Get("/products", h.MyProducts)
		r.Post("/products", h.MyProductCreate)
		r.Post("/products/{id}", h.MyProductUpdate)
		r.Post("/products/{id}/delete", h.MyProductDelete)
		r.Get("/offers", h.MyOffers)
		r.Post("/offers", h.MyOfferCreate)
		r.Post("/offers/claim-draft", h.MyDealDraftClaim)
		r.Get("/offers/{id}", h.MyOfferDetail)
		r.Post("/offers/{id}", h.MyOfferUpdate)
		r.Post("/offers/{id}/delete", h.MyOfferDelete)
		r.Post("/images", h.MyImageUpload)
		r.Post("/images/{id}/delete", h.MyImageDelete)
		r.Get("/analytics", h.MyAnalytics)
		r.Get("/qr", h.MyQR)
		r.Get("/leads", h.MyLeads)
		r.Get("/pay", h.MyPay)
		r.Post("/pay", h.MyPaySubmit)
		r.Get("/pay/status", h.MyPayStatus)
		r.Get("/pay/return", h.MyPayReturn)
		r.Get("/account", h.MyAccount)
		r.Post("/account/password", h.MyPasswordChange)
		r.Post("/account/delete", h.MyAccountDeleteStart)
		r.Post("/account/delete/confirm", h.MyAccountDeleteConfirm)
		r.Post("/impersonation/stop", h.StopImpersonating)
	})

	// Kigali Today operations. This role sees only promotion requests and can
	// schedule or complete paid media work; it has no organiser privileges.
	r.Route("/kt", func(r chi.Router) {
		r.Use(requireRoleMW("kt"))
		r.Use(csrfMW)
		r.Use(adminExpoMW(s.DB.Expos))
		r.Get("/", h.KTDashboard)
		r.Get("/account", h.KTAccount)
		r.Post("/account/password", h.MyPasswordChange)
		r.Post("/widget", h.KTWidgetSave)
		r.Post("/requests/{id}/status", h.KTRequestStatus)
	})

	// Admin
	r.Route("/admin", func(r chi.Router) {
		r.Use(requireRoleMW("admin"))
		r.Use(csrfMW)
		r.Use(adminExpoMW(s.DB.Expos))
		r.Get("/", h.AdminDashboard)
		r.Post("/expo", h.AdminExpoSwitch)
		r.Get("/settings", h.AdminSettings)
		r.Post("/settings", h.AdminSettingsSave)
		r.Get("/exhibitors", h.AdminExhibitors)
		r.Get("/table-tents", h.AdminBusinessCards)
		r.Post("/table-tents/generate", h.AdminBusinessCardsGenerate)
		r.Post("/table-tents/{number}", h.AdminBusinessCardSave)
		r.Get("/table-tents/pdf", h.AdminBusinessCardsPDF)
		r.Get("/table-tents/emo-front.png", h.AdminTableTentFrontPreview)
		r.Get("/table-tents/qr/{number}", h.AdminTableTentQR)
		// Keep bookmarks from the first release working while the UI uses the
		// correct product name: these are table tents, not business cards.
		r.Get("/business-cards", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/admin/table-tents", http.StatusMovedPermanently)
		})
		r.Post("/business-cards/generate", h.AdminBusinessCardsGenerate)
		r.Post("/business-cards/{number}", h.AdminBusinessCardSave)
		r.Get("/business-cards/pdf", h.AdminBusinessCardsPDF)
		r.Post("/exhibitors/{id}/approve", h.AdminApprove)
		r.Post("/exhibitors/{id}/revoke", h.AdminRevoke)
		r.Post("/exhibitors/{id}/assign", h.AdminAssignBooth)
		r.Post("/exhibitors/{id}/impersonate", h.AdminImpersonate)
		r.Post("/exhibitors/{id}/delete", h.AdminDeleteExhibitor)
		r.Get("/payments", h.AdminPayments)
		r.Get("/registrars", h.AdminRegistrars)
		r.Post("/registrars", h.AdminRegistrarCreate)
		r.Post("/registrars/{id}/status", h.AdminRegistrarStatus)
		r.Get("/boosts", h.AdminBoosts)
		r.Post("/boosts/{id}/status", h.AdminBoostStatus)
		r.Get("/booths", h.AdminBooths)
		r.Get("/booths/plan", h.AdminBoothsPlan)
		r.Get("/floorplan", h.AdminFloorplan)
		r.Post("/floorplan", h.AdminFloorplanSave)
		r.Post("/floorplan/preview", h.AdminFloorplanPreview)
		r.Get("/booths/{code}/panel", h.AdminBoothPanel)
		r.Post("/booths/{code}/status", h.AdminBoothStatusFromPlan)
		r.Post("/booths/{code}/assign", h.AdminBoothAssign)
		r.Post("/booths/{code}/geometry", h.AdminBoothGeometry)
		r.Get("/analytics", h.AdminAnalytics)
		r.Get("/sponsors", h.AdminSponsors)
		r.Post("/sponsors", h.AdminSponsorCreate)
		r.Post("/sponsors/{id}", h.AdminSponsorUpdate)
		r.Post("/sponsors/{id}/delete", h.AdminSponsorDelete)
		r.Get("/promotions", h.AdminPromotions)
		r.Post("/promotions", h.AdminPromotionCreate)
		r.Post("/promotions/{id}/delete", h.AdminPromotionDelete)
		r.Get("/product-of-day", h.AdminProductDay)
		r.Post("/product-of-day", h.AdminProductDaySave)
		r.Post("/product-of-day/{id}/delete", h.AdminProductDayDelete)
		r.Get("/draw", h.AdminDraw)
		r.Post("/draw", h.AdminDrawSave)
		r.Post("/draw/tasks/{id}", h.AdminDrawTaskSave)
		r.Post("/draw/claims/{id}", h.AdminDrawClaimReview)
		r.Post("/draw/entries/{id}", h.AdminDrawEntryStatus)
		r.Post("/draw/run", h.AdminDrawRun)
		r.Get("/offers", h.AdminOffers)
		r.Get("/offers/{id}", h.AdminOfferDetail)
		r.Post("/offers/{id}", h.AdminOfferUpdate)
		r.Post("/offers/{id}/hide", h.AdminOfferHide)
		r.Post("/offers/{id}/show", h.AdminOfferShow)
		r.Post("/offers/{id}/delete", h.AdminOfferDelete)
		r.Get("/yoinfo", h.AdminYoInfo)
		r.Post("/yoinfo", h.AdminYoInfoCreate)
		r.Post("/yoinfo/{id}", h.AdminYoInfoUpdate)
		r.Post("/yoinfo/{id}/delete", h.AdminYoInfoDelete)
		r.Get("/events", h.AdminEvents)
		r.Post("/events", h.AdminEventCreate)
		r.Get("/events/{id}", h.AdminEventShow)
		r.Post("/events/{id}", h.AdminEventUpdate)
		r.Post("/events/{id}/delete", h.AdminEventDelete)
		r.Post("/events/{id}/registrations/{rid}/delete", h.AdminEventRegDelete)
	})

	// Analytics
	r.Post("/a/e", h.AnalyticsIngest)
	r.Options("/a/e", h.AnalyticsPreflight)
	r.Get("/a/live", h.AnalyticsSSE)

	// Health
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	})

	// Styled 404 fallback (chi's default is plain text).
	r.NotFound(h.NotFound)

	return r
}

// handlerCtxAdapter maps our unexported context keys to helpers the handlers
// package can call. This avoids leaking contextKey outside this package.
type handlerCtxAdapter struct{}

func (handlerCtxAdapter) Session(ctx *http.Request) any      { return SessionFromCtx(ctx.Context()) }
func (handlerCtxAdapter) VisitorID(ctx *http.Request) string { return VisitorIDFromCtx(ctx.Context()) }
func (handlerCtxAdapter) Expo(ctx *http.Request) any         { return ExpoFromCtx(ctx.Context()) }

// redirectEdupotoToInyangeCard keeps the already-printed demo QR useful.
func redirectEdupotoToInyangeCard(w http.ResponseWriter, r *http.Request) {
	target := "/inyange-industries"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusMovedPermanently)
}

// redirectToRITF sends pre-multi-expo URLs to their /ritf equivalents.
func redirectToRITF(w http.ResponseWriter, r *http.Request) {
	target := "/ritf" + r.URL.Path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusMovedPermanently)
}

func (s *Server) staticHandler() http.Handler {
	dir := s.StaticDir
	if dir == "" {
		dir = defaultStaticDir
	}
	return withStaticHeaders(http.FileServer(http.Dir(dir)))
}

func uploadsHandler(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=604800")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fs.ServeHTTP(w, r)
	})
}

func withStaticHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Fingerprinted assets should live under /static/... with content-hashed
		// filenames. For now we ship a long browser cache with revalidation to
		// keep first-paint snappy without stale JS/CSS.
		if strings.HasSuffix(r.URL.Path, "yoinfo-widget.js") {
			// Partner sites keep one stable embed URL. Revalidate quickly so UX and
			// measurement fixes reach every publisher without changing their HTML.
			w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
		} else if strings.HasSuffix(r.URL.Path, ".css") || strings.HasSuffix(r.URL.Path, ".js") {
			w.Header().Set("Cache-Control", "public, max-age=3600, stale-while-revalidate=86400")
		} else if strings.HasSuffix(r.URL.Path, ".mp4") || strings.HasSuffix(r.URL.Path, ".webm") {
			// Versioned welcome media is large but immutable. Browsers can retain
			// it across expo visits, while http.FileServer still provides byte
			// ranges for immediate progressive playback on first load.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if strings.HasPrefix(r.URL.Path, "uploads/") {
			w.Header().Set("Cache-Control", "public, max-age=604800")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		h.ServeHTTP(w, r)
	})
}

// ReadTimeouts returns a slice of sensible defaults used by main to configure http.Server.
func ReadTimeouts() (read, write, idle time.Duration) {
	return 10 * time.Second, 20 * time.Second, 90 * time.Second
}
