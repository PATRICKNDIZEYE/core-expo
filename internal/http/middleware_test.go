package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecureHeadersAllowOnlyRegistrationPDFInSameOriginFrame(t *testing.T) {
	handler := secureHeadersMW(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, tt := range []struct {
		path string
		want string
	}{
		{path: "/register", want: "DENY"},
		{path: "/static/docs/letter-to-exhibitor-free-trial.pdf", want: "SAMEORIGIN"},
		{path: "/static/docs/another.pdf", want: "DENY"},
	} {
		req := httptest.NewRequest(http.MethodGet, tt.path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if got := rec.Header().Get("X-Frame-Options"); got != tt.want {
			t.Errorf("%s X-Frame-Options = %q, want %q", tt.path, got, tt.want)
		}
	}
}
