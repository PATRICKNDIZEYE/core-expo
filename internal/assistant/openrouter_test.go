package assistant

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCompleteUsesServerSideCredentialsAndParsesStructuredReply(t *testing.T) {
	var got chatRequest
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if gotAuth := r.Header.Get("Authorization"); gotAuth != "Bearer secret-key" {
			t.Fatalf("Authorization = %q", gotAuth)
		}
		if gotReferer := r.Header.Get("HTTP-Referer"); gotReferer != "https://ritf.test" {
			t.Fatalf("HTTP-Referer = %q", gotReferer)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(
				`{"choices":[{"message":{"content":"{\"answer\":\"Here are the best juice matches.\",\"cards\":[{\"booth\":\"G17\",\"product\":\"Orange Juice\"}],\"booth\":\"G17\",\"suggestions\":[\"Show me dairy products\"]}"}}]}`,
			)),
		}, nil
	})

	client := New("secret-key", "google/test-model", "https://openrouter.test", "https://ritf.test")
	client.HTTP = &http.Client{Transport: transport}
	reply, err := client.Complete(context.Background(), "system grounding", []Message{{Role: "user", Content: "Where is Inyange?"}})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if reply.Answer != "Here are the best juice matches." || reply.Booth != "G17" || len(reply.Cards) != 1 || reply.Cards[0].Product != "Orange Juice" || len(reply.Suggestions) != 1 {
		t.Fatalf("reply = %#v", reply)
	}
	if got.Model != "google/test-model" || len(got.Messages) != 2 || got.Messages[0].Role != "system" {
		t.Fatalf("request = %#v", got)
	}
}

func TestCompleteDisabledWithoutKey(t *testing.T) {
	client := New("", "google/test-model", "https://example.invalid", "")
	if _, err := client.Complete(context.Background(), "system", nil); err != ErrDisabled {
		t.Fatalf("error = %v, want ErrDisabled", err)
	}
}
