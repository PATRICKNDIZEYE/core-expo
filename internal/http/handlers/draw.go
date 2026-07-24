package handlers

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/i18n"
	"github.com/patrickndizeye/expo-hub/internal/notify"
)

const (
	drawExpoID         = "ritf"
	drawEntryCookie    = "ritf_draw_entry"
	drawReferralCookie = "ritf_draw_ref"
	drawCSRFCookie     = "ritf_draw_csrf"
)

type drawTaskView struct {
	db.DrawTask
	ShareURL string
}

type drawPage struct {
	Campaign *db.DrawCampaign
	Entry    *db.DrawEntry
	Tasks    []drawTaskView
	Tickets  []string
	CSRF     string
	Error    string
	Info     string
	Name     string
	Phone    string
	Email    string
	Winners  []db.DrawWinner
}

var drawEntryLimiter = struct {
	sync.Mutex
	windows map[string]*leadWindow
}{windows: map[string]*leadWindow{}}

func localizeDrawMessage(lang, message string) string {
	translations := map[string][2]string{
		"We could not load the participation tasks. Refresh this page to try again.":              {"Ntitwashoboye kuzana ibyo usabwa gukora. Ongera ufungure uru rupapuro.", "Impossible de charger les actions. Actualisez la page pour réessayer."},
		"Too many attempts from this connection. Please wait a few minutes and try again.":        {"Wagerageje inshuro nyinshi kuri iyi internet. Tegereza iminota mike wongere ugerageze.", "Trop de tentatives depuis cette connexion. Patientez quelques minutes puis réessayez."},
		"Enter your full name and a valid WhatsApp number.":                                       {"Andika amazina yawe yose na nimero ya WhatsApp ikora.", "Saisissez votre nom complet et un numéro WhatsApp valide."},
		"Enter a valid email address for the verification code.":                                  {"Andika email ikora kugira ngo woherezwe kode yo kwemeza.", "Saisissez une adresse e-mail valide pour recevoir le code."},
		"Email verification is temporarily unavailable. Please try again later.":                  {"Kwemeza email ntibiri gukora ubu. Ongera ugerageze nyuma.", "La vérification par e-mail est temporairement indisponible. Réessayez plus tard."},
		"This draw is not accepting entries right now.":                                           {"Tombola ntiyakira abiyandikisha muri aka kanya.", "La tombola n’accepte pas d’inscriptions pour le moment."},
		"We could not start your entry. Please try again.":                                        {"Ntitwashoboye gutangira kukwandikisha. Ongera ugerageze.", "Impossible de démarrer votre inscription. Réessayez."},
		"A verification code was sent recently. Wait one minute before requesting another.":       {"Kode iherutse koherezwa. Tegereza umunota umwe mbere yo gusaba indi.", "Un code vient d’être envoyé. Attendez une minute avant d’en demander un autre."},
		"We could not save your entry. Please try again.":                                         {"Ntitwashoboye kubika amakuru yawe. Ongera ugerageze.", "Impossible d’enregistrer votre participation. Réessayez."},
		"We sent a 6-digit verification code to your email.":                                      {"Twohereje kode y’imibare itandatu kuri email yawe.", "Nous avons envoyé un code à six chiffres à votre adresse e-mail."},
		"Start your entry again so we can verify your email.":                                     {"Ongera utangire kwiyandikisha kugira ngo twemeze email yawe.", "Recommencez votre inscription afin de vérifier votre e-mail."},
		"That code is invalid or has expired. Request a new code.":                                {"Iyo kode ntiyemewe cyangwa igihe cyayo cyarangiye. Saba indi kode.", "Ce code est invalide ou expiré. Demandez-en un nouveau."},
		"That code does not match. Check your email and try again.":                               {"Iyo kode si yo. Reba muri email yawe wongere ugerageze.", "Ce code ne correspond pas. Consultez votre e-mail et réessayez."},
		"We could not verify this entry. Please try again.":                                       {"Ntitwashoboye kwemeza kwiyandikisha kwawe. Ongera ugerageze.", "Impossible de vérifier votre participation. Réessayez."},
		"Email verified. Complete one verified task to unlock your official ticket.":              {"Email yawe yemejwe. Kora kimwe mu bisabwa kandi kigenzurwe kugira ngo ubone itike yawe.", "E-mail vérifié. Effectuez une action vérifiable pour obtenir votre billet officiel."},
		"Verify your email before submitting evidence.":                                           {"Banza wemeze email yawe mbere yo kohereza icyemezo.", "Vérifiez votre e-mail avant d’envoyer une preuve."},
		"Paste the full public Instagram post or reel URL.":                                       {"Shyiramo URL yuzuye ya post cyangwa reel ya Instagram ibonwa na bose.", "Collez l’URL complète de la publication ou du reel Instagram public."},
		"We could not submit that evidence. Please try again.":                                    {"Ntitwashoboye kwakira icyo cyemezo. Ongera ugerageze.", "Impossible d’envoyer cette preuve. Réessayez."},
		"Evidence received. An organiser will review the public post before awarding the ticket.": {"Icyemezo cyawe cyakiriwe. Abategura bazagenzura iyo post mbere yo gutanga itike.", "Preuve reçue. Les organisateurs vérifieront la publication avant d’accorder le billet."},
	}
	translated, ok := translations[message]
	if !ok {
		return message
	}
	if lang == "rw" {
		return translated[0]
	}
	if lang == "fr" {
		return translated[1]
	}
	return message
}

