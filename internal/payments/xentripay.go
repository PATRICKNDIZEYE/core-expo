// Package payments integrates the XentriPay gateway: MoMo and card
// collections for the exhibitor registration fee. The client is disabled
// (Enabled() == false) when no API key is configured, so the rest of the app
// can keep working in dev without credentials.
package payments

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrDisabled is returned when no XENTRIPAY_API_KEY is configured.
var ErrDisabled = errors.New("payments are not configured")

// Collection statuses as returned by the gateway.
const (
	StatusPending = "PENDING"
	StatusSuccess = "SUCCESS"
	StatusFailed  = "FAILED"
)

type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
	Log     *slog.Logger
}

func New(baseURL, apiKey string, log *slog.Logger) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
		Log:     log,
	}
}

func (c *Client) Enabled() bool { return c != nil && c.APIKey != "" }

// InitiateReq mirrors POST /api/collections/initiate. For RWF the amount
// must be a whole number; cnumber is the 10-digit local phone and msisdn the
// 12-digit international form. redirecturl/returl are only used for cards.
type InitiateReq struct {
	Email           string `json:"email"`
	CName           string `json:"cname"`
	Amount          int64  `json:"amount"`
	CNumber         string `json:"cnumber"`
	MSISDN          string `json:"msisdn"`
	Currency        string `json:"currency"`
	PMethod         string `json:"pmethod"` // "momo" | "cc"
	CustomerRef     string `json:"customerRef,omitempty"`
	ChargesIncluded bool   `json:"chargesIncluded"`
	RedirectURL     string `json:"redirecturl,omitempty"`
	RetURL          string `json:"returl,omitempty"`
}

type InitiateResp struct {
	Reply   string `json:"reply"`
	URL     string `json:"url"` // card: gateway payment page
	Success int    `json:"success"`
	TID     string `json:"tid"`
	RefID   string `json:"refid"`
	RetCode int    `json:"retcode"`
	// Validation error payloads use these fields instead.
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func (c *Client) Initiate(ctx context.Context, req InitiateReq) (InitiateResp, error) {
	var out InitiateResp
	if !c.Enabled() {
		return out, ErrDisabled
	}
	body, err := json.Marshal(req)
	if err != nil {
		return out, err
	}
	if err := c.do(ctx, http.MethodPost, "/api/collections/initiate", body, &out); err != nil {
		return out, err
	}
	if out.Success != 1 {
		msg := out.Message
		if msg == "" {
			msg = out.Reply
		}
		if msg == "" {
			msg = "initiation failed"
		}
		return out, fmt.Errorf("xentripay: %s", msg)
	}
	return out, nil
}

type StatusResp struct {
	CustomerRef string `json:"customerRef"`
	RID         string `json:"rid"`
	Status      string `json:"status"` // PENDING | SUCCESS | FAILED
	UpdatedAt   string `json:"updatedAt"`
}

func (c *Client) CollectionStatus(ctx context.Context, refid string) (StatusResp, error) {
	var out StatusResp
	if !c.Enabled() {
		return out, ErrDisabled
	}
	err := c.do(ctx, http.MethodGet, "/api/collections/status/"+url.PathEscape(refid), nil, &out)
	return out, err
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, out any) error {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, rd)
	if err != nil {
		return err
	}
	// XentriPay authenticates with a custom header, not Authorization: Bearer
	// (Bearer gets an empty 403 from their Spring gateway).
	req.Header.Set("X-XENTRIPAY-KEY", c.APIKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 400 {
		var e struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &e)
		if e.Message != "" {
			return fmt.Errorf("xentripay: %s", e.Message)
		}
		return fmt.Errorf("xentripay: HTTP %d", res.StatusCode)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("xentripay: HTTP %d: unexpected response body", res.StatusCode)
	}
	return nil
}
