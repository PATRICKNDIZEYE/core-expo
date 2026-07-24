// Package assistant provides the server-side OpenRouter client used by the
// public RITF guide. API credentials never cross this package boundary.
package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var ErrDisabled = errors.New("OpenRouter is not configured")

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Reply struct {
	Answer      string    `json:"answer"`
	Cards       []CardRef `json:"cards,omitempty"`
	Booth       string    `json:"booth,omitempty"`
	PlaceID     string    `json:"placeId,omitempty"`
	Suggestions []string  `json:"suggestions,omitempty"`
}

// CardRef is deliberately only a reference into the approved catalogue. The
// browser resolves it against its live directory and owns all visible card
// content (image, price, stand label and CTA), so the model cannot invent it.
type CardRef struct {
	Booth   string `json:"booth"`
	Product string `json:"product,omitempty"`
}

type Client struct {
	APIKey  string
	Model   string
	BaseURL string
	SiteURL string
	HTTP    *http.Client
}

func New(key, model, baseURL, siteURL string) *Client {
	return &Client{
		APIKey: strings.TrimSpace(key), Model: strings.TrimSpace(model),
		BaseURL: strings.TrimRight(baseURL, "/"), SiteURL: siteURL,
		HTTP: &http.Client{Timeout: 16 * time.Second},
	}
}

func (c *Client) Enabled() bool { return c != nil && c.APIKey != "" }

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []Message      `json:"messages"`
	Temperature    float64        `json:"temperature"`
	MaxTokens      int            `json:"max_tokens"`
	ResponseFormat map[string]any `json:"response_format"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *Client) Complete(ctx context.Context, system string, messages []Message) (Reply, error) {
	if !c.Enabled() {
		return Reply{}, ErrDisabled
	}
	all := make([]Message, 0, len(messages)+1)
	all = append(all, Message{Role: "system", Content: system})
	all = append(all, messages...)
	body, err := json.Marshal(chatRequest{
		Model: c.Model, Messages: all, Temperature: 0.2, MaxTokens: 420,
		ResponseFormat: map[string]any{"type": "json_object"},
	})
	if err != nil {
		return Reply{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Reply{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", c.SiteURL)
	req.Header.Set("X-OpenRouter-Title", "RITF Expo Assistant")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Reply{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 128<<10))
	if err != nil {
		return Reply{}, err
	}
	var decoded chatResponse
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return Reply{}, fmt.Errorf("decode OpenRouter response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := http.StatusText(resp.StatusCode)
		if decoded.Error != nil && decoded.Error.Message != "" {
			msg = decoded.Error.Message
		}
		return Reply{}, fmt.Errorf("OpenRouter %d: %s", resp.StatusCode, msg)
	}
	if len(decoded.Choices) == 0 {
		return Reply{}, errors.New("OpenRouter returned no choices")
	}
	content := strings.TrimSpace(decoded.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)
	var out Reply
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		// A provider may ignore JSON mode. Preserve its useful text rather than
		// failing the visitor, while still treating it strictly as plain text.
		out.Answer = content
	}
	out.Answer = strings.TrimSpace(out.Answer)
	if out.Answer == "" {
		return Reply{}, errors.New("OpenRouter returned an empty answer")
	}
	return out, nil
}
