// Package handlers holds HTTP handlers for the entire app. Each file groups
// related routes (public, auth, my, admin, analytics). All handlers are
// methods on *Deps so they share the same configuration and repositories.
package handlers

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/patrickndizeye/expo-hub/internal/analytics"
	"github.com/patrickndizeye/expo-hub/internal/assistant"
	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/config"
	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/http/templates"
	"github.com/patrickndizeye/expo-hub/internal/http/view"
	"github.com/patrickndizeye/expo-hub/internal/i18n"
	"github.com/patrickndizeye/expo-hub/internal/notify"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

// CtxLookup is the small surface the outer http package exposes to handlers
// so they can pull session and visitor id from the request context without
// importing the parent package (which would create an import cycle).
type CtxLookup interface {
	Session(*http.Request) any // returns *domain.Session or nil
	VisitorID(*http.Request) string
	Expo(*http.Request) any // returns *domain.Expo or nil
}

type Deps struct {
	Cfg    config.Config
	Log    *slog.Logger
	Tpl    *templates.Registry
	DB     *db.Deps
	Ing    *analytics.Ingestor
	Live   *analytics.LiveBus
	Ctx    CtxLookup
	Notify *notify.Sender
	Pay    *payments.Client
	AI     *assistant.Client

	expoOnce sync.Once
	expoIDs  map[string]bool
}

// The authenticated organiser/exhibitor console is RITF-only until the
// AgriShow workspace is deliberately re-enabled. Public expo routes remain
// multi-event.
const consoleExpoID = "ritf"

// knownExpo reports whether id is a real, active expo. Expo IDs are fixed at
// migration time, so one lazy load per process is enough.
func (d *Deps) knownExpo(ctx context.Context, id string) bool {
	d.expoOnce.Do(func() {
		d.expoIDs = map[string]bool{}
		if list, err := d.DB.Expos.List(ctx); err == nil {
			for _, e := range list {
				d.expoIDs[e.ID] = true
			}
		}
	})
	return d.expoIDs[id]
}

// Session helper: returns nil for anonymous.
func (d *Deps) Session(r *http.Request) *domain.Session {
	s, _ := d.Ctx.Session(r).(*domain.Session)
	return s
}

// Expo returns the current fair from the request context, or nil on
// expo-agnostic routes (chooser, auth pages).
func (d *Deps) Expo(r *http.Request) *domain.Expo {
	e, _ := d.Ctx.Expo(r).(*domain.Expo)
	return e
}

// Base returns the public URL prefix for the current expo ("/ritf"), or ""
// when the request carries no expo context.
func (d *Deps) Base(r *http.Request) string {
	if e := d.Expo(r); e != nil {
		return "/" + e.ID
	}
	return ""
}

// VisitorHash returns the HMAC of the visitor cookie (server-side identifier).
func (d *Deps) VisitorHash(r *http.Request) []byte {
	return auth.HMACVisitor(d.Cfg.SessionKey, d.Ctx.VisitorID(r))
}

// Render composes a view.Data envelope and streams the page to the response.
// On error it logs and falls back to a 500 — do not surface template errors
// to end users.
func (d *Deps) Render(w http.ResponseWriter, r *http.Request, page string, title string, pageData any) {
	d.RenderWith(w, r, page, title, pageData, "", nil)
}

// RenderWith is Render + explicit layout ("" or "app") and breadcrumbs.
func (d *Deps) RenderWith(w http.ResponseWriter, r *http.Request, page, title string, pageData any, layout string, crumbs []view.Crumb) {
	sess := d.Session(r)
	csrf := ""
	if sess != nil {
		csrf = sess.CSRF
	}
	lang := i18n.Resolve(r)
	if q := r.URL.Query().Get("lang"); i18n.Supported(q) {
		http.SetCookie(w, &http.Cookie{
			Name: i18n.CookieName, Value: q, Path: "/",
			MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode,
		})
	}
	consent := ""
	if c, err := r.Cookie("ritf_consent"); err == nil {
		consent = c.Value
	}
	// Impersonation is only real when the admin cookie maps to a live admin
	// session AND the viewer is currently on a non-admin session; a stale
	// cookie left behind by an old impersonation must not flip this on.
	impersonating := false
	if sess != nil && sess.Role != domain.RoleAdmin {
		if c, err := r.Cookie(auth.AdminSessionCookieName); err == nil && c.Value != "" {
			if adminSess, err := d.DB.Sessions.Get(r.Context(), auth.HashToken(c.Value)); err == nil && adminSess.Role == domain.RoleAdmin {
				impersonating = true
			}
		}
	}
	langURL := make(map[string]string, 3)
	for _, l := range []string{"rw", "fr", "en"} {
		q := r.URL.Query()
		q.Set("lang", l)
		langURL[l] = r.URL.Path + "?" + q.Encode()
	}
	// The sidebar switcher lists every fair for admins, but only the fairs an
	// exhibitor actually has a profile at (switching elsewhere would no-op).
	var expos []domain.Expo
	if layout == "app" && sess != nil {
		all, _ := d.DB.Expos.List(r.Context())
		if sess.Role == domain.RoleAdmin {
			for _, e := range all {
				if e.ID == consoleExpoID {
					expos = append(expos, e)
				}
			}
		} else if profiles, err := d.DB.Exhibitors.ListByUser(r.Context(), sess.UserID); err == nil {
			for _, e := range all {
				if e.ID != consoleExpoID {
					continue
				}
				for _, p := range profiles {
					if p.ExpoID == e.ID {
						expos = append(expos, e)
						break
					}
				}
			}
		}
	}
	v := &view.Data{
		Title:         i18n.T(lang, title),
		CSRF:          csrf,
		User:          sess,
		Expo:          d.Expo(r),
		Expos:         expos,
		Base:          d.Base(r),
		Page:          pageData,
		Flash:         r.URL.Query().Get("flash"),
		Layout:        layout,
		Path:          r.URL.Path,
		Lang:          lang,
		LangURL:       langURL,
		Consent:       consent,
		Impersonating: impersonating,
		Crumbs:        crumbs,
	}
	// Render into a buffer so failures don't leave a half-written response.
	buf := &bytes.Buffer{}
	if err := d.Tpl.Render(buf, page, v); err != nil {
		d.Log.Error("render", slog.String("page", page), slog.Any("err", err))
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

// RenderApp is the shortcut for the authenticated sidebar shell.
func (d *Deps) RenderApp(w http.ResponseWriter, r *http.Request, page, title string, pageData any, crumbs ...view.Crumb) {
	d.RenderWith(w, r, page, title, pageData, "app", crumbs)
}

// RedirectFlash sends a 303 (POST-redirect-GET) with a short-lived flash message
// carried in the query string. Small footprint, no server-side flash storage.
func (d *Deps) RedirectFlash(w http.ResponseWriter, r *http.Request, path, msg string) {
	if msg == "" {
		http.Redirect(w, r, path, http.StatusSeeOther)
		return
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	http.Redirect(w, r, path+sep+"flash="+url.QueryEscape(msg), http.StatusSeeOther)
}
