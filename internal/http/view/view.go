// Package view is the shared data envelope every template receives.
// Handlers build a *Data and pass it to Server.Render — this guarantees
// every page has consistent access to the current user, CSRF token, flash,
// and other cross-cutting values.
package view

import (
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// Crumb is one segment of the top-bar breadcrumb.
type Crumb struct {
	Label string
	URL   string // empty = final segment (no link)
}

// Option is one entry for the searchable combobox partial. Handlers build
// []Option so the partial stays agnostic of domain types.
type Option struct {
	Value string
	Label string
}

type Data struct {
	Title         string
	Flash         string
	CSRF          string
	User          *domain.Session   // nil when anonymous
	Expo          *domain.Expo      // current fair; nil only on expo-agnostic pages (chooser, auth)
	Expos         []domain.Expo     // all fairs; filled for the app shell (drives the sidebar switcher)
	Base          string            // public URL prefix for the current expo ("/ritf"), "" when Expo is nil
	Layout        string            // "" for public base, "app" for sidebar shell
	Path          string            // current request path (drives sidebar active state)
	Lang          string            // resolved UI language: "rw" (default), "fr", "en"
	LangURL       map[string]string // current URL with ?lang= swapped, per language (preserves other query params)
	Consent       string            // "" until the visitor answers the cookie banner ("all"/"essential")
	Impersonating bool              // an admin is currently viewing the exhibitor account
	Crumbs        []Crumb           // optional topbar breadcrumbs
	Page          any               // page-specific payload; templates access it via `.Page`
}

func New(title string, page any) *Data {
	return &Data{Title: title, Page: page}
}
