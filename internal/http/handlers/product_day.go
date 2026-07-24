package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/patrickndizeye/expo-hub/internal/db"
	"github.com/patrickndizeye/expo-hub/internal/domain"
)

type apiProductDayProduct struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Price       string `json:"price,omitempty"`
	ImageURL    string `json:"imageUrl,omitempty"`
}

type apiProductDayExhibitor struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type apiProductDay struct {
	ID        int64                  `json:"id"`
	Date      string                 `json:"date"`
	Eyebrow   string                 `json:"eyebrow,omitempty"`
	Note      string                 `json:"note,omitempty"`
	Booth     string                 `json:"booth"`
	Product   apiProductDayProduct   `json:"product"`
	Exhibitor apiProductDayExhibitor `json:"exhibitor"`
}

// ApiProductOfDay is the guide-facing current spotlight. The database query
// guarantees that its product belongs to an approved, mapped exhibitor.
func (d *Deps) ApiProductOfDay(w http.ResponseWriter, r *http.Request) {
	expoID := r.URL.Query().Get("expo")
	if expoID == "" {
		expoID = consoleExpoID
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !d.knownExpo(r.Context(), expoID) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "unknown expo"})
		return
	}
	fp, err := d.DB.Program.CurrentFeaturedProduct(r.Context(), expoID, time.Now().In(kigaliTZ))
	if errors.Is(err, db.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "no featured product"})
		return
	}
	if err != nil {
		d.Log.Error("api product of day", "err", err, "expo", expoID)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "server error"})
		return
	}
	imageURL := fp.ImageURL
	if strings.HasPrefix(imageURL, "/") {
		imageURL = publicBaseURL(r) + imageURL
	}
	product := apiProductDayProduct{
		Name: fp.ProductName, Description: fp.ProductDescription, ImageURL: imageURL,
	}
	if fp.PriceCents != nil {
		product.Price = formatRWF(*fp.PriceCents)
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	_ = json.NewEncoder(w).Encode(apiProductDay{
		ID: fp.ID, Date: fp.FeatureDate.Format("2006-01-02"), Eyebrow: fp.Eyebrow,
		Note: fp.Note, Booth: fp.BoothCode, Product: product,
		Exhibitor: apiProductDayExhibitor{Name: fp.ExhibitorName, Slug: fp.ExhibitorSlug},
	})
}

type adminProductDayData struct {
	Rows    []domain.FeaturedProduct
	Choices []domain.FeaturedProductChoice
	Today   string
}

func (d *Deps) AdminProductDay(w http.ResponseWriter, r *http.Request) {
	expoID := d.Expo(r).ID
	rows, err := d.DB.Program.ListFeaturedProductsAdmin(r.Context(), expoID)
	if err != nil {
		d.Log.Error("admin product of day", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	choices, err := d.DB.Program.ListFeaturedProductChoices(r.Context(), expoID)
	if err != nil {
		d.Log.Error("admin product choices", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	d.RenderApp(w, r, "admin_product_day", "Product of the day", adminProductDayData{
		Rows: rows, Choices: choices, Today: time.Now().In(kigaliTZ).Format("2006-01-02"),
	})
}

func (d *Deps) AdminProductDaySave(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.Atoi(r.PostFormValue("product_id"))
	if err != nil || productID <= 0 {
		d.RedirectFlash(w, r, "/admin/product-of-day", "Choose a catalogue product.")
		return
	}
	date, err := time.ParseInLocation("2006-01-02", r.PostFormValue("feature_date"), kigaliTZ)
	if err != nil {
		d.RedirectFlash(w, r, "/admin/product-of-day", "Choose a valid date.")
		return
	}
	eyebrow := strings.TrimSpace(r.PostFormValue("eyebrow"))
	if eyebrow == "" {
		eyebrow = "Product of the day"
	}
	note := strings.TrimSpace(r.PostFormValue("note"))
	if len([]rune(eyebrow)) > 60 || len([]rune(note)) > 240 {
		d.RedirectFlash(w, r, "/admin/product-of-day", "Keep the label under 60 characters and the note under 240.")
		return
	}
	err = d.DB.Program.UpsertFeaturedProduct(r.Context(), domain.FeaturedProduct{
		ExpoID: d.Expo(r).ID, ProductID: productID, FeatureDate: date,
		Eyebrow: eyebrow, Note: note, IsActive: r.PostFormValue("is_active") != "",
	})
	if errors.Is(err, db.ErrNotFound) {
		d.RedirectFlash(w, r, "/admin/product-of-day", "That product must belong to an approved exhibitor with an assigned stand.")
		return
	}
	if err != nil {
		d.Log.Error("save product of day", "err", err)
		d.RedirectFlash(w, r, "/admin/product-of-day", "Could not save the feature.")
		return
	}
	d.RedirectFlash(w, r, "/admin/product-of-day", "Product of the day scheduled.")
}

func (d *Deps) AdminProductDayDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := d.DB.Program.DeleteFeaturedProduct(r.Context(), d.Expo(r).ID, id); err != nil && !errors.Is(err, db.ErrNotFound) {
		d.Log.Error("delete product of day", "err", err)
		d.RedirectFlash(w, r, "/admin/product-of-day", "Could not remove the feature.")
		return
	}
	d.RedirectFlash(w, r, "/admin/product-of-day", "Feature removed.")
}
