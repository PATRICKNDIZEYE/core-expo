package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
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
	Title      *string      `json:"title"`
	Content    string       `json:"content"`
	ImageURL   *string      `json:"imageUrl"`
	Author     yoInfoAuthor `json:"author"`
	Tags       []yoInfoTag  `json:"tags"`
	Links      []yoInfoLink `json:"links"`
	StandCode  string       `json:"standCode,omitempty"`
	Badge      string       `json:"badge,omitempty"`
	Accent     string       `json:"accent,omitempty"`
	ValidUntil string       `json:"validUntil,omitempty"`
	CreatedAt  time.Time    `json:"createdAt"`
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
	base := publicBaseURL(r)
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
	posts := make([]yoInfoPost, 0, len(offers))
	for _, o := range offers {
		title := o.Body
		content := o.Details
		if content == "" {
			content = o.Body
		}
		p := yoInfoPost{
			ID:        "offer-" + expoID + "-" + strconv.Itoa(o.ID),
			Title:     &title,
			Content:   content,
			ImageURL:  abs(o.ImageURL),
			Author:    yoInfoAuthor{ID: o.ExhibitorID.String(), Name: o.Exhibitor},
			Tags:      []yoInfoTag{{}},
			Links:     []yoInfoLink{},
			StandCode: o.BoothCode,
			Badge:     o.Badge,
			Accent:    o.Accent,
			CreatedAt: o.CreatedAt,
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
	w.Header().Set("Cache-Control", "public, max-age=120")
	_ = json.NewEncoder(w).Encode(posts)
}
