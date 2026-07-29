package http

import (
	"compress/gzip"
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// contextKey is our unexported key type for request context values.
type contextKey string

const (
	ctxSession   contextKey = "session"
	ctxVisitorID contextKey = "visitor"
	ctxExpo      contextKey = "expo"
)

// SessionFromCtx returns the authenticated session, or nil for anonymous.
func SessionFromCtx(ctx context.Context) *domain.Session {
	v, _ := ctx.Value(ctxSession).(*domain.Session)
	return v
}

func VisitorIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxVisitorID).(string)
	return v
}

// ExpoFromCtx returns the current expo, or nil on expo-agnostic routes.
func ExpoFromCtx(ctx context.Context) *domain.Expo {
	v, _ := ctx.Value(ctxExpo).(*domain.Expo)
	return v
}

// ---------- Logger ----------

func loggerMW(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := &statusWriter{ResponseWriter: w, status: 200}
			next.ServeHTTP(ww, r)
			// Skip the analytics ingest endpoint from logs — too noisy.
			if r.URL.Path == "/a/e" {
				return
			}
			log.Info("http",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", ww.status),
				slog.Duration("dur", time.Since(start)),
				slog.Int64("bytes", ww.bytes),
			)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }
func (w *statusWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, err
}

// Flush lets SSE handlers stream through the logger wrapper.
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// ---------- Recoverer ----------

func recoverMW(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rv := recover(); rv != nil {
					log.Error("panic", slog.Any("err", rv), slog.String("path", r.URL.Path))
					http.Error(w, "server error", 500)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// ---------- Secure headers ----------

func secureHeadersMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		// The registration announcement embeds this trusted, same-origin PDF.
		// Keep every other response unavailable to frames.
		if r.URL.Path == "/static/docs/letter-to-exhibitor-free-trial.pdf" {
			h.Set("X-Frame-Options", "SAMEORIGIN")
		} else {
			h.Set("X-Frame-Options", "DENY")
		}
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "geolocation=(), camera=(), microphone=()")
		next.ServeHTTP(w, r)
	})
}

// noStoreMW keeps auth pages out of browser/proxy caches, so a language
// switch or logout is never masked by a stale cached copy.
func noStoreMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// ---------- Gzip ----------

type gzipWriter struct {
	http.ResponseWriter
	gz *gzip.Writer
}

func (g *gzipWriter) Write(b []byte) (int, error) { return g.gz.Write(b) }

func gzipMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		// Don't gzip already-compressed content or SSE streams.
		if r.URL.Path == "/a/live" {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		gz := gzip.NewWriter(w)
		defer gz.Close()
		next.ServeHTTP(&gzipWriter{ResponseWriter: w, gz: gz}, r)
	})
}

// ---------- Session load (best-effort; never blocks anonymous requests) ----------

func sessionLoaderMW(sess *db.SessionRepo) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, err := auth.ReadSessionCookie(r)
			if err == nil {
				hash := auth.HashToken(raw)
				if s, err := sess.Get(r.Context(), hash); err == nil {
					ctx := context.WithValue(r.Context(), ctxSession, &s)
					r = r.WithContext(ctx)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ---------- Visitor cookie ----------

func visitorMW(secure bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			v, err := auth.EnsureVisitorID(w, r, secure)
			if err == nil {
				r = r.WithContext(context.WithValue(r.Context(), ctxVisitorID, v))
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ---------- Role guards ----------

func requireRoleMW(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s := SessionFromCtx(r.Context())
			if s == nil {
				http.Redirect(w, r, "/login?next="+r.URL.Path, http.StatusFound)
				return
			}
			if s.Role != role {
				// A valid user who follows a stale or wrong-role link should
				// land safely in their own workspace, never on a raw 403 page.
				http.Redirect(w, r, sessionHome(s.Role), http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ---------- CSRF verify for state-changing requests ----------

func csrfMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		s := SessionFromCtx(r.Context())
		if s == nil {
			// Anonymous POSTs (login, register, ingest) are allowed through;
			// the endpoints themselves handle their own checks.
			next.ServeHTTP(w, r)
			return
		}
		// Accept token from form value or HX-Header for HTMX partials.
		// PostFormValue (unlike ParseForm) also parses multipart bodies,
		// which the profile/product/photo upload forms use.
		tok := r.Header.Get("X-CSRF-Token")
		if tok == "" {
			tok = r.PostFormValue("csrf")
		}
		if tok == "" || tok != s.CSRF {
			if strings.Contains(r.Header.Get("Accept"), "application/json") {
				http.Error(w, "csrf failed", http.StatusForbidden)
				return
			}
			// This usually means a form was left open while the browser's
			// session changed. Reload a same-origin page with a fresh token
			// instead of showing a technical Forbidden response.
			http.Redirect(w, r, safeSessionReturn(r, s.Role), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func sessionHome(role string) string {
	switch role {
	case domain.RoleAdmin:
		return "/admin"
	case domain.RoleKT:
		return "/kt"
	default:
		return "/my"
	}
}

func safeSessionReturn(r *http.Request, role string) string {
	ref, err := url.Parse(r.Referer())
	if err != nil || ref.Host != r.Host || !strings.HasPrefix(ref.Path, "/") || strings.HasPrefix(ref.Path, "//") {
		return sessionHome(role)
	}
	target := ref.EscapedPath()
	if ref.RawQuery != "" {
		target += "?" + ref.RawQuery
	}
	return target
}

// ---------- Cache-Control for public GETs ----------

// publicCacheMW adds a short SWR cache header so browser and CDN can serve
// stale for a moment while the origin refreshes. Applied only to safe methods.
func publicCacheMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && SessionFromCtx(r.Context()) == nil {
			w.Header().Set("Cache-Control", "public, max-age=15, stale-while-revalidate=60")
		} else {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// ---------- Expo scoping ----------

// expoCtxMW resolves the {expo} URL segment into a domain.Expo for the public
// site. Unknown or inactive slugs fall through to the styled 404.
func expoCtxMW(expos *db.ExpoRepo, notFound http.HandlerFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "expo")
			if id != panelExpoID {
				notFound(w, r)
				return
			}
			e, err := expos.ByID(r.Context(), id)
			if err != nil || !e.Active {
				notFound(w, r)
				return
			}
			// Remember the visitor's fair so the root chooser can skip itself
			// next time. Only rewrite when the value actually changes.
			if c, err := r.Cookie("last_expo"); err != nil || c.Value != id {
				http.SetCookie(w, &http.Cookie{Name: "last_expo", Value: id, Path: "/",
					MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxExpo, &e)))
		})
	}
}

// The authenticated console and public site are RITF-only.
const panelExpoID = "ritf"

// adminExpoMW pins every admin page to RITF.
func adminExpoMW(expos *db.ExpoRepo) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			e, err := expos.ByID(r.Context(), panelExpoID)
			if err != nil {
				http.Error(w, "server error", http.StatusInternalServerError)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxExpo, &e)))
		})
	}
}

// myExpoMW pins the exhibitor console to RITF as well. It runs after
// requireRoleMW; individual handlers still verify that the user owns an RITF
// exhibitor profile before exposing or changing profile data.
func myExpoMW(_ *db.ExhibitorRepo, expos *db.ExpoRepo) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			e, err := expos.ByID(r.Context(), panelExpoID)
			if err != nil {
				http.Error(w, "server error", http.StatusInternalServerError)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxExpo, &e)))
		})
	}
}
