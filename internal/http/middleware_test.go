package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecureHeadersDenyFraming(t *testing.T) {
	handler := secureHeadersMW(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, path := range []string{"/register", "/static/docs/letter-to-exhibitor-free-trial.pdf"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("%s X-Frame-Options = %q, want DENY", path, got)
		}
	}
}
