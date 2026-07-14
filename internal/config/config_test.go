package config

import (
	"os"
	"testing"
)

func TestLoad_RequiresDatabaseURL(t *testing.T) {
	// Isolate env for this test.
	saved := os.Getenv("DATABASE_URL")
	_ = os.Unsetenv("DATABASE_URL")
	defer os.Setenv("DATABASE_URL", saved)

	if _, err := Load(); err == nil {
		t.Fatalf("Load without DATABASE_URL should error")
	}
}

func TestLoad_DevDefaults(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://user:pw@localhost:5432/x?sslmode=disable")
	os.Setenv("ENV", "dev")
	os.Setenv("UPLOAD_DIR", t.TempDir())
	defer os.Unsetenv("DATABASE_URL")
	defer os.Unsetenv("ENV")
	defer os.Unsetenv("UPLOAD_DIR")
	// Empty SESSION_KEY is allowed in dev.
	_ = os.Unsetenv("SESSION_KEY")

	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !c.IsDev() {
		t.Fatalf("expected IsDev in dev env")
	}
	if len(c.SessionKey) < 32 {
		t.Fatalf("expected fallback SessionKey ≥ 32 bytes, got %d", len(c.SessionKey))
	}
}

func TestLoad_ProdRequiresSessionKey(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://x")
	os.Setenv("ENV", "prod")
	os.Setenv("UPLOAD_DIR", t.TempDir())
	defer os.Unsetenv("DATABASE_URL")
	defer os.Unsetenv("ENV")
	defer os.Unsetenv("UPLOAD_DIR")
	_ = os.Unsetenv("SESSION_KEY")

	if _, err := Load(); err == nil {
		t.Fatalf("Load without SESSION_KEY in prod should error")
	}
}

func TestLoad_SessionKeyMinLength(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://x")
	os.Setenv("ENV", "prod")
	os.Setenv("UPLOAD_DIR", t.TempDir())
	os.Setenv("SESSION_KEY", "too-short")
	defer os.Unsetenv("DATABASE_URL")
	defer os.Unsetenv("ENV")
	defer os.Unsetenv("UPLOAD_DIR")
	defer os.Unsetenv("SESSION_KEY")

	if _, err := Load(); err == nil {
		t.Fatalf("expected error for short SESSION_KEY")
	}
}
