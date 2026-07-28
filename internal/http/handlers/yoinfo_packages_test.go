package handlers

import (
	"strings"
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/payments"
)

func TestKTPackagePostsLinkToCarriedRegistrationChoice(t *testing.T) {
	posts := ktPackagePosts("https://expo.example", "rw")
	if got, want := len(posts), len(payments.RITFPackages)-1; got != want {
		t.Fatalf("ktPackagePosts returned %d posts, want %d", got, want)
	}
	for _, post := range posts {
		if post.CTAType != "register" || !post.Promoted {
			t.Fatalf("%s CTA/promoted = %q/%v, want register/true", post.ID, post.CTAType, post.Promoted)
		}
		code := strings.TrimPrefix(post.ID, "kt-package-")
		want := "https://expo.example/register?expo=ritf&package=" + code + "&lang=rw"
		if post.ContactURL != want {
			t.Fatalf("%s registration URL = %q, want %q", post.ID, post.ContactURL, want)
		}
		if post.ImageURL == nil || *post.ImageURL == "" {
			t.Fatalf("%s is missing its package artwork", post.ID)
		}
		if !strings.HasSuffix(*post.ImageURL, "/static/img/kt-exhibit-beyond.jpeg") {
			t.Fatalf("%s artwork = %q, want the supplied KT campaign banner", post.ID, *post.ImageURL)
		}
		if post.Presentation != "kt_package" {
			t.Fatalf("%s presentation = %q, want kt_package", post.ID, post.Presentation)
		}
	}
}

func TestRegistrationPackageRejectsUnknownCodes(t *testing.T) {
	if got := registrationPackage("gold"); got != "gold" {
		t.Fatalf("registrationPackage(gold) = %q", got)
	}
	if got := registrationPackage("made-up"); got != "starter" {
		t.Fatalf("registrationPackage(made-up) = %q, want starter", got)
	}
}
