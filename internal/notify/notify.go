// Package notify delivers one-time verification codes to exhibitors over
// email (SMTP) or WhatsApp (Meta Cloud API). When a channel is not configured
// the code is logged instead, so local development never blocks on delivery.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/mail"
	"net/smtp"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/config"
)

const (
	ChannelEmail    = "email"
	ChannelWhatsApp = "whatsapp"
)

type Sender struct {
	Cfg config.Config
	Log *slog.Logger
}

func New(cfg config.Config, log *slog.Logger) *Sender {
	return &Sender{Cfg: cfg, Log: log}
}

// SendOTP delivers the code over the requested channel, falling back to the
// server log when that channel isn't configured.
func (s *Sender) SendOTP(ctx context.Context, channel, destination, code string) error {
	switch channel {
	case ChannelWhatsApp:
		if s.Cfg.WhatsAppToken != "" && s.Cfg.WhatsAppPhoneID != "" {
			return s.sendWhatsApp(ctx, destination, code)
		}
	case ChannelEmail:
		if s.Cfg.SMTPHost != "" {
			return s.sendEmail(destination, code)
		}
	}
	s.Log.Info("OTP delivery not configured — code logged for manual use",
		"channel", channel, "destination", destination, "code", code)
	return nil
}

func (s *Sender) sendEmail(to, code string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: yoExpoGuide — your verification code\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n"+
		"Your yoExpoGuide verification code is: %s\r\n\r\nIt expires in 10 minutes. If you did not request this, ignore this email.\r\n",
		s.Cfg.SMTPFrom, to, code)
	addr := s.Cfg.SMTPHost + ":" + s.Cfg.SMTPPort
	var auth smtp.Auth
	if s.Cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", s.Cfg.SMTPUser, s.Cfg.SMTPPass, s.Cfg.SMTPHost)
	}
	// The envelope sender must be a bare address; SMTPFrom may carry a display name.
	envFrom := s.Cfg.SMTPFrom
	if a, err := mail.ParseAddress(s.Cfg.SMTPFrom); err == nil {
		envFrom = a.Address
	}
	return smtp.SendMail(addr, auth, envFrom, []string{to}, []byte(msg))
}

func (s *Sender) sendWhatsApp(ctx context.Context, to, code string) error {
	body, _ := json.Marshal(map[string]any{
		"messaging_product": "whatsapp",
		"to":                to,
		"type":              "text",
		"text": map[string]any{
			"body": "yoExpoGuide — your verification code is " + code + ". It expires in 10 minutes.",
		},
	})
	url := "https://graph.facebook.com/v19.0/" + s.Cfg.WhatsAppPhoneID + "/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.Cfg.WhatsAppToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("whatsapp api %d: %s", resp.StatusCode, b)
	}
	return nil
}
