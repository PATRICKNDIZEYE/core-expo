package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/patrickndizeye/expo-hub/internal/payments"
)

type apiPackage struct {
	Code       string   `json:"code"`
	Name       string   `json:"name"`
	PriceRWF   int64    `json:"priceRWF"`
	PriceFmt   string   `json:"priceFmt"`
	VATRWF     int64    `json:"vatRWF,omitempty"`
	VATFmt     string   `json:"vatFmt,omitempty"`
	AmountRWF  int64    `json:"amountRWF"`
	AmountFmt  string   `json:"amountFmt"`
	Featured   bool     `json:"featured,omitempty"`
	Summary    string   `json:"summary"`
	Foundation string   `json:"foundation,omitempty"`
	Includes   []string `json:"includes"`
}

// ApiPackages is GET /api/packages?expo=ritf&lang=rw — public, CORS-open. The
// catalogue is server-priced and static, so this reads from the same
// payments.RITFPackages the checkout resolves against; a package can never be
// advertised at a price the payment side would not honour.
func (d *Deps) ApiPackages(w http.ResponseWriter, r *http.Request) {
	expoID := r.URL.Query().Get("expo")
	if expoID == "" {
		expoID = consoleExpoID
	}
	lang := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang")))
	switch lang {
	case "en", "rw", "fr":
	default:
		lang = "en"
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !d.knownExpo(r.Context(), expoID) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "unknown expo"})
		return
	}

	out := make([]apiPackage, 0, len(payments.RITFPackages))
	for _, pkg := range payments.RITFPackages {
		details, ok := pkg.Details[lang]
		if !ok {
			details = pkg.Details["en"]
		}
		summary := details.Summary
		if summary == "" {
			summary = pkg.Summary
		}
		includes := details.Includes
		if includes == nil {
			includes = []string{}
		}
		out = append(out, apiPackage{
			Code: pkg.Code, Name: pkg.Name,
			PriceRWF: pkg.PriceRWF, PriceFmt: pkg.PriceFmt,
			VATRWF: pkg.VATRWF, VATFmt: pkg.VATFmt,
			AmountRWF: pkg.AmountRWF, AmountFmt: pkg.AmountFmt,
			Featured: pkg.Featured, Summary: summary,
			Foundation: details.Foundation, Includes: includes,
		})
	}
	_ = json.NewEncoder(w).Encode(out)
}
