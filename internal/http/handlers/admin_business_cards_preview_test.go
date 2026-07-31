package handlers

import (
	"bytes"
	"os"
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/db"
)

func TestBuildBusinessCardsPDF(t *testing.T) {
	b, err := buildBusinessCardsPDF([]db.BusinessCard{{Number: 50001, MerchantCode: "50123456", MerchantName: "Kigali Coffee Company"}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatal("generated output is not a PDF")
	}
	if len(b) < 100_000 {
		t.Fatalf("generated PDF unexpectedly small: %d bytes", len(b))
	}
	if path := os.Getenv("TABLE_TENT_PREVIEW"); path != "" {
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
