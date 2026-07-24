// Package config loads runtime configuration from environment variables.
// A .env file next to the binary is loaded if present (dev convenience only).
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	SessionKey  []byte // raw bytes derived from base64/plain env value
	UploadDir   string
	UploadMaxMB int
	Env         string // "dev" | "prod"

	// OTP delivery. When neither channel is configured the code is written to
	// the server log so signups still work in dev.
	SMTPHost        string
	SMTPPort        string
	SMTPUser        string
	SMTPPass        string
	SMTPFrom        string
	WhatsAppToken   string // Meta WhatsApp Cloud API bearer token
	WhatsAppPhoneID string // Cloud API phone-number ID (the sender)

	// XentriPay gateway. Payments stay disabled while the key is empty.
	XentriPayKey     string
	XentriPayBaseURL string

	// OpenRouter powers the public Expo Assistant through a server-side proxy.
	// The key is never sent to the visitor guide. Empty key = deterministic
	// on-device assistant only.
	OpenRouterKey     string
	OpenRouterModel   string
	OpenRouterBaseURL string
	OpenRouterSiteURL string
}

func (c Config) IsDev() bool { return c.Env == "dev" || c.Env == "" }

// Load reads .env (best-effort) and returns a validated Config.
func Load() (Config, error) {
	loadDotEnv(".env")

	c := Config{
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		UploadDir:   getenv("UPLOAD_DIR", "./data/uploads"),
		UploadMaxMB: atoiOr(getenv("UPLOAD_MAX_MB", "6"), 6),
		Env:         getenv("ENV", "dev"),

		SMTPHost:        os.Getenv("SMTP_HOST"),
		SMTPPort:        getenv("SMTP_PORT", "587"),
		SMTPUser:        os.Getenv("SMTP_USER"),
		SMTPPass:        os.Getenv("SMTP_PASS"),
		SMTPFrom:        getenv("SMTP_FROM", "yoExpoGuide <no-reply@edupoto.com>"),
		WhatsAppToken:   os.Getenv("WHATSAPP_TOKEN"),
		WhatsAppPhoneID: os.Getenv("WHATSAPP_PHONE_ID"),

		XentriPayKey:     os.Getenv("XENTRIPAY_API_KEY"),
		XentriPayBaseURL: getenv("XENTRIPAY_BASE_URL", "https://xentripay.com"),

		OpenRouterKey:     os.Getenv("OPENROUTER_API_KEY"),
		OpenRouterModel:   getenv("OPENROUTER_MODEL", "google/gemini-3.5-flash-lite"),
		OpenRouterBaseURL: getenv("OPENROUTER_BASE_URL", "https://openrouter.ai/api/v1"),
		OpenRouterSiteURL: getenv("OPENROUTER_SITE_URL", "https://ritf.yoguide.africa"),
	}

	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}

	skRaw := getenv("SESSION_KEY", "")
	if skRaw == "" {
		if c.IsDev() {
			// Deterministic dev key: 32 bytes derived from a well-known string.
			// Never use this in production.
			c.SessionKey = []byte("dev-session-key-not-for-production!!")[:32]
		} else {
			return c, errors.New("SESSION_KEY is required in non-dev environments")
		}
	} else {
		c.SessionKey = []byte(skRaw)
		if len(c.SessionKey) < 32 {
			return c, fmt.Errorf("SESSION_KEY must be >= 32 bytes (got %d)", len(c.SessionKey))
		}
	}

	if err := os.MkdirAll(c.UploadDir, 0o755); err != nil {
		return c, fmt.Errorf("create upload dir: %w", err)
	}
	return c, nil
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func atoiOr(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.IndexByte(line, '=')
		if i <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		val = strings.Trim(val, `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}