func drawEntryAllowed(ip string) bool {
	drawEntryLimiter.Lock()
	defer drawEntryLimiter.Unlock()
	now := time.Now()
	if len(drawEntryLimiter.windows) > 10000 {
		for key, window := range drawEntryLimiter.windows {
			if now.Sub(window.start) > 10*time.Minute {
				delete(drawEntryLimiter.windows, key)
			}
		}
	}
	window := drawEntryLimiter.windows[ip]
	if window == nil || now.Sub(window.start) > 10*time.Minute {
		drawEntryLimiter.windows[ip] = &leadWindow{start: now, count: 1}
		return true
	}
	window.count++
	return window.count <= 8
}

func drawIPHash(d *Deps, r *http.Request) []byte {
	return auth.HMACVisitor(d.Cfg.SessionKey, "draw-ip:"+clientIP(r))
}

func ensureDrawCSRF(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(drawCSRFCookie); err == nil && len(c.Value) >= 24 {
		return c.Value
	}
	token, err := auth.NewCSRFToken()
	if err != nil {
		return ""
	}
	http.SetCookie(w, &http.Cookie{Name: drawCSRFCookie, Value: token, Path: "/draw",
		Secure: requestSecure(r), SameSite: http.SameSiteStrictMode,
		Expires: time.Now().Add(24 * time.Hour), MaxAge: 86400})
	return token
}

func validDrawCSRF(r *http.Request) bool {
	c, err := r.Cookie(drawCSRFCookie)
	if err != nil || c.Value == "" {
		return false
	}
	got := r.PostFormValue("draw_csrf")
	return len(got) == len(c.Value) && subtle.ConstantTimeCompare([]byte(got), []byte(c.Value)) == 1
}

func setDrawEntryCookie(w http.ResponseWriter, r *http.Request, raw string, expires time.Time) {
	maxAge := int(time.Until(expires.Add(24 * time.Hour)).Seconds())
	if maxAge < 3600 {
		maxAge = 3600
	}
	http.SetCookie(w, &http.Cookie{Name: drawEntryCookie, Value: raw, Path: "/draw",
		HttpOnly: true, Secure: requestSecure(r), SameSite: http.SameSiteLaxMode,
		Expires: expires.Add(24 * time.Hour), MaxAge: maxAge})
}

