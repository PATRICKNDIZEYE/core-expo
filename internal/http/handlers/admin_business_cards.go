package handlers

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/signintech/gopdf"

	"github.com/patrickndizeye/expo-hub/internal/db"
)

// The supplied Illustrator front and the print assets are embedded so PDF
// generation never depends on network access or files outside the binary.
//
//go:embed printassets/emo-front.pdf
var emoFrontPDF []byte

//go:embed printassets/yoinfo-logo-white.png
var yoInfoLogo []byte

//go:embed printassets/print-regular.ttf
var printFont []byte

//go:embed printassets/emo-front-preview.png
var emoFrontPreview []byte

type adminBusinessCardsData struct {
	Rows        []db.BusinessCard
	Counts      db.BusinessCardCounts
	NextNumber  int
	Selected    db.BusinessCard
	HasSelected bool
}

func (d *Deps) AdminBusinessCards(w http.ResponseWriter, r *http.Request) {
	rows, counts, err := d.DB.BusinessCards.List(r.Context(), 500)
	if err != nil {
		d.Log.Error("list table tents", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	next, _ := d.DB.BusinessCards.NextNumber(r.Context())
	selected := db.BusinessCard{Number: next}
	hasSelected := false
	if raw := r.URL.Query().Get("number"); raw != "" {
		if number, err := strconv.Atoi(raw); err == nil {
			if card, err := d.DB.BusinessCards.One(r.Context(), number); err == nil {
				selected, hasSelected = card, true
			}
		}
	} else if len(rows) > 0 {
		selected, hasSelected = rows[0], true
	}
	d.RenderApp(w, r, "admin_table_tents", "Table tent production", adminBusinessCardsData{
		Rows: rows, Counts: counts, NextNumber: next, Selected: selected, HasSelected: hasSelected,
	})
}

func (d *Deps) AdminBusinessCardsGenerate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	start, _ := strconv.Atoi(strings.TrimSpace(r.PostFormValue("start")))
	count, _ := strconv.Atoi(strings.TrimSpace(r.PostFormValue("count")))
	if start < 50001 || start > 99999 || count < 1 || count > 100 || start+count-1 > 99999 {
		http.Error(w, "Use a start number from 50001 to 99999 and a batch size from 1 to 100.", 400)
		return
	}
	if err := d.DB.BusinessCards.Generate(r.Context(), start, count); err != nil {
		d.Log.Error("generate table tents", "err", err)
		http.Error(w, "could not generate table tents", 500)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/table-tents?number=%d&flash=Table+tents+generated", start), http.StatusSeeOther)
}

func (d *Deps) AdminBusinessCardSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	number, _ := strconv.Atoi(chiParam(r, "number"))
	code := strings.TrimSpace(r.PostFormValue("merchant_code"))
	name := strings.TrimSpace(r.PostFormValue("merchant_name"))
	if number < 50001 || number > 99999 || len(code) > 8 || (code != "" && !allDigits(code)) || len(name) > 120 {
		http.Error(w, "invalid table tent details", 400)
		return
	}
	if err := d.DB.BusinessCards.Save(r.Context(), number, code, name); err != nil {
		d.Log.Error("save table tent", "err", err)
		http.Error(w, "could not save card", 500)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/table-tents?number=%d&flash=Table+tent+saved", number), http.StatusSeeOther)
}

func chiParam(r *http.Request, name string) string {
	return chi.URLParam(r, name)
}

func allDigits(v string) bool {
	for _, c := range v {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func (d *Deps) AdminBusinessCardsPDF(w http.ResponseWriter, r *http.Request) {
	start, _ := strconv.Atoi(r.URL.Query().Get("start"))
	count, _ := strconv.Atoi(r.URL.Query().Get("count"))
	if count == 0 {
		count = 1
	}
	if start < 50001 || start > 99999 || count < 1 || count > 100 {
		http.Error(w, "invalid print range", 400)
		return
	}
	cards, err := d.DB.BusinessCards.Range(r.Context(), start, count)
	if err != nil {
		d.Log.Error("load table tents for pdf", "err", err)
		http.Error(w, "could not load table tents", 500)
		return
	}
	if len(cards) == 0 {
		http.Error(w, "table tents not found", 404)
		return
	}
	pdfBytes, err := buildBusinessCardsPDF(cards)
	if err != nil {
		d.Log.Error("build table tent pdf", "err", err)
		http.Error(w, "could not generate PDF", 500)
		return
	}
	numbers := make([]int, 0, len(cards))
	for _, card := range cards {
		numbers = append(numbers, card.Number)
	}
	if err := d.DB.BusinessCards.MarkPrinted(r.Context(), numbers); err != nil {
		d.Log.Warn("mark table tents printed", "err", err)
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="emo-yoinfo-table-tents-%d-%d.pdf"`, cards[0].Number, cards[len(cards)-1].Number))
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(pdfBytes)
}

func (d *Deps) AdminTableTentFrontPreview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(emoFrontPreview)
}

func (d *Deps) AdminTableTentQR(w http.ResponseWriter, r *http.Request) {
	raw := chi.URLParam(r, "number")
	number, err := strconv.Atoi(raw)
	if err != nil || number < 50001 || number > 99999 {
		http.Error(w, "invalid business number", 400)
		return
	}
	svg, err := renderQRSVG(numberedCardURL(number), 500)
	if err != nil {
		http.Error(w, "could not render QR", 500)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write([]byte(svg))
}

const a4Width, a4Height = 841.89, 595.276

func buildBusinessCardsPDF(cards []db.BusinessCard) ([]byte, error) {
	var pdf gopdf.GoPdf
	pdf.Start(gopdf.Config{PageSize: gopdf.Rect{W: a4Width, H: a4Height}, Unit: gopdf.UnitPT})
	if err := pdf.AddTTFFontData("print", printFont); err != nil {
		return nil, err
	}
	var front io.ReadSeeker = bytes.NewReader(emoFrontPDF)
	tpl := pdf.ImportPageStream(&front, 1, "/MediaBox")
	logo, err := gopdf.ImageHolderByBytes(yoInfoLogo)
	if err != nil {
		return nil, err
	}

	// Every card is a front/back pair. Duplex printers should use long-edge
	// binding at actual size; both faces share the exact A4 media box.
	for _, card := range cards {
		pdf.AddPage()
		pdf.UseImportedTemplate(tpl, 0, 0, a4Width, a4Height)
		if err := drawEMOFields(&pdf, card); err != nil {
			return nil, err
		}
		pdf.AddPage()
		if err := drawYoInfoBack(&pdf, logo, card); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	if err := pdf.Write(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func drawEMOFields(pdf *gopdf.GoPdf, card db.BusinessCard) error {
	pdf.SetTextColor(31, 58, 116)
	if card.MerchantCode != "" {
		if err := pdf.SetFont("print", "", 31); err != nil {
			return err
		}
		centres := []float64{98, 190.5, 283, 375.5, 468, 560.5, 653, 745.5}
		for i, digit := range card.MerchantCode {
			w, _ := pdf.MeasureTextWidth(string(digit))
			pdf.SetXY(centres[i]-w/2, 352)
			if err := pdf.Text(string(digit)); err != nil {
				return err
			}
		}
	}
	name := card.MerchantName
	if name == "" {
		name = card.ExhibitorName
	}
	if name != "" {
		size := 30
		if len([]rune(name)) > 35 {
			size = 22
		}
		if err := pdf.SetFont("print", "", size); err != nil {
			return err
		}
		pdf.SetXY(58, 480)
		if err := pdf.Text(name); err != nil {
			return err
		}
	}
	return nil
}

func drawYoInfoBack(pdf *gopdf.GoPdf, logo gopdf.ImageHolder, card db.BusinessCard) error {
	pdf.SetFillColor(158, 7, 100)
	pdf.RectFromUpperLeftWithStyle(0, 0, a4Width, a4Height, "F")
	if err := pdf.ImageByHolder(logo, 57, 42, &gopdf.Rect{W: 205, H: 62}); err != nil {
		return err
	}
	pdf.SetTextColor(255, 255, 255)
	if err := pdf.SetFont("print", "", 29); err != nil {
		return err
	}
	pdf.SetXY(57, 145)
	_ = pdf.Text("Be seen. Be found. Be remembered.")
	if err := pdf.SetFont("print", "", 17); err != nil {
		return err
	}
	pdf.SetXY(59, 188)
	_ = pdf.Text("Scan to open this exhibitor's permanent digital profile.")

	bitmap, err := encodeQRBitmap(numberedCardURL(card.Number))
	if err != nil {
		return err
	}
	const qrX, qrY, qrSize = 294.0, 238.0, 254.0
	pdf.SetFillColor(255, 255, 255)
	pdf.RectFromUpperLeftWithStyle(qrX-12, qrY-12, qrSize+24, qrSize+24, "F")
	module := qrSize / float64(len(bitmap)+8)
	pdf.SetFillColor(0, 0, 0)
	for y, row := range bitmap {
		for x, on := range row {
			if on {
				pdf.RectFromUpperLeftWithStyle(qrX+float64(x+4)*module, qrY+float64(y+4)*module, module+0.05, module+0.05, "F")
			}
		}
	}
	if err := pdf.SetFont("print", "", 28); err != nil {
		return err
	}
	number := fmt.Sprintf("yoInfo Business Number  %05d", card.Number)
	w, _ := pdf.MeasureTextWidth(number)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetXY((a4Width-w)/2, 540)
	_ = pdf.Text(number)
	return nil
}
