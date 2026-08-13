package handlers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/http/view"
	"github.com/patrickndizeye/expo-hub/internal/notify"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

// --- forms shape ---

type loginPage struct {
	Email string
	Error string
	Next  string
}

type registerPage struct {
	Email                     string
	DisplayName               string
	ContactRole               string
	Business                  string
	Phone                     string
	Country                   string // ISO 3166-1 alpha-2, default RW
	Channel                   string // "email" | "whatsapp"
	Error                     string
	Expo                      string        // selected expo id
	Expos                     []domain.Expo // active fairs for the picker
	Locked                    bool          // fair was pre-selected — hide the other options
	Countries                 []domain.Country
	DealToken                 string
	Deal                      *domain.DealDraft
	StandCode                 string
	BoothOpts                 []view.Option
	PackageCode               string
	YoInfoBusinessNumber      string
	ShowFreeTrialAnnouncement bool
}

type verifyPage struct {
	Email   string
	Channel string
	Masked  string // masked destination shown to the user
	Error   string
	Info    string
}

// --- helpers ---

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

var phoneStripRe = regexp.MustCompile(`[\s\-().]`)

// normalizePhone returns digits in international form (e.g. 2507xxxxxxxx) or
// "" when it doesn't look like a usable number. Local 07xxxxxxxx numbers are
// assumed to be Rwandan.
func normalizePhone(p string) string {
	p = phoneStripRe.ReplaceAllString(strings.TrimSpace(p), "")
	p = strings.TrimPrefix(p, "+")
	if strings.HasPrefix(p, "07") && len(p) == 10 {
		p = "250" + p[1:]
	}
	if len(p) < 10 || len(p) > 15 {
		return ""
	}
	for _, r := range p {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return p
}

func maskDestination(channel, dest string) string {
	if channel == "whatsapp" {
		if len(dest) > 3 {
			return "+" + strings.Repeat("•", len(dest)-3) + dest[len(dest)-3:]
		}
		return dest
	}
	at := strings.IndexByte(dest, '@')
	if at <= 1 {
		return dest
	}
	return dest[:1] + "•••" + dest[at:]
}

func validPassword(pw string) bool {
	if len(pw) < 8 {
		return false
	}
	var hasLetter, hasDigit bool
	for _, r := range pw {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	return hasLetter && hasDigit
}

// ---------- OTP ----------

const (
	otpTTL         = 10 * time.Minute
	otpMaxAttempts = 5
	otpResendAfter = 60 * time.Second
)

// newOTPCode returns a random 6-digit code.
func newOTPCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// startVerification issues a fresh code for the user over the given channel
// and returns the destination it was sent to.
func (d *Deps) startVerification(r *http.Request, u domain.User, channel string) (string, error) {
	dest := u.Email
	if channel == notify.ChannelWhatsApp {
		if u.Phone == nil || *u.Phone == "" {
			channel, dest = notify.ChannelEmail, u.Email
		} else {
			dest = *u.Phone
		}
	}
	code, err := newOTPCode()
	if err != nil {
		return "", err
	}
	if err := d.DB.OTP.Create(r.Context(), u.ID, auth.HashToken(code), channel, dest, otpTTL); err != nil {
		return "", err
	}
	if err := d.Notify.SendOTP(r.Context(), channel, dest, code); err != nil {
		d.Log.Error("send otp", "channel", channel, "err", err)
		// The code is stored; the user can hit "resend" if delivery failed.
	}
	return dest, nil
}

func verifyRedirect(w http.ResponseWriter, r *http.Request, email string) {
	http.Redirect(w, r, "/verify?e="+url.QueryEscape(email), http.StatusSeeOther)
}

// requestSecure reports whether the client reached us over HTTPS (directly or
// via a proxy). Using this instead of env mode means the session cookie is
// never marked Secure on plain-HTTP deployments, where browsers would drop it
// and silently log users out on every visit.
func requestSecure(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// issueSession creates a session row, sets the cookie, and stamps user login.
func (d *Deps) issueSession(w http.ResponseWriter, r *http.Request, u domain.User) error {
	cookieVal, hash, err := auth.NewSessionToken()
	if err != nil {
		return err
	}
	csrf, err := auth.NewCSRFToken()
	if err != nil {
		return err
	}
	exp := time.Now().Add(auth.SessionDuration)
	ip := clientIP(r)
	ua := r.UserAgent()
	if err := d.DB.Sessions.Create(r.Context(), hash, u.ID, csrf, exp, ua, ip); err != nil {
		return err
	}
	auth.SetSessionCookie(w, cookieVal, requestSecure(r))
	_ = d.DB.Users.TouchLogin(r.Context(), u.ID)
	return nil
}

func clientIP(r *http.Request) string {
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		if i := strings.IndexByte(v, ','); i >= 0 {
			return strings.TrimSpace(v[:i])
		}
		return strings.TrimSpace(v)
	}
	// net.SplitHostPort handles IPv6 (`[::1]:65432`) correctly. Fall back to
	// RemoteAddr as-is if it's not a valid host:port pair (unlikely from Go's
	// net/http, but defensive).
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// ---------- Login ----------

func (d *Deps) LoginForm(w http.ResponseWriter, r *http.Request) {
	if d.Session(r) != nil {
		http.Redirect(w, r, roleHome(d.Session(r).Role), http.StatusSeeOther)
		return
	}
	d.RenderWith(w, r, "login", "Log in", loginPage{
		Next: r.URL.Query().Get("next"),
	}, "auth", nil)
}

func (d *Deps) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	id := strings.TrimSpace(r.PostFormValue("identifier"))
	pw := r.PostFormValue("password")
	next := r.PostFormValue("next")

	fail := func(msg string) {
		d.RenderWith(w, r, "login", "Log in", loginPage{Email: id, Error: msg, Next: next}, "auth", nil)
	}

	// The identifier is either an email address or a phone number.
	var u domain.User
	var err error
	if strings.Contains(id, "@") {
		u, err = d.DB.Users.ByEmail(r.Context(), strings.ToLower(id))
	} else if p := normalizePhone(id); p != "" {
		u, err = d.DB.Users.ByPhone(r.Context(), p)
	} else {
		err = db.ErrNotFound
	}
	if err != nil {
		fail("Email/phone or password is incorrect.")
		return
	}
	if err := auth.VerifyPassword(pw, u.PasswordHash); err != nil {
		fail("Email/phone or password is incorrect.")
		return
	}
	// Exhibitors must finish OTP verification before their first session.
	if u.Role == domain.RoleExhibitor && u.VerifiedAt == nil {
		if u.Email == "" {
			// Phone-only account — nowhere to send a code; verify on the spot.
			_ = d.DB.Users.MarkVerified(r.Context(), u.ID)
		} else {
			// WhatsApp delivery is disabled for now — codes always go by email.
			channel := notify.ChannelEmail
			if c, err := d.DB.OTP.Latest(r.Context(), u.ID); err == nil && time.Since(c.CreatedAt) < otpResendAfter {
				// A fresh code is already out — don't burn another one.
			} else {
				if _, err := d.startVerification(r, u, channel); err != nil {
					d.Log.Error("start verification at login", "err", err)
				}
			}
			verifyRedirect(w, r, u.Email)
			return
		}
	}
	if err := d.issueSession(w, r, u); err != nil {
		d.Log.Error("issueSession", "err", err)
		fail("Something went wrong. Please try again.")
		return
	}
	if u.Role == domain.RoleExhibitor && d.exhibitorNeedsOnboarding(r.Context(), u.ID) {
		http.Redirect(w, r, "/my/onboarding", http.StatusSeeOther)
		return
	}
	if next != "" && strings.HasPrefix(next, "/") {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, roleHome(u.Role), http.StatusSeeOther)
}

// ---------- Register (exhibitor self-service) ----------

func (d *Deps) RegisterForm(w http.ResponseWriter, r *http.Request) {
	if d.Session(r) != nil {
		http.Redirect(w, r, roleHome(d.Session(r).Role), http.StatusSeeOther)
		return
	}
	expos, _ := d.DB.Expos.List(r.Context())
	sel := consoleExpoID
	deal, dealToken := d.dealDraftForRegistration(r.Context(), r.URL.Query().Get("deal"))
	business := ""
	if deal != nil {
		business = deal.BusinessName
	}
	packageCode := registrationPackage(r.URL.Query().Get("package"))
	d.RenderWith(w, r, "register", "Register", registerPage{
		Expo: sel, Expos: expos, Locked: true, Country: "RW", Countries: domain.Countries, Business: business,
		Deal: deal, DealToken: dealToken,
		BoothOpts: d.registrationBoothOptions(r.Context(), sel), PackageCode: packageCode,
		ShowFreeTrialAnnouncement: true,
	}, "auth", nil)
}

func registrationPackage(raw string) string {
	raw = strings.TrimSpace(raw)
	if _, ok := payments.RITFPackage(raw); ok {
		return raw
	}
	return "starter"
}

func parseYoInfoBusinessNumber(raw string) (*int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || len(raw) != 5 || n < 50001 || n > 99999 {
		return nil, fmt.Errorf("business number must be 50001..99999")
	}
	return &n, nil
}

func (d *Deps) registrationBoothOptions(ctx context.Context, expoID string) []view.Option {
	booths, err := d.DB.Venue.ListAvailableBooths(ctx, expoID)
	if err != nil {
		return nil
	}
	opts := make([]view.Option, 0, len(booths))
	for _, booth := range booths {
		opts = append(opts, view.Option{
			Value: booth.Code,
			Label: fmt.Sprintf("%s · Stand %s", booth.ZoneID, booth.Code),
		})
	}
	return opts
}

func (d *Deps) dealDraftForRegistration(ctx context.Context, raw string) (*domain.DealDraft, string) {
	token, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, ""
	}
	draft, err := d.DB.DealDrafts.OpenByToken(ctx, token)
	if err != nil || draft.ExpoID != dealDraftExpoID {
		return nil, ""
	}
	return &draft, token.String()
}

func (d *Deps) RegisterSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
	displayName := strings.TrimSpace(r.PostFormValue("display_name"))
	contactRole := strings.TrimSpace(r.PostFormValue("contact_role"))
	business := strings.TrimSpace(r.PostFormValue("business"))
	phoneRaw := strings.TrimSpace(r.PostFormValue("phone"))
	country := strings.ToUpper(strings.TrimSpace(r.PostFormValue("country")))
	pw := r.PostFormValue("password")
	expoID := consoleExpoID
	locked := true
	rawDealToken := strings.TrimSpace(r.PostFormValue("deal"))
	deal, dealToken := d.dealDraftForRegistration(r.Context(), rawDealToken)
	standCode := strings.TrimSpace(r.PostFormValue("stand_code"))
	packageCode := registrationPackage(r.PostFormValue("package"))
	businessNumberRaw := strings.TrimSpace(r.PostFormValue("yoinfo_business_number"))
	if !domain.ValidCountry(country) {
		country = "RW"
	}
	// WhatsApp delivery is disabled for now — codes always go by email.
	channel := notify.ChannelEmail

	fail := func(msg string) {
		expos, _ := d.DB.Expos.List(r.Context())
		d.RenderWith(w, r, "register", "Register", registerPage{
			Email: email, DisplayName: displayName, ContactRole: contactRole, Business: business,
			Phone: phoneRaw, Country: country, Channel: channel, Error: msg,
			Expo: expoID, Expos: expos, Locked: locked,
			Countries: domain.Countries,
			Deal:      deal, DealToken: dealToken,
			StandCode: standCode, BoothOpts: d.registrationBoothOptions(r.Context(), expoID),
			PackageCode: packageCode, YoInfoBusinessNumber: businessNumberRaw,
		}, "auth", nil)
	}
	if rawDealToken != "" && deal == nil {
		fail("That saved deal has expired or was already used. Create a new deal, or submit this form again to register without it.")
		return
	}

	if email != "" && !emailRe.MatchString(email) {
		fail("Please enter a valid email.")
		return
	}
	if displayName == "" || contactRole == "" || business == "" {
		fail("Contact person name, role and business name are required.")
		return
	}
	phone := normalizePhone(phoneRaw)
	if phoneRaw != "" && phone == "" {
		fail("Please enter a valid phone number.")
		return
	}
	if email == "" && phone == "" {
		fail("Please enter an email address or a phone number.")
		return
	}
	if !validPassword(pw) {
		fail("Password must be at least 8 characters and include a letter and a number.")
		return
	}
	businessNumber, numberErr := parseYoInfoBusinessNumber(businessNumberRaw)
	if numberErr != nil {
		fail("Enter a five-digit yoInfo Business Number from 50001 to 99999.")
		return
	}
	if businessNumber != nil {
		used, err := d.DB.Exhibitors.BusinessNumberInUse(r.Context(), *businessNumber)
		if err != nil {
			d.Log.Error("check yoinfo business number", "err", err)
			fail("Could not check that yoInfo Business Number. Please try again.")
			return
		}
		if used {
			fail("That yoInfo Business Number is already assigned. Please use another printed number.")
			return
		}
	}
	// Refuse duplicate emails/phones early with a clean message.
	if email != "" {
		if _, err := d.DB.Users.ByEmail(r.Context(), email); err == nil {
			fail("An account with this email already exists.")
			return
		} else if !errors.Is(err, db.ErrNotFound) {
			d.Log.Error("check email", "err", err)
			fail("Something went wrong. Please try again.")
			return
		}
	}
	if phone != "" {
		if _, err := d.DB.Users.ByPhone(r.Context(), phone); err == nil {
			fail("An account with this phone number already exists.")
			return
		} else if !errors.Is(err, db.ErrNotFound) {
			d.Log.Error("check phone", "err", err)
			fail("Something went wrong. Please try again.")
			return
		}
	}

	hash, err := auth.HashPassword(pw)
	if err != nil {
		fail("Please try a different password.")
		return
	}
	u, err := d.DB.Users.Create(r.Context(), email, hash, domain.RoleExhibitor, displayName, phone, country)
	if err != nil {
		d.Log.Error("create user", "err", err)
		fail("Could not create account. Please try again.")
		return
	}
	slug := slugify(business)
	if slug == "" {
		slug = slugify(u.ID.String()[:8])
	}
	ex, err := d.DB.Exhibitors.Create(r.Context(), expoID, u.ID, business, slug, contactRole, businessNumber)
	if err != nil {
		retrySlug := slug + "-" + u.ID.String()[:8]
		d.Log.Info("retry exhibitor slug", "slug", retrySlug, "err", err)
		ex, err = d.DB.Exhibitors.Create(r.Context(), expoID, u.ID, business, retrySlug, contactRole, businessNumber)
	}
	if err != nil {
		d.Log.Error("create exhibitor", "err", err)
		if cleanupErr := d.DB.Users.Delete(r.Context(), u.ID); cleanupErr != nil {
			d.Log.Error("rollback incomplete registration", "user", u.ID, "err", cleanupErr)
		}
		fail("Could not complete registration. No account was created. Please try again.")
		return
	}
	// Registration already collected this contact number. Carry it into the
	// stand profile so phone registrants are not asked for the same detail on
	// their first onboarding screen.
	if phone != "" {
		upd := profileUpdateFromExhibitor(ex)
		upd.Phone = "+" + phone
		upd.WhatsApp = upd.Phone
		if err := d.DB.Exhibitors.UpdateProfile(r.Context(), ex.ID, upd); err != nil {
			d.Log.Error("copy registration phone to exhibitor", "exhibitor", ex.ID, "err", err)
		} else {
			ex.Phone = upd.Phone
			ex.WhatsApp = upd.WhatsApp
		}
	}
	if standCode != "" {
		if err := d.DB.Exhibitors.ClaimAvailableBooth(r.Context(), ex.ID, expoID, standCode); err != nil {
			d.Log.Info("registration stand unavailable", "stand", standCode, "err", err)
			if cleanupErr := d.DB.Users.Delete(r.Context(), u.ID); cleanupErr != nil {
				d.Log.Error("rollback registration after stand conflict", "user", u.ID, "err", cleanupErr)
			}
			fail("That stand was just selected by another exhibitor. Choose another available stand.")
			return
		}
	}
	if deal != nil {
		if derr := d.DB.DealDrafts.Claim(r.Context(), deal.Token, ex.ID); derr != nil {
			d.Log.Error("claim registration deal draft", "draft", deal.Token, "exhibitor", ex.ID, "err", derr)
			if cleanupErr := d.DB.Users.Delete(r.Context(), u.ID); cleanupErr != nil {
				d.Log.Error("rollback registration after deal claim", "user", u.ID, "err", cleanupErr)
			}
			fail("We could not attach your saved offer. Your offer is still safe; please submit registration again.")
			return
		}
	}
	if _, err := d.DB.Onboarding.State(r.Context(), ex.ID); err != nil {
		d.Log.Error("create onboarding state", "exhibitor", ex.ID, "err", err)
	} else if err := d.DB.Onboarding.SetSelectedPackage(r.Context(), ex.ID, packageCode); err != nil {
		d.Log.Error("save selected package", "exhibitor", ex.ID, "package", packageCode, "err", err)
	}
	// Phone-only accounts can't receive an email code — they're verified on
	// the spot and go straight to their dashboard.
	if email == "" {
		if err := d.DB.Users.MarkVerified(r.Context(), u.ID); err != nil {
			d.Log.Error("mark verified (phone-only)", "err", err)
		}
		if err := d.issueSession(w, r, u); err != nil {
			d.Log.Error("issueSession (phone-only register)", "err", err)
			http.Redirect(w, r, "/login?flash=Account+created.+Please+log+in.", http.StatusSeeOther)
			return
		}
		flash := "/my/onboarding?welcome=1"
		if deal != nil {
			flash = "/my/onboarding?welcome=1&flash=" + url.QueryEscape("Your deal was saved. Finish these steps to publish it.")
		}
		http.Redirect(w, r, flash, http.StatusSeeOther)
		return
	}

	// No session yet — the account must be verified with the one-time code first.
	if _, err := d.startVerification(r, u, channel); err != nil {
		d.Log.Error("start verification", "err", err)
	}
	verifyRedirect(w, r, email)
}

