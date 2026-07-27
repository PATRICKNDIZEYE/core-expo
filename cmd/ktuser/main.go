// Command ktuser creates or rotates the deliberately restricted Kigali Today
// media-operations account without running the full application seed.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/mail"
	"os"
	"strings"
	"unicode"

	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/config"
	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

func validOperatorPassword(password string) bool {
	if len([]rune(password)) < 12 {
		return false
	}
	var letter, digit bool
	for _, r := range password {
		letter = letter || unicode.IsLetter(r)
		digit = digit || unicode.IsDigit(r)
	}
	return letter && digit
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	email := strings.ToLower(strings.TrimSpace(os.Getenv("KT_EMAIL")))
	password := os.Getenv("KT_PASSWORD")
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		log.Error("KT_EMAIL must be a valid plain email address")
		os.Exit(2)
	}
	if !validOperatorPassword(password) {
		log.Error("KT_PASSWORD must have at least 12 characters, a letter and a number")
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(2)
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(2)
	}
	defer pool.Close()
	users := db.NewUserRepo(pool)
	hash, err := auth.HashPassword(password)
	if err != nil {
		log.Error("password", "err", err)
		os.Exit(2)
	}
	u, err := users.ByEmail(ctx, email)
	if err == nil {
		if u.Role != domain.RoleKT {
			log.Error("email already belongs to another account role", "role", u.Role)
			os.Exit(2)
		}
		if err := users.UpdatePassword(ctx, u.ID, hash); err != nil {
			log.Error("rotate password", "err", err)
			os.Exit(2)
		}
		_ = users.MarkVerified(ctx, u.ID)
		log.Info("Kigali Today operator password updated", "email", email)
		return
	}
	if !errors.Is(err, db.ErrNotFound) {
		log.Error("find operator", "err", err)
		os.Exit(2)
	}
	u, err = users.Create(ctx, email, hash, domain.RoleKT, "Kigali Today Media Desk", "", "RW")
	if err != nil {
		log.Error("create operator", "err", err)
		os.Exit(2)
	}
	if err := users.MarkVerified(ctx, u.ID); err != nil {
		log.Error("verify operator", "err", err)
		os.Exit(2)
	}
	log.Info("Kigali Today operator created", "email", email)
}
