package handlers

import (
	"bytes"
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/db"
)

func TestBuildBusinessCardsPDF(t *testing.T) {
	b, err := buildBusinessCardsPDF([]db.BusinessCard{{Number: 50001, MerchantCode: "12345678", MerchantName: "Kigali Coffee Company"}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatal("generated output is not a PDF")
	}
	if len(b) < 100_000 {
		t.Fatalf("generated PDF unexpectedly small: %d bytes", len(b))
	}
}
