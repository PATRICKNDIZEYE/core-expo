package payments

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

type validationRoundTrip func(*http.Request) (*http.Response, error)

func (fn validationRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}

func TestValidateRWMobileUsesMerchantKeyAndReturnsAccountName(t *testing.T) {
	var calls int
	client := New("https://xentripay.test", "merchant-test-key", slog.New(slog.NewTextHandler(io.Discard, nil)))
	client.HTTP = &http.Client{Transport: validationRoundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/api/payment-requests/validate-name" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("X-XENTRIPAY-KEY"); got != "merchant-test-key" {
			t.Fatalf("merchant key header = %q", got)
		}
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload["accountNumber"] != "0781234567" || payload["bankId"] != "63510" {
			t.Fatalf("payload = %#v", payload)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"registeredName":"  Aline UWASE  "}`)),
		}, nil
	})}

	name, err := client.ValidateRWMobile(context.Background(), "0781234567")
	if err != nil {
		t.Fatal(err)
	}
	if name != "Aline UWASE" {
		t.Fatalf("name = %q", name)
	}
	if calls != 1 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestValidationAccountNameSupportsNestedProviderShapes(t *testing.T) {
	for _, input := range []map[string]any{
		{"registeredName": "Patrick"},
		{"validatedAccountName": "Patrick"},
		{"data": map[string]any{"accountName": "Patrick"}},
		{"result": map[string]any{"customer_name": "Patrick"}},
		{"data": "Patrick"},
	} {
		if got := validationAccountName(input); got != "Patrick" {
			t.Fatalf("validationAccountName(%#v) = %q", input, got)
		}
	}
}
