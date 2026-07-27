package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedirectEdupotoToInyange(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "https://expo.yoguide.africa/edupoto?source=printed-qr", nil)
	rec := httptest.NewRecorder()

	redirectEdupotoToInyange(rec, req)

	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMovedPermanently)
	}
	if got, want := rec.Header().Get("Location"), "/ritf/stands/G17?source=printed-qr"; got != want {
		t.Fatalf("Location = %q, want %q", got, want)
	}
}
