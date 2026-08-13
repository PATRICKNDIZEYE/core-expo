package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

func requestWithSession(req *http.Request, role, csrf string) *http.Request {
	session := &domain.Session{Role: role, CSRF: csrf}
	return req.WithContext(context.WithValue(req.Context(), ctxSession, session))
}

func TestRequireRoleRedirectsWrongRoleToOwnWorkspace(t *testing.T) {
	nextCalled := false
	handler := requireRoleMW(domain.RoleAdmin)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	}))
	req := httptest.NewRequest(http.MethodGet, "https://expo.yoguide.africa/admin", nil)
	req = requestWithSession(req, domain.RoleExhibitor, "csrf")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if nextCalled {
		t.Fatal("wrong-role request reached protected handler")
	}
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	if got := rec.Header().Get("Location"); got != "/my" {
		t.Fatalf("Location = %q, want /my", got)
	}
}

func TestCSRFMismatchReloadsSameOriginPage(t *testing.T) {
	handler := csrfMW(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("CSRF mismatch reached protected handler")
	}))
	req := httptest.NewRequest(http.MethodPost, "https://expo.yoguide.africa/my/onboarding/referral", nil)
	req.Header.Set("Referer", "https://expo.yoguide.africa/my/onboarding?step=5")
	req = requestWithSession(req, domain.RoleExhibitor, "expected-token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	if got := rec.Header().Get("Location"); got != "/my/onboarding?step=5" {
		t.Fatalf("Location = %q, want onboarding review", got)
	}
}

func TestCSRFMismatchRejectsExternalReturnURL(t *testing.T) {
	handler := csrfMW(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("CSRF mismatch reached protected handler")
	}))
	req := httptest.NewRequest(http.MethodPost, "https://expo.yoguide.africa/my/profile", nil)
	req.Header.Set("Referer", "https://example.com/fake")
	req = requestWithSession(req, domain.RoleExhibitor, "expected-token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Location"); got != "/my" {
		t.Fatalf("Location = %q, want safe exhibitor home", got)
	}
}
