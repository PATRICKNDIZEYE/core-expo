package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedirectEdupotoToInyangeCard(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "https://expo.yoguide.africa/edupoto?source=printed-qr", nil)
	rec := httptest.NewRecorder()

	redirectEdupotoToInyangeCard(rec, req)

	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMovedPermanently)
	}
	if got, want := rec.Header().Get("Location"), "/inyange-industries?source=printed-qr"; got != want {
		t.Fatalf("Location = %q, want %q", got, want)
	}
}