func (d *Deps) drawEntryFromCookie(r *http.Request) (*db.DrawEntry, error) {
	c, err := r.Cookie(drawEntryCookie)
	if err != nil || c.Value == "" {
		return nil, db.ErrNotFound
	}
	e, err := d.DB.Draw.EntryByToken(r.Context(), auth.HashToken(c.Value))
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (d *Deps) drawCampaignForPage(r *http.Request) (*db.DrawCampaign, error) {
	c, err := d.DB.Draw.PublicCampaign(r.Context(), drawExpoID, time.Now())
	if err == nil {
		return &c, nil
	}
	if !errors.Is(err, db.ErrNotFound) {
		return nil, err
	}
	c, err = d.DB.Draw.AdminCampaign(r.Context(), drawExpoID)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (d *Deps) renderDraw(w http.ResponseWriter, r *http.Request, p drawPage) {
	lang := i18n.Resolve(r)
	p.Error = localizeDrawMessage(lang, p.Error)
	p.Info = localizeDrawMessage(lang, p.Info)
	csrf := ensureDrawCSRF(w, r)
	p.CSRF = csrf
	if p.Campaign == nil {
		campaign, err := d.drawCampaignForPage(r)
		if err == nil {
			p.Campaign = campaign
		}
	}
	if p.Campaign != nil && p.Entry == nil {
		if entry, err := d.drawEntryFromCookie(r); err == nil && entry.CampaignID == p.Campaign.ID {
			p.Entry = entry
		}
	}
	if p.Campaign != nil {
		var tasks []db.DrawTask
		if p.Entry != nil {
			var err error
			tasks, err = d.DB.Draw.EntryTasks(r.Context(), p.Entry.ID, p.Campaign.ID)
			if err != nil {
				d.Log.Error("load draw entry tasks", "err", err, "entry", p.Entry.ID)
				p.Error = "We could not load the participation tasks. Refresh this page to try again."
			}
			p.Tickets, err = d.DB.Draw.EntryTickets(r.Context(), p.Entry.ID)
			if err != nil {
				d.Log.Error("load draw entry tickets", "err", err, "entry", p.Entry.ID)
			}
		} else {
			var err error
			tasks, err = d.DB.Draw.Tasks(r.Context(), p.Campaign.ID, true)
			if err != nil {
				d.Log.Error("load public draw tasks", "err", err, "campaign", p.Campaign.ID)
				p.Error = "We could not load the participation tasks. Refresh this page to try again."
			}
		}
		p.Tasks = make([]drawTaskView, 0, len(tasks))
		for _, task := range tasks {
			shareURL := ""
			if p.Entry != nil {
				shareURL = publicBaseURL(r) + "/draw/r/" + url.PathEscape(p.Entry.ReferralCode) + "?via=" + task.Channel
			}
			p.Tasks = append(p.Tasks, drawTaskView{DrawTask: task, ShareURL: shareURL})
		}
		if p.Campaign.Status == "drawn" {
			p.Winners, _ = d.DB.Draw.Winners(r.Context(), p.Campaign.ID)
		}
	}
	d.RenderWith(w, r, "draw", "Expo 2026 Draw", p, "bare", nil)
}

func (d *Deps) DrawPage(w http.ResponseWriter, r *http.Request) {
	d.renderDraw(w, r, drawPage{Info: r.URL.Query().Get("info")})
}

func newReferralCode() (string, error) {
	raw, err := auth.NewCSRFToken()
	if err != nil {
		return "", err
	}
	if len(raw) > 12 {
		raw = raw[:12]
	}
	return strings.ToLower(raw), nil
}

func (d *Deps) DrawStart(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil || !validDrawCSRF(r) {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	phone := normalizePhone(r.PostFormValue("phone"))
	email := strings.TrimSpace(strings.ToLower(r.PostFormValue("email")))
	fail := func(message string) {
		d.renderDraw(w, r, drawPage{Error: message, Name: name, Phone: r.PostFormValue("phone"), Email: email})
	}
	if r.PostFormValue("website") != "" {
		http.Redirect(w, r, "/draw", http.StatusSeeOther)
		return
	}
	if !drawEntryAllowed(clientIP(r)) {
		fail("Too many attempts from this connection. Please wait a few minutes and try again.")
		return
	}
	if len([]rune(name)) < 2 || len([]rune(name)) > 100 || phone == "" {
		fail("Enter your full name and a valid WhatsApp number.")
		return
	}
	if !emailRe.MatchString(email) || len(email) > 160 {
		fail("Enter a valid email address for the verification code.")
		return
	}
	if d.Cfg.SMTPHost == "" {
		fail("Email verification is temporarily unavailable. Please try again later.")
		return
	}
	campaign, err := d.DB.Draw.PublicCampaign(r.Context(), drawExpoID, time.Now())
	if err != nil {
		fail("This draw is not accepting entries right now.")
		return
	}
	recent, err := d.DB.Draw.OTPRecentlySent(r.Context(), campaign.ID, phone, time.Now().Add(-otpResendAfter))
	if err != nil {
		d.Log.Error("draw otp rate check", "err", err)
		fail("We could not start your entry. Please try again.")
		return
	}
	if recent {
		fail("A verification code was sent recently. Wait one minute before requesting another.")
		return
	}

	var referredBy *uuid.UUID
	referralChannel := ""
	risk := "clear"
	if ref, err := r.Cookie(drawReferralCookie); err == nil {
		parts := strings.SplitN(ref.Value, ".", 2)
		if len(parts) == 2 && validDrawChannel(parts[1]) {
			if parent, err := d.DB.Draw.ReferrerByCode(r.Context(), campaign.ID, parts[0]); err == nil {
				visitorHash, ipHash := d.VisitorHash(r), drawIPHash(d, r)
				if subtle.ConstantTimeCompare(parent.VisitorHash, visitorHash) != 1 {
					referredBy = &parent.ID
					referralChannel = parts[1]
					if subtle.ConstantTimeCompare(parent.IPHash, ipHash) == 1 {
						risk = "review"
					}
				}
			}
		}
	}
	code, err := newOTPCode()
	if err != nil {
		fail("We could not start your entry. Please try again.")
		return
	}
	tokenRaw, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		fail("We could not start your entry. Please try again.")
		return
	}
	referralCode, err := newReferralCode()
	if err != nil {
		fail("We could not start your entry. Please try again.")
		return
	}
	entry, err := d.DB.Draw.StartEntry(r.Context(), db.StartDrawEntryInput{
		CampaignID: campaign.ID, Name: name, Phone: phone, Email: email,
		VisitorHash: d.VisitorHash(r), IPHash: drawIPHash(d, r), TokenHash: tokenHash,
		OTPHash: auth.HashToken(code), OTPExpiresAt: time.Now().Add(otpTTL),
		ReferralCode: referralCode, ReferredBy: referredBy,
		ReferralChannel: referralChannel, RiskStatus: risk,
	})
	if err != nil {
		d.Log.Error("start draw entry", "err", err)
		fail("We could not save your entry. Please try again.")
		return
	}
	setDrawEntryCookie(w, r, tokenRaw, campaign.ClosesAt)
	if err := d.Notify.SendOTP(r.Context(), notify.ChannelEmail, email, code); err != nil {
		d.Log.Error("send draw otp", "err", err, "entry", entry.ID)
		d.renderDraw(w, r, drawPage{Campaign: &campaign, Entry: &entry,
			Error: "We saved your entry but could not deliver the email code. Wait one minute and request another."})
		return
	}
	http.Redirect(w, r, "/draw?info="+url.QueryEscape("We sent a 6-digit verification code to your email."), http.StatusSeeOther)
}

var sixDigitRe = regexp.MustCompile(`^[0-9]{6}$`)

func (d *Deps) DrawVerify(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil || !validDrawCSRF(r) {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	entry, err := d.drawEntryFromCookie(r)
	if err != nil {
		d.renderDraw(w, r, drawPage{Error: "Start your entry again so we can verify your email."})
		return
	}
	code := strings.TrimSpace(r.PostFormValue("code"))
	if !sixDigitRe.MatchString(code) || entry.OTPExpiresAt == nil || time.Now().After(*entry.OTPExpiresAt) || entry.OTPAttempts >= otpMaxAttempts {
		d.renderDraw(w, r, drawPage{Entry: entry, Error: "That code is invalid or has expired. Request a new code."})
		return
	}
	want := auth.HashToken(code)
	if len(want) != len(entry.OTPHash) || subtle.ConstantTimeCompare(want, entry.OTPHash) != 1 {
		_ = d.DB.Draw.FailOTP(r.Context(), entry.ID)
		d.renderDraw(w, r, drawPage{Entry: entry, Error: "That code does not match. Check your email and try again."})
		return
	}
	if err := d.DB.Draw.VerifyEntry(r.Context(), entry.ID); err != nil {
		d.Log.Error("verify draw entry", "err", err)
		d.renderDraw(w, r, drawPage{Entry: entry, Error: "We could not verify this entry. Please try again."})
		return
	}
	http.Redirect(w, r, "/draw?info="+url.QueryEscape("Email verified. Complete one verified task to unlock your official ticket."), http.StatusSeeOther)
}

func validInstagramEvidence(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "instagram.com" || strings.HasSuffix(host, ".instagram.com")
}

func (d *Deps) DrawEvidence(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil || !validDrawCSRF(r) {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	entry, err := d.drawEntryFromCookie(r)
	if err != nil || entry.VerifiedAt == nil {
		d.renderDraw(w, r, drawPage{Error: "Verify your email before submitting evidence."})
		return
	}
	taskID, err := uuid.Parse(r.PostFormValue("task_id"))
	evidence := strings.TrimSpace(r.PostFormValue("evidence_url"))
	if err != nil || !validInstagramEvidence(evidence) || len(evidence) > 500 {
		d.renderDraw(w, r, drawPage{Entry: entry, Error: "Paste the full public Instagram post or reel URL."})
		return
	}
	if err := d.DB.Draw.SubmitEvidence(r.Context(), entry.ID, taskID, entry.CampaignID, evidence); err != nil {
		d.Log.Error("submit draw evidence", "err", err)
		d.renderDraw(w, r, drawPage{Entry: entry, Error: "We could not submit that evidence. Please try again."})
		return
	}
	http.Redirect(w, r, "/draw?info="+url.QueryEscape("Evidence received. An organiser will review the public post before awarding the ticket."), http.StatusSeeOther)
}

func validDrawChannel(channel string) bool {
	return channel == "whatsapp" || channel == "instagram" || channel == "sms"
}

func (d *Deps) DrawReferral(w http.ResponseWriter, r *http.Request) {
	code := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "code")))
	channel := strings.ToLower(r.URL.Query().Get("via"))
	if !validDrawChannel(channel) {
		channel = "whatsapp"
	}
	campaign, err := d.DB.Draw.PublicCampaign(r.Context(), drawExpoID, time.Now())
	if err == nil {
		if referrer, err := d.DB.Draw.ReferrerByCode(r.Context(), campaign.ID, code); err == nil {
			http.SetCookie(w, &http.Cookie{Name: drawReferralCookie, Value: code + "." + channel,
				Path: "/draw", HttpOnly: true, Secure: requestSecure(r), SameSite: http.SameSiteLaxMode,
				Expires: campaign.ClosesAt, MaxAge: int(time.Until(campaign.ClosesAt).Seconds())})
			_ = d.DB.Draw.RecordReferralHit(r.Context(), campaign.ID, referrer.ID, channel, d.VisitorHash(r), drawIPHash(d, r))
		}
	}
	http.Redirect(w, r, "/draw", http.StatusFound)
}

type adminDrawPage struct {
	Campaign db.DrawCampaign
	Tasks    []db.DrawTask
	Stats    db.DrawAdminStats
	Entries  []db.DrawAdminEntry
	Claims   []db.DrawAdminClaim
	Winners  []db.DrawWinner
	Run      *db.DrawRunInfo
	Status   string
}

func (d *Deps) AdminDraw(w http.ResponseWriter, r *http.Request) {
	campaign, err := d.DB.Draw.AdminCampaign(r.Context(), d.Expo(r).ID)
	if err != nil {
		d.Log.Error("admin draw campaign", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	status := r.URL.Query().Get("status")
	tasks, err := d.DB.Draw.Tasks(r.Context(), campaign.ID, false)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	stats, _ := d.DB.Draw.AdminStats(r.Context(), campaign.ID)
	entries, _ := d.DB.Draw.AdminEntries(r.Context(), campaign.ID, status, 250)
	claims, _ := d.DB.Draw.AdminClaims(r.Context(), campaign.ID, 100)
	winners, _ := d.DB.Draw.Winners(r.Context(), campaign.ID)
	run, _ := d.DB.Draw.RunInfo(r.Context(), campaign.ID)
	d.RenderApp(w, r, "admin_draw", "Expo 2026 draw", adminDrawPage{
		Campaign: campaign, Tasks: tasks, Stats: stats, Entries: entries,
		Claims: claims, Winners: winners, Run: run, Status: status,
	})
}

func parseDrawLocalTime(raw string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(raw), kigaliTZ)
}

func (d *Deps) AdminDrawSave(w http.ResponseWriter, r *http.Request) {
	campaign, err := d.DB.Draw.AdminCampaign(r.Context(), d.Expo(r).ID)
	if err != nil {
		d.RedirectFlash(w, r, "/admin/draw", "Draw campaign was not found.")
		return
	}
	starts, err1 := parseDrawLocalTime(r.PostFormValue("starts_at"))
	closes, err2 := parseDrawLocalTime(r.PostFormValue("closes_at"))
	drawAt, err3 := parseDrawLocalTime(r.PostFormValue("draw_at"))
	status := r.PostFormValue("status")
	minTasks, _ := strconv.Atoi(r.PostFormValue("min_verified_tasks"))
	winnerCount, _ := strconv.Atoi(r.PostFormValue("winner_count"))
	if err1 != nil || err2 != nil || err3 != nil || !starts.Before(closes) || drawAt.Before(closes) ||
		(status != "draft" && status != "open" && status != "closed") || minTasks < 0 || minTasks > 3 || winnerCount < 1 || winnerCount > 20 {
		d.RedirectFlash(w, r, "/admin/draw", "Check the campaign dates and draw settings.")
		return
	}
	campaign.Title = strings.TrimSpace(r.PostFormValue("title"))
	campaign.TitleRW = strings.TrimSpace(r.PostFormValue("title_rw"))
	campaign.Description = strings.TrimSpace(r.PostFormValue("description"))
	campaign.DescriptionRW = strings.TrimSpace(r.PostFormValue("description_rw"))
	campaign.Prize = strings.TrimSpace(r.PostFormValue("prize"))
	campaign.PrizeRW = strings.TrimSpace(r.PostFormValue("prize_rw"))
	campaign.ShareMessage = strings.TrimSpace(r.PostFormValue("share_message"))
	campaign.StartsAt, campaign.ClosesAt, campaign.DrawAt = starts, closes, drawAt
	campaign.Status, campaign.MinVerifiedTasks, campaign.WinnerCount = status, minTasks, winnerCount
	if campaign.Title == "" || campaign.Prize == "" || campaign.ShareMessage == "" ||
		len([]rune(campaign.Description)) > 800 || len([]rune(campaign.ShareMessage)) > 500 {
		d.RedirectFlash(w, r, "/admin/draw", "Add a title, prize and concise share message.")
		return
	}
	if err := d.DB.Draw.UpdateCampaign(r.Context(), campaign); err != nil {
		d.Log.Error("save draw campaign", "err", err)
		d.RedirectFlash(w, r, "/admin/draw", "Could not save the draw campaign.")
		return
	}
	d.RedirectFlash(w, r, "/admin/draw", "Draw campaign saved.")
}

func (d *Deps) AdminDrawTaskSave(w http.ResponseWriter, r *http.Request) {
	campaign, err := d.DB.Draw.AdminCampaign(r.Context(), d.Expo(r).ID)
	taskID, idErr := uuid.Parse(chi.URLParam(r, "id"))
	award, _ := strconv.Atoi(r.PostFormValue("tickets_awarded"))
	if err != nil || idErr != nil || award < 1 || award > 10 {
		d.RedirectFlash(w, r, "/admin/draw", "Check the task settings.")
		return
	}
	task := db.DrawTask{ID: taskID, Title: strings.TrimSpace(r.PostFormValue("title")),
		TitleRW:        strings.TrimSpace(r.PostFormValue("title_rw")),
		Instructions:   strings.TrimSpace(r.PostFormValue("instructions")),
		InstructionsRW: strings.TrimSpace(r.PostFormValue("instructions_rw")),
		TicketsAwarded: award, IsActive: r.PostFormValue("is_active") != ""}
	if task.Title == "" || task.Instructions == "" {
		d.RedirectFlash(w, r, "/admin/draw", "Every active task needs a title and instructions.")
		return
	}
	if err := d.DB.Draw.UpdateTask(r.Context(), campaign.ID, task); err != nil {
		d.Log.Error("save draw task", "err", err)
		d.RedirectFlash(w, r, "/admin/draw", "Could not save the task.")
		return
	}
	d.RedirectFlash(w, r, "/admin/draw", "Draw task saved.")
}

func (d *Deps) AdminDrawClaimReview(w http.ResponseWriter, r *http.Request) {
	campaign, err := d.DB.Draw.AdminCampaign(r.Context(), d.Expo(r).ID)
	claimID, idErr := uuid.Parse(chi.URLParam(r, "id"))
	action := r.PostFormValue("action")
	session := d.Session(r)
	if err != nil || idErr != nil || session == nil || (action != "approve" && action != "reject") {
		d.RedirectFlash(w, r, "/admin/draw", "Invalid evidence review.")
		return
	}
	if err := d.DB.Draw.ReviewClaim(r.Context(), campaign.ID, claimID, session.UserID, action == "approve", strings.TrimSpace(r.PostFormValue("note"))); err != nil {
		d.Log.Error("review draw evidence", "err", err)
		d.RedirectFlash(w, r, "/admin/draw", "Could not update the evidence review.")
		return
	}
	d.RedirectFlash(w, r, "/admin/draw", "Evidence review saved and ticket eligibility recalculated.")
}

func (d *Deps) AdminDrawEntryStatus(w http.ResponseWriter, r *http.Request) {
	campaign, err := d.DB.Draw.AdminCampaign(r.Context(), d.Expo(r).ID)
	entryID, idErr := uuid.Parse(chi.URLParam(r, "id"))
	action := r.PostFormValue("action")
	status := "rejected"
	if action == "restore" {
		status = "verified"
	}
	if err != nil || idErr != nil || (action != "reject" && action != "restore") {
		d.RedirectFlash(w, r, "/admin/draw", "Invalid entrant action.")
		return
	}
	if err := d.DB.Draw.SetEntryStatus(r.Context(), campaign.ID, entryID, status); err != nil {
		d.Log.Error("draw entrant status", "err", err)
		d.RedirectFlash(w, r, "/admin/draw", "Could not update the entrant.")
		return
	}
	d.RedirectFlash(w, r, "/admin/draw", "Entrant and tickets updated.")
}

func (d *Deps) AdminDrawRun(w http.ResponseWriter, r *http.Request) {
	campaign, err := d.DB.Draw.AdminCampaign(r.Context(), d.Expo(r).ID)
	session := d.Session(r)
	if err != nil || session == nil || r.PostFormValue("confirm") != "RUN DRAW" {
		d.RedirectFlash(w, r, "/admin/draw", "Type RUN DRAW to confirm the final selection.")
		return
	}
	if _, err := d.DB.Draw.Run(r.Context(), campaign.ID, session.UserID); err != nil {
		d.Log.Error("run draw", "err", err)
		if errors.Is(err, db.ErrNotFound) {
			d.RedirectFlash(w, r, "/admin/draw", "There are no eligible tickets to draw.")
			return
		}
		d.RedirectFlash(w, r, "/admin/draw", "The draw could not be completed or has already run.")
		return
	}
	d.RedirectFlash(w, r, "/admin/draw", "Draw completed. Winners and the audit seed are locked.")
}
