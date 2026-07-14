package auth

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	pw := "correct-horse-8"
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if err := VerifyPassword(pw, hash); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := VerifyPassword("wrong-pw-8", hash); err == nil {
		t.Fatalf("verify should have failed for wrong password")
	}
}

func TestHashPasswordEmptyRejected(t *testing.T) {
	if _, err := HashPassword(""); err == nil {
		t.Fatalf("expected error for empty password")
	}
}

func TestVerifyPassword_InvalidFormat(t *testing.T) {
	cases := []string{
		"",
		"plaintext",
		"$argon2i$v=19$m=65536,t=2,p=2$abc$def",
		"$argon2id$v=19$missing$parts",
	}
	for _, c := range cases {
		if err := VerifyPassword("pw12345678", c); err == nil {
			t.Errorf("VerifyPassword(%q) expected error", c)
		}
	}
}

func TestHashProducesDifferentSalts(t *testing.T) {
	h1, err := HashPassword("same-input-8")
	if err != nil {
		t.Fatal(err)
	}
	h2, err := HashPassword("same-input-8")
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Fatalf("two hashes of the same input should differ due to random salt")
	}
}