// ---------- Verify (OTP) ----------

// verifyPageFor loads the pending code so the page can show where it was sent.
func (d *Deps) verifyPageFor(r *http.Request, email string) verifyPage {
	p := verifyPage{Email: email}
	u, err := d.DB.Users.ByEmail(r.Context(), email)
	if err != nil {
		return p
	}
	if c, err := d.DB.OTP.Latest(r.Context(), u.ID); err == nil {
		p.Channel = c.Channel
		p.Masked = maskDestination(c.Channel, c.Destination)
	}
	return p
}

func (d *Deps) VerifyForm(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("e")))
	if email == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	d.RenderWith(w, r, "verify", "Verify your account", d.verifyPageFor(r, email), "auth", nil)
}

func (d *Deps) VerifySubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
	code := strings.TrimSpace(r.PostFormValue("code"))

	fail := func(msg string) {
		p := d.verifyPageFor(r, email)
		p.Error = msg
		d.RenderWith(w, r, "verify", "Verify your account", p, "auth", nil)
	}

	u, err := d.DB.Users.ByEmail(r.Context(), email)
	if err != nil {
		fail("We could not find that account. Please register again.")
		return
	}
	if u.VerifiedAt != nil {
		http.Redirect(w, r, "/login?flash=Already+verified.+Please+log+in.", http.StatusSeeOther)
		return
	}
	c, err := d.DB.OTP.Latest(r.Context(), u.ID)
	if err != nil {
		fail("No pending code. Use “Resend code” to get a new one.")
		return
	}
	if time.Now().After(c.ExpiresAt) {
		fail("That code has expired. Use “Resend code” to get a new one.")
		return
	}
	if c.Attempts >= otpMaxAttempts {
		fail("Too many attempts. Use “Resend code” to get a new one.")
		return
	}
	if len(code) != 6 || subtle.ConstantTimeCompare(auth.HashToken(code), c.CodeHash) != 1 {
		_, _ = d.DB.OTP.BumpAttempts(r.Context(), c.ID)
		fail("That code is not correct. Check the message and try again.")
		return
	}

	if err := d.DB.Users.MarkVerified(r.Context(), u.ID); err != nil {
		d.Log.Error("mark verified", "err", err)
		fail("Something went wrong. Please try again.")
		return
	}
	_ = d.DB.OTP.DeleteForUser(r.Context(), u.ID)

	if err := d.issueSession(w, r, u); err != nil {
		d.Log.Error("issueSession", "err", err)
		http.Redirect(w, r, "/login?flash=Verified!+Please+log+in.", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/my/onboarding?welcome=1", http.StatusSeeOther)
}

func (d *Deps) VerifyResend(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
	// WhatsApp delivery is disabled for now — codes always go by email.
	channel := notify.ChannelEmail

	u, err := d.DB.Users.ByEmail(r.Context(), email)
	if err != nil || u.VerifiedAt != nil {
		verifyRedirect(w, r, email)
		return
	}
	// Basic rate limit: one code per minute.
	if c, err := d.DB.OTP.Latest(r.Context(), u.ID); err == nil && time.Since(c.CreatedAt) < otpResendAfter {
		p := d.verifyPageFor(r, email)
		p.Error = "Please wait a minute before requesting another code."
		d.RenderWith(w, r, "verify", "Verify your account", p, "auth", nil)
		return
	}
	if _, err := d.startVerification(r, u, channel); err != nil {
		d.Log.Error("resend otp", "err", err)
	}
	p := d.verifyPageFor(r, email)
	p.Info = "A new code is on its way."
	d.RenderWith(w, r, "verify", "Verify your account", p, "auth", nil)
}

// ---------- Logout ----------

func (d *Deps) Logout(w http.ResponseWriter, r *http.Request) {
	if raw, err := auth.ReadSessionCookie(r); err == nil {
		_ = d.DB.Sessions.Delete(r.Context(), auth.HashToken(raw))
	}
	// Logging out mid-impersonation must also end the admin's parked session,
	// otherwise its cookie lingers and later logins look like impersonation.
	if c, err := r.Cookie(auth.AdminSessionCookieName); err == nil && c.Value != "" {
		_ = d.DB.Sessions.Delete(r.Context(), auth.HashToken(c.Value))
	}
	auth.ClearAdminSessionCookie(w, requestSecure(r))
	auth.ClearSessionCookie(w, requestSecure(r))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func roleHome(role string) string {
	switch role {
	case domain.RoleAdmin:
		return "/admin"
	case domain.RoleKT:
		return "/kt"
	default:
		return "/my"
	}
}
