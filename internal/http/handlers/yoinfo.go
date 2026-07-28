package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/i18n"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

// The yoInfo feed: exhibitor offers exposed as read-only JSON in the same
// Post shape the yoinfo platform serves (title/content/imageUrl/author/tags/
// links), so the guide app's reader — and later yoInfo itself — can consume
// deals published through /my/offers without any coupling to this codebase.

type yoInfoAuthor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type yoInfoTag struct {
	Tag struct {
		Name  string `json:"name"`
		Label string `json:"label"`
	} `json:"tag"`
}

type yoInfoLink struct {
	URL   string  `json:"url"`
	Title *string `json:"title"`
}

type yoInfoPost struct {
	ID         string       `json:"id"`
	Kind       string       `json:"kind"`
	CTAType    string       `json:"ctaType"`
	Title      *string      `json:"title"`
	Content    string       `json:"content"`
	Body       string       `json:"body,omitempty"`
	ImageURL   *string      `json:"imageUrl"`
	Author     yoInfoAuthor `json:"author"`
	Tags       []yoInfoTag  `json:"tags"`
	Links      []yoInfoLink `json:"links"`
	StandCode  string       `json:"standCode,omitempty"`
	ContactURL string       `json:"contactUrl,omitempty"`
	Badge      string       `json:"badge,omitempty"`
	Accent     string       `json:"accent,omitempty"`
	ValidUntil string       `json:"validUntil,omitempty"`
	SourceName string       `json:"sourceName,omitempty"`
	SourceURL  string       `json:"sourceUrl,omitempty"`
	// Presentation lets first-party readers give purpose-built campaign
	// artwork the correct composition without guessing from its URL.
	Presentation string    `json:"presentation,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	Promoted     bool      `json:"promoted,omitempty"`
}

// offerContactURL picks the best way for a visitor to reach an exhibitor who
// has no stand, preferring the channel most likely to get a reply. Only fields
// the exhibitor published on their own public profile are used — never the
// account email, which is a login credential rather than a contact address.
func offerContactURL(o domain.PublicOffer) string {
	if d := waDigits(o.WhatsApp); d != "" {
		return "https://wa.me/" + d
	}
	if d := waDigits(o.Phone); d != "" {
		return "tel:+" + d
	}
	if w := strings.TrimSpace(o.Website); w != "" {
		if !strings.HasPrefix(w, "http://") && !strings.HasPrefix(w, "https://") {
			w = "https://" + w
		}
		return w
	}
	return ""
}

func ktPackagePosts(base, lang string) []yoInfoPost {
	posts := make([]yoInfoPost, 0, len(payments.RITFPackages)-1)
	now := time.Now()
	for i, pkg := range payments.RITFPackages {
		if pkg.Code == "starter" {
			continue
		}
		copy := pkg.Details[lang]
		if copy.Summary == "" {
			copy = pkg.Details["en"]
		}
		content := fmt.Sprintf("RWF %s · %s", pkg.PriceFmt, copy.Summary)
		body := copy.Summary
		if copy.Foundation != "" {
			body += "\n\n" + copy.Foundation
		}
		if len(copy.Includes) > 0 {
			body += "\n\n• " + strings.Join(copy.Includes, "\n• ")
		}
		title := pkg.Name
		imageURL := base + "/static/img/kt-exhibit-beyond.jpeg"
		registerURL := fmt.Sprintf("%s/register?expo=ritf&package=%s&lang=%s", base, pkg.Code, lang)
		p := yoInfoPost{
			ID:           "kt-package-" + pkg.Code,
			Kind:         "deal",
			CTAType:      "register",
			Title:        &title,
			Content:      content,
			Body:         body,
			ImageURL:     &imageURL,
			Author:       yoInfoAuthor{ID: "kigali-today", Name: "Kigali Today · YoExpoGuide"},
			Tags:         []yoInfoTag{{}},
			Links:        []yoInfoLink{},
			ContactURL:   registerURL,
			Badge:        "RITF 2026",
			Accent:       "gold",
			Presentation: "kt_package",
			CreatedAt:    now.Add(-time.Duration(i) * time.Minute),
			Promoted:     true,
		}
		p.Tags[0].Tag.Name = "deal"
		p.Tags[0].Tag.Label = "KT Package"
		posts = append(posts, p)
	}
	return posts
}

// YoInfoPosts is GET /api/yoinfo/posts?expo=ritf — public, CORS-open.
func (d *Deps) YoInfoPosts(w http.ResponseWriter, r *http.Request) {
	expoID := r.URL.Query().Get("expo")
	if expoID == "" {
		expoID = "ritf"
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !d.knownExpo(r.Context(), expoID) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "unknown expo"})
		return
	}
	offers, err := d.DB.Exhibitors.ListPublishedOffers(r.Context(), expoID, 50)
	if err != nil {
		d.Log.Error("yoinfo feed", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "server error"})
		return
	}
	news, err := d.DB.Program.ListPublishedYoInfoNews(r.Context(), expoID)
	if err != nil {
		d.Log.Error("yoinfo news feed", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "server error"})
		return
	}
	promoted, err := d.DB.DealBoosts.WidgetOfferIDs(r.Context(), expoID)
	if err != nil {
		// Promotion metadata must never take the public feed down. The widget
		// falls back to its fair organic rotation until the query recovers.
		d.Log.Error("yoinfo widget placements", "err", err)
		promoted = map[int]bool{}
	}
	base := publicBaseURL(r)
	lang := i18n.Resolve(r)
	abs := func(u string) *string {
		if u == "" {
			return nil
		}
		if strings.HasPrefix(u, "/") {
			u = base + u
		}
		return &u
	}
	dealLabel := "Deal"
	posts := make([]yoInfoPost, 0, len(offers)+len(news))
	for _, o := range offers {
		title := o.Body
		content := o.Details
		if content == "" {
			content = o.Body
		}
		// Only promise a stand when there is one. Exhibitors listed without a
		// booth still publish deals; the reader offers a way to reach them
		// instead, and nothing at all when they left no public channel.
		ctaType, contactURL := "stand", ""
		if o.BoothCode == "" {
			if contactURL = offerContactURL(o); contactURL != "" {
				ctaType = "contact"
			} else {
				ctaType = "none"
			}
		}
		p := yoInfoPost{
			ID:         "offer-" + expoID + "-" + strconv.Itoa(o.ID),
			Kind:       "deal",
			CTAType:    ctaType,
			ContactURL: contactURL,
			Title:      &title,
			Content:    content,
			Body:       content,
			ImageURL:   abs(o.ImageURL),
			Author:     yoInfoAuthor{ID: o.ExhibitorID.String(), Name: o.Exhibitor},
			Tags:       []yoInfoTag{{}},
			Links:      []yoInfoLink{},
			StandCode:  o.BoothCode,
			Badge:      o.Badge,
			Accent:     o.Accent,
			CreatedAt:  o.CreatedAt,
			Promoted:   promoted[o.ID],
		}
		if o.ValidUntil != nil {
			p.ValidUntil = o.ValidUntil.Format("2006-01-02")
		}
		p.Tags[0].Tag.Name = "deal"
		p.Tags[0].Tag.Label = dealLabel
		if o.Slug != "" {
			standTitle := o.Exhibitor + " — stand page"
			p.Links = append(p.Links, yoInfoLink{URL: base + "/" + expoID + "/e/" + o.Slug, Title: &standTitle})
		}
		posts = append(posts, p)
	}
	for _, n := range news {
		if expoID == "ritf" {
			editorial := strings.ToLower(n.Tag + " " + n.Title + " " + n.Summary)
			if strings.Contains(editorial, "agritech") || strings.Contains(editorial, "agri-tech") || strings.Contains(editorial, "agriculture") {
				continue
			}
		}
		title := n.Title
		ctaType := "read"
		if n.SourceURL != "" {
			ctaType = "external"
		}
		p := yoInfoPost{
			ID:         "news-" + n.ID.String(),
			Kind:       "news",
			CTAType:    ctaType,
			Title:      &title,
			Content:    n.Summary,
			Body:       n.Body,
			ImageURL:   abs(n.ImageURL),
			Author:     yoInfoAuthor{ID: "editorial", Name: n.SourceName},
			Tags:       []yoInfoTag{{}},
			Links:      []yoInfoLink{},
			SourceName: n.SourceName,
			SourceURL:  n.SourceURL,
			CreatedAt:  n.PublishedAt,
		}
		p.Tags[0].Tag.Name = "news"
		p.Tags[0].Tag.Label = n.Tag
		if n.SourceURL != "" {
			sourceTitle := "Read the original story"
			p.Links = append(p.Links, yoInfoLink{URL: n.SourceURL, Title: &sourceTitle})
		}
		posts = append(posts, p)
	}
	sort.SliceStable(posts, func(i, j int) bool { return posts[i].CreatedAt.After(posts[j].CreatedAt) })
	if expoID == "ritf" {
		posts = append(ktPackagePosts(base, lang), posts...)
	}
	w.Header().Set("Cache-Control", "public, max-age=120")
	_ = json.NewEncoder(w).Encode(posts)
}
