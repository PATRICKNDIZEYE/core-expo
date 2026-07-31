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
	if selected.MerchantCode == "" {
		selected.MerchantCode = "50"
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
	card := db.BusinessCard{
		Number: number, MerchantCode: code, MerchantName: name,
		Salutation:       strings.TrimSpace(r.PostFormValue("salutation")),
		Headline:         strings.TrimSpace(r.PostFormValue("headline")),
		BodyCopy:         strings.TrimSpace(r.PostFormValue("body_copy")),
		InstructionOne:   strings.TrimSpace(r.PostFormValue("instruction_one")),
		InstructionTwo:   strings.TrimSpace(r.PostFormValue("instruction_two")),
		InstructionThree: strings.TrimSpace(r.PostFormValue("instruction_three")),
		FooterCopy:       strings.TrimSpace(r.PostFormValue("footer_copy")),
	}
	if number < 50001 || number > 99999 || len(code) < 2 || len(code) > 8 || !strings.HasPrefix(code, "50") || !allDigits(code) || len(name) > 120 ||
		len(card.Salutation) > 120 || len(card.Headline) > 180 || len(card.BodyCopy) > 400 || len(card.InstructionOne) > 180 ||
		len(card.InstructionTwo) > 240 || len(card.InstructionThree) > 180 || len(card.FooterCopy) > 300 {
		http.Error(w, "invalid table tent details", 400)
		return
	}
	if err := d.DB.BusinessCards.Save(r.Context(), card); err != nil {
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

const a4Width, a4Height = 595.276, 841.89
const tentFaceHeight = a4Height / 2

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

	// One table tent is one portrait A4 sheet. The eMo face occupies the lower
	// half. The yoInfo face occupies the upper half upside-down, so folding on
	// the centre line makes both outward faces upright without duplex printing.
	for _, card := range cards {
		pdf.AddPage()
		pdf.UseImportedTemplate(tpl, 0, tentFaceHeight, a4Width, tentFaceHeight)
		if err := drawEMOFields(&pdf, card, 0, tentFaceHeight, a4Width/a4Height); err != nil {
			return nil, err
		}
		pdf.Rotate(180, a4Width/2, tentFaceHeight/2)
		if err := drawYoInfoBack(&pdf, logo, card, 0, 0, a4Width, tentFaceHeight); err != nil {
			return nil, err
		}
		pdf.RotateReset()
		pdf.SetStrokeColor(150, 150, 150)
		pdf.SetLineType("dashed")
		pdf.Line(0, tentFaceHeight, a4Width, tentFaceHeight)
	}
	var out bytes.Buffer
	if err := pdf.Write(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func drawEMOFields(pdf *gopdf.GoPdf, card db.BusinessCard, offsetX, offsetY, scale float64) error {
	pdf.SetTextColor(31, 58, 116)
	code := card.MerchantCode
	if code == "" {
		code = "50"
	}
	if code != "" {
		if err := pdf.SetFont("print", "", 31*scale); err != nil {
			return err
		}
		centres := []float64{98, 190.5, 283, 375.5, 468, 560.5, 653, 745.5}
		for i, digit := range code {
			w, _ := pdf.MeasureTextWidth(string(digit))
			pdf.SetXY(offsetX+centres[i]*scale-w/2, offsetY+352*scale)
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
		if err := pdf.SetFont("print", "", float64(size)*scale); err != nil {
			return err
		}
		pdf.SetXY(offsetX+58*scale, offsetY+480*scale)
		if err := pdf.Text(name); err != nil {
			return err
		}
	}
	return nil
}

func drawYoInfoBack(pdf *gopdf.GoPdf, logo gopdf.ImageHolder, card db.BusinessCard, x, y, width, height float64) error {
	salutation := textOr(card.Salutation, "Dear Exhibitor,")
	headline := textOr(card.Headline, "Post your offer now and get more customers today.")
	body := textOr(card.BodyCopy, "Visitors are using the expo guide app to find stalls and see today's offers. If you're not in it, you are missing out big!")
	stepOne := textOr(card.InstructionOne, "Scan the QR code below.")
	stepTwo := textOr(card.InstructionTwo, "Type your offer—a discount, free gift, or anything that grabs attention.")
	stepThree := textOr(card.InstructionThree, "Post it.")
	footer := textOr(card.FooterCopy, "Your offer goes live instantly and can be promoted across our selected media pages.")
	pdf.SetFillColor(158, 7, 100)
	pdf.RectFromUpperLeftWithStyle(x, y, width, height*0.69, "F")
	pdf.SetFillColor(255, 255, 255)
	pdf.RectFromUpperLeftWithStyle(x, y+height*0.69, width, height*0.31, "F")
	if err := pdf.ImageByHolder(logo, x+38, y+20, &gopdf.Rect{W: 145, H: 44}); err != nil {
		return err
	}
	pdf.SetTextColor(255, 255, 255)
	if err := pdf.SetFont("print", "", 10); err != nil {
		return err
	}
	pdf.SetXY(x+39, y+79)
	_ = pdf.Text(salutation)
	if err := pdf.SetFont("print", "", 17); err != nil {
		return err
	}
	drawPDFLines(pdf, headline, x+39, y+105, width-78, 18, 2)
	if err := pdf.SetFont("print", "", 10); err != nil {
		return err
	}
	drawPDFLines(pdf, body, x+39, y+142, width-78, 13, 3)
	pdf.SetXY(x+39, y+173)
	_ = pdf.Text("Do this now:")
	drawPDFLines(pdf, "1. "+stepOne, x+54, y+192, width-95, 12, 1)
	drawPDFLines(pdf, "2. "+stepTwo, x+54, y+207, width-95, 12, 2)
	drawPDFLines(pdf, "3. "+stepThree, x+54, y+231, width-95, 12, 1)
	drawPDFLines(pdf, footer, x+39, y+252, width-78, 12, 2)

	bitmap, err := encodeQRBitmap(numberedCardURL(card.Number))
	if err != nil {
		return err
	}
	qrX, qrY, qrSize := x+249, y+291, 98.0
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
	if err := pdf.SetFont("print", "", 11); err != nil {
		return err
	}
	number := fmt.Sprintf("yoInfo Business Number  %05d", card.Number)
	w, _ := pdf.MeasureTextWidth(number)
	pdf.SetTextColor(158, 7, 100)
	pdf.SetXY(x+(width-w)/2, y+409)
	_ = pdf.Text(number)
	return nil
}

func textOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func drawPDFLines(pdf *gopdf.GoPdf, value string, x, y, width, lineHeight float64, maxLines int) {
	lines, err := pdf.SplitText(value, width)
	if err != nil {
		return
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	for i, line := range lines {
		pdf.SetXY(x, y+float64(i)*lineHeight)
		_ = pdf.Text(line)
	}
}
