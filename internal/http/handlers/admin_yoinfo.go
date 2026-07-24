package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type adminYoInfoData struct {
	Rows []domain.YoInfoNews
	Now  time.Time
}

func (d *Deps) AdminYoInfo(w http.ResponseWriter, r *http.Request) {
	rows, err := d.DB.Program.ListYoInfoNewsAdmin(r.Context(), d.Expo(r).ID)
	if err != nil {
		d.Log.Error("admin yoinfo news", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	d.RenderApp(w, r, "admin_yoinfo", "yoInfo news", adminYoInfoData{Rows: rows, Now: time.Now().In(kigaliTZ)})
}

func yoInfoNewsFromForm(r *http.Request) (domain.YoInfoNews, string) {
	n := domain.YoInfoNews{
		Title:       strings.TrimSpace(r.PostFormValue("title")),
		Summary:     strings.TrimSpace(r.PostFormValue("summary")),
		Body:        strings.TrimSpace(r.PostFormValue("body")),
		ImageURL:    strings.TrimSpace(r.PostFormValue("image_url")),
		Tag:         strings.TrimSpace(r.PostFormValue("tag")),
		SourceName:  strings.TrimSpace(r.PostFormValue("source_name")),
		SourceURL:   strings.TrimSpace(r.PostFormValue("source_url")),
		IsPublished: r.PostFormValue("is_published") != "",
	}
	if n.Tag == "" {
		n.Tag = "Expo News"
	}
	if n.Title == "" || n.Summary == "" || n.Body == "" {
		return n, "Title, summary and story are required."
	}
	if n.SourceURL != "" && !strings.HasPrefix(n.SourceURL, "https://") {
		return n, "Source link must begin with https://."
	}
	if raw := r.PostFormValue("published_at"); raw != "" {
		publishedAt, err := time.ParseInLocation("2006-01-02T15:04", raw, kigaliTZ)
		if err != nil {
			return n, "Choose a valid publication date."
		}
		n.PublishedAt = publishedAt
	} else {
		n.PublishedAt = time.Now().In(kigaliTZ)
	}
	return n, ""
}

func (d *Deps) AdminYoInfoCreate(w http.ResponseWriter, r *http.Request) {
	n, msg := yoInfoNewsFromForm(r)
	if msg != "" {
		d.RedirectFlash(w, r, "/admin/yoinfo", msg)
		return
	}
	if u, err := d.saveUpload(r, "yoinfo-news", "image"); err != nil {
		d.RedirectFlash(w, r, "/admin/yoinfo", "Image upload failed — use JPG, PNG or WebP.")
		return
	} else if u != "" {
		n.ImageURL = u
	}
	n.ExpoID = d.Expo(r).ID
	if sess := d.Session(r); sess != nil {
		n.CreatedBy = &sess.UserID
	}
	if err := d.DB.Program.CreateYoInfoNews(r.Context(), n); err != nil {
		d.Log.Error("create yoinfo news", "err", err)
		d.RedirectFlash(w, r, "/admin/yoinfo", "Could not publish the story — check that the source link is not already used.")
		return
	}
	d.RedirectFlash(w, r, "/admin/yoinfo", "News story saved.")
}

func (d *Deps) AdminYoInfoUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	n, msg := yoInfoNewsFromForm(r)
	if msg != "" {
		d.RedirectFlash(w, r, "/admin/yoinfo", msg)
		return
	}
	if u, err := d.saveUpload(r, "yoinfo-news", "image"); err != nil {
		d.RedirectFlash(w, r, "/admin/yoinfo", "Image upload failed — use JPG, PNG or WebP.")
		return
	} else if u != "" {
		n.ImageURL = u
	}
	n.ID, n.ExpoID = id, d.Expo(r).ID
	if err := d.DB.Program.UpdateYoInfoNews(r.Context(), n); err != nil {
		d.Log.Error("update yoinfo news", "err", err)
		d.RedirectFlash(w, r, "/admin/yoinfo", "Could not update the story.")
		return
	}
	d.RedirectFlash(w, r, "/admin/yoinfo", "News story updated.")
}

func (d *Deps) AdminYoInfoDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := d.DB.Program.DeleteYoInfoNews(r.Context(), d.Expo(r).ID, id); err != nil && !errors.Is(err, db.ErrNotFound) {
		d.Log.Error("delete yoinfo news", "err", err)
		d.RedirectFlash(w, r, "/admin/yoinfo", "Could not delete the story.")
		return
	}
	d.RedirectFlash(w, r, "/admin/yoinfo", "News story deleted.")
}
