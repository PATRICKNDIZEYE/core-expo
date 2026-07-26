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

func TestStartCardCreatesAndPaysServerPricedSession(t *testing.T) {
	client := New("https://xentripay.test", "server-only-key", slog.New(slog.NewTextHandler(io.Discard, nil)))
	var calls int
	client.HTTP = &http.Client{Transport: validationRoundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("X-XENTRIPAY-KEY") != "server-only-key" {
			t.Fatal("merchant key was not sent from the server client")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["customerRef"] != "RITF-TEST-1" || body["pmethod"] != "cc" {
			t.Fatalf("unexpected checkout body: %#v", body)
		}
		switch calls {
		case 1:
			if r.URL.Path != "/api/checkout/sessions" || body["amount"] != float64(50000) {
				t.Fatalf("create session request: %s %#v", r.URL.Path, body)
			}
			return jsonResponse(http.StatusCreated, `{"id":"cs_test_123","checkoutUrl":"https://xentripay.test/checkout/cs_test_123","status":"CREATED"}`), nil
		case 2:
			if r.URL.Path != "/api/checkout/sessions/cs_test_123/pay" {
				t.Fatalf("pay session path = %q", r.URL.Path)
			}
			if _, present := body["amount"]; present {
				t.Fatal("pay request must use the amount fixed during session creation")
			}
			return jsonResponse(http.StatusOK, `{"status":"PENDING","gatewayUrl":"https://cards.test/pay/abc","paymentMethod":"cc"}`), nil
		default:
			t.Fatalf("unexpected call %d", calls)
			return nil, nil
		}
	})}

	out, err := client.Start(context.Background(), InitiateReq{
		Email: "payer@example.com", CName: "Test Exhibitor", Amount: 50000,
		CNumber: "0788123456", MSISDN: "250788123456", Currency: "RWF",
		PMethod: "cc", CustomerRef: "RITF-TEST-1", Details: "YoExpoGuide Visibility Starter",
		RetURL: "https://expo.example/my/pay/return",
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || out.TID != "cs_test_123" || out.URL != "https://cards.test/pay/abc" || out.RefID != "" {
		t.Fatalf("card start result = %#v after %d calls", out, calls)
	}
}

func TestStartMobileMoneyUsesDirectCollection(t *testing.T) {
	client := New("https://xentripay.test", "server-only-key", slog.New(slog.NewTextHandler(io.Discard, nil)))
	client.HTTP = &http.Client{Transport: validationRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/collections/initiate" {
			t.Fatalf("Mobile Money request = %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["pmethod"] != "momo" || body["amount"] != float64(50000) || body["customerRef"] != "RITF-MOMO-1" {
			t.Fatalf("unexpected Mobile Money body: %#v", body)
		}
		return jsonResponse(http.StatusOK, `{"success":1,"refid":"MOMO-REF-1","tid":"MOMO-TID-1"}`), nil
	})}

	out, err := client.Start(context.Background(), InitiateReq{
		Email: "payer@example.com", CName: "Test Exhibitor", Amount: 50000,
		CNumber: "0788123456", MSISDN: "250788123456", Currency: "RWF",
		PMethod: "momo", CustomerRef: "RITF-MOMO-1", Details: "YoExpoGuide Visibility Starter",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.RefID != "MOMO-REF-1" || out.TID != "MOMO-TID-1" || out.URL != "" {
		t.Fatalf("Mobile Money start result = %#v", out)
	}
}

func TestPaymentStatusUsesCheckoutSession(t *testing.T) {
	client := New("https://xentripay.test", "key", slog.New(slog.NewTextHandler(io.Discard, nil)))
	client.HTTP = &http.Client{Transport: validationRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/api/checkout/sessions/status/cs_test_123" {
			t.Fatalf("status path = %q", r.URL.Path)
		}
		return jsonResponse(http.StatusOK, `{"refid":"REF-CARD-1","status":"SUCCESSFUL","customerRef":"RITF-TEST-1"}`), nil
	})}
	out, err := client.PaymentStatus(context.Background(), "", "cs_test_123")
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != StatusSuccess || out.RID != "REF-CARD-1" || out.CustomerRef != "RITF-TEST-1" {
		t.Fatalf("checkout status = %#v", out)
	}
}

func TestStartCardRejectsInsecureGatewayURL(t *testing.T) {
	client := New("https://xentripay.test", "key", slog.New(slog.NewTextHandler(io.Discard, nil)))
	var calls int
	client.HTTP = &http.Client{Transport: validationRoundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return jsonResponse(http.StatusCreated, `{"id":"cs_test_123"}`), nil
		}
		return jsonResponse(http.StatusOK, `{"status":"PENDING","gatewayUrl":"javascript:alert(1)"}`), nil
	})}
	_, err := client.Start(context.Background(), InitiateReq{PMethod: "cc", RetURL: "https://expo.example/return"})
	if err == nil || !strings.Contains(err.Error(), "secure card page") {
		t.Fatalf("Start() error = %v", err)
	}
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
