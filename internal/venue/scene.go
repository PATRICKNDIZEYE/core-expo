package venue

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

// Y flips world y (north-up) into SVG y (down).
func Y(y float64) float64 { return -y }

func f(v float64) string {
	s := strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	return s
}

func rect(x0, y0, x1, y1, rx float64, attrs string) string {
	return fmt.Sprintf(`<rect x="%s" y="%s" width="%s" height="%s" rx="%s" %s/>`,
		f(x0), f(Y(y1)), f(x1-x0), f(y1-y0), f(rx), attrs)
}

// Mix blends two #rrggbb colours; t=0 → a, t=1 → b.
func Mix(hexA, hexB string, t float64) string {
	pa, errA := strconv.ParseInt(strings.TrimPrefix(hexA, "#"), 16, 64)
	pb, errB := strconv.ParseInt(strings.TrimPrefix(hexB, "#"), 16, 64)
	if errA != nil || errB != nil {
		return hexA
	}
	ch := func(sh uint) int64 {
		va := (pa >> sh) & 255
		vb := (pb >> sh) & 255
		return va + int64(math.Round(float64(vb-va)*t))
	}
	return fmt.Sprintf("#%06x", (ch(16)<<16)|(ch(8)<<8)|ch(0))
}

// deterministic scatter (LCG identical to the reference design)
func lcg(seed int64) func() float64 {
	a := seed
	return func() float64 {
		a = (a*1103515245 + 12345) & 0x7fffffff
		return float64(a) / float64(0x7fffffff)
	}
}

func treeAt(x, y, r float64) string {
	return fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="#5f7f43" opacity="0.25"/>`, f(x+0.4), f(Y(y)+0.5), f(r)) +
		fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="#7fa464"/>`, f(x), f(Y(y)), f(r)) +
		fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="#93b877"/>`, f(x-r*0.3), f(Y(y)-r*0.25), f(r*0.45))
}

func treeCluster(x0, y0, x1, y1 float64, n int, seed int64) string {
	r := lcg(seed)
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(treeAt(x0+r()*(x1-x0), y0+r()*(y1-y0), 1.5+r()*1.4))
	}
	return b.String()
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func parkingLot(s Spec) string {
	p := s.Parking
	if p.X1 <= p.X0 || p.Y1 <= p.Y0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(rect(p.X0, p.Y0, p.X1, p.Y1, 3, `fill="#d9cdb4" stroke="#c4b493" stroke-width="0.6"`))
	// stall lines: two banks with a drive lane through the middle
	midLo := (p.Y0+p.Y1)/2 - 3.5
	midHi := (p.Y0+p.Y1)/2 + 3.5
	for x := p.X0 + 4; x <= p.X1-4; x += 5 {
		b.WriteString(fmt.Sprintf(`<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#f7efdd" stroke-width="0.35"/>`, f(x), f(Y(p.Y0+1.5)), f(x), f(Y(midLo))))
		b.WriteString(fmt.Sprintf(`<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#f7efdd" stroke-width="0.35"/>`, f(x), f(Y(midHi)), f(x), f(Y(p.Y1-1.5))))
	}
	b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" font-size="6" fill="#8a7a58" font-weight="800">P</text>`, f(p.X0+8), f(Y(p.Y1-6))))
	// access drive parking → gate
	b.WriteString(rect(-5, p.Y1, 5, 0, 0, `fill="#d9cdb4"`))
	b.WriteString(fmt.Sprintf(`<line x1="0" y1="%s" x2="0" y2="%s" stroke="#f7efdd" stroke-width="0.4" stroke-dasharray="2.5 2.5"/>`, f(Y(p.Y1)), f(Y(-1))))
	return "<g>" + b.String() + "</g>"
}

func corridors(s Spec) string {
	var under, over strings.Builder
	for _, c := range s.Corridors {
		x0, y0, x1, y1 := c[0], c[1], c[2], c[3]
		w := s.Loop.Width
		switch {
		case x0 == s.SpineX && x1 == s.SpineX:
			w = 9
		case math.Abs(y0-y1) < eps && math.Abs(y0-s.CrossY) < eps:
			w = 8
		}
		under.WriteString(fmt.Sprintf(`<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#b9c3bc" stroke-width="%s" stroke-linecap="round"/>`, f(x0), f(Y(y0)), f(x1), f(Y(y1)), f(w+1.8)))
		over.WriteString(fmt.Sprintf(`<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#f9fbf8" stroke-width="%s" stroke-linecap="round"/>`, f(x0), f(Y(y0)), f(x1), f(Y(y1)), f(w)))
	}
	return "<g>" + under.String() + over.String() + "</g>"
}

func plaza(s Spec) string {
	p := s.Plaza
	if p.X1 <= p.X0 || p.Y1 <= p.Y0 {
		return ""
	}
	cx, cy := (p.X0+p.X1)/2, (p.Y0+p.Y1)/2
	var b strings.Builder
	b.WriteString(rect(p.X0, p.Y0, p.X1, p.Y1, 4, `fill="#f6e3bb" stroke="#e3c98f" stroke-width="0.5"`))
	b.WriteString(rect(p.X0+2, p.Y0+2, p.X1-2, p.Y1-2, 3, `fill="url(#imigongo)" opacity="0.5"`))
	// fountain
	for _, ring := range []struct {
		r    float64
		fill string
	}{{7, "#e3c98f"}, {5.6, "#a8cdd8"}, {3.4, "#cde6ee"}, {1, "#ffffff"}} {
		b.WriteString(fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`, f(cx), f(Y(cy)), f(ring.r), ring.fill))
	}
	// planters at corners
	for _, pt := range [][2]float64{{p.X0 + 5, p.Y0 + 5}, {p.X1 - 5, p.Y0 + 5}, {p.X0 + 5, p.Y1 - 5}, {p.X1 - 5, p.Y1 - 5}} {
		b.WriteString(treeAt(pt[0], pt[1], 2.2))
	}
	b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" text-anchor="middle" font-size="3" fill="#526159" font-weight="800" letter-spacing="0.45">GIKONDO EXPO GROUNDS</text>`, f(cx), f(Y(p.Y0+4.5))))
	return "<g>" + b.String() + "</g>"
}

func gate(s Spec) string {
	hw := s.Gate.HalfWidth
	d := s.Gate.LaneDepth
	var b strings.Builder
	b.WriteString(rect(-hw, 0, hw, d, 1.2, `fill="#c75b39"`))
	// awning stripes on the south face
	for i := 0; i < 10; i++ {
		w := (hw * 2) / 10
		fill := "#d97a52"
		if i%2 == 1 {
			fill = "#f6e3bb"
		}
		b.WriteString(fmt.Sprintf(`<rect x="%s" y="%s" width="%s" height="2.6" fill="%s"/>`, f(-hw+float64(i)*w), f(Y(2)), f(w), fill))
	}
	// lane ticks
	for i := 1; i < s.Gate.Lanes; i++ {
		x := -hw + float64(i)*2*hw/float64(s.Gate.Lanes)
		b.WriteString(fmt.Sprintf(`<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#a54528" stroke-width="0.3"/>`, f(x), f(Y(4)), f(x), f(Y(d-1.5))))
	}
	b.WriteString(fmt.Sprintf(`<text x="0" y="%s" text-anchor="middle" font-size="3.4" fill="#fff4e4" font-weight="800" letter-spacing="1">MAIN GATE</text>`, f(Y(6.6))))
	// welcome flags
	b.WriteString(fmt.Sprintf(`<circle cx="%s" cy="%s" r="1" fill="#d9a03f"/><circle cx="%s" cy="%s" r="1" fill="#d9a03f"/>`, f(-hw-2), f(Y(1)), f(hw+2), f(Y(1))))
	return "<g>" + b.String() + "</g>"
}

func foodCourt(s Spec) string {
	fc := s.FoodCourt
	if fc.X1 <= fc.X0 || fc.Y1 <= fc.Y0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(rect(fc.X0, fc.Y0, fc.X1, fc.Y1, 3, `fill="#f2c979" stroke="#d9a03f" stroke-width="0.6"`))
	colors := []string{"#c75b39", "#4f9153", "#d9a03f", "#a86b7e"}
	i := 0
	for ux := fc.X0 + 7; ux <= fc.X1-7; ux += 11 {
		for uy := fc.Y0 + 4.5; uy <= fc.Y1-4.5; uy += 7 {
			c := colors[i%len(colors)]
			i++
			b.WriteString(fmt.Sprintf(`<circle cx="%s" cy="%s" r="2.6" fill="%s" opacity="0.9"/><circle cx="%s" cy="%s" r="0.5" fill="#fff8ea"/>`, f(ux), f(Y(uy)), c, f(ux), f(Y(uy))))
		}
	}
	b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" text-anchor="middle" font-size="3.2" fill="#7c5410" font-weight="800" letter-spacing="0.8">FOOD COURT</text>`, f((fc.X0+fc.X1)/2), f(Y(fc.Y1-3))))
	return "<g>" + b.String() + "</g>"
}

func arena(s Spec) string {
	a := s.Arena
	if a.X1 <= a.X0 || a.Y1 <= a.Y0 {
		return ""
	}
	cx, cy := (a.X0+a.X1)/2, (a.Y0+a.Y1)/2
	var b strings.Builder
	b.WriteString(rect(a.X0, a.Y0, a.X1, a.Y1, 4, `fill="#8a6fb3" stroke="#6f5596" stroke-width="0.6"`))
	b.WriteString(fmt.Sprintf(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="#a58cc9"/>`, f(cx), f(Y(cy)), f((a.X1-a.X0)/2-6), f((a.Y1-a.Y0)/2-4)))
	b.WriteString(fmt.Sprintf(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="#c3b0dd"/>`, f(cx), f(Y(cy)), f((a.X1-a.X0)/2-14), f((a.Y1-a.Y0)/2-7.5)))
	b.WriteString(fmt.Sprintf(`<rect x="%s" y="%s" width="12" height="4" rx="1" fill="#fff4e4"/>`, f(cx-6), f(Y(cy+2))))
	b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" text-anchor="middle" font-size="3.2" fill="#f3ecfc" font-weight="800" letter-spacing="0.8">EVENTS ARENA</text>`, f(cx), f(Y(a.Y0+3))))
	return "<g>" + b.String() + "</g>"
}

func adminBld(s Spec) string {
	a := s.AdminBld
	if a.X1 <= a.X0 || a.Y1 <= a.Y0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(rect(a.X0, a.Y0, a.X1, a.Y1, 3, `fill="#d8c7ae" stroke="#bfa987" stroke-width="0.5"`))
	b.WriteString(rect(a.X0+4, a.Y0+4, a.X1-4, a.Y1-4, 2, `fill="#e8dcc8"`))
	b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" text-anchor="middle" font-size="3" fill="#8a7350" font-weight="700" letter-spacing="0.6">ORGANIZERS &amp; MEDIA</text>`, f((a.X0+a.X1)/2), f(Y((a.Y0+a.Y1)/2-1))))
	return "<g>" + b.String() + "</g>"
}

func gardens(s Spec) string {
	var b strings.Builder
	for i, g := range s.Gardens {
		b.WriteString(rect(g.X0, g.Y0, g.X1, g.Y1, 5, `fill="#b9d29a"`))
		area := (g.X1 - g.X0) * (g.Y1 - g.Y0)
		n := int(math.Round(area / 90))
		if n < 3 {
			n = 3
		}
		b.WriteString(treeCluster(g.X0+2, g.Y0+2, g.X1-2, g.Y1-2, n, int64(77+i*13)))
	}
	return "<g>" + b.String() + "</g>"
}

func surroundings(s Spec) string {
	// scenic band around the site: warm savanna with scattered trees
	var b strings.Builder
	r := lcg(4242)
	site, park := s.Site, s.Parking
	for i := 0; i < 90; i++ {
		x := site.X0 - 55 + r()*(site.X1-site.X0+110)
		y := site.Y0 - 70 + r()*(site.Y1-site.Y0+130)
		inSite := x > site.X0-6 && x < site.X1+6 && y > site.Y0-6 && y < site.Y1+6
		inParking := x > park.X0-8 && x < park.X1+8 && y > park.Y0-8 && y < 2
		if inSite || inParking {
			continue
		}
		b.WriteString(treeAt(x, y, 1.3+r()*2.2))
	}
	return `<g opacity="0.85">` + b.String() + "</g>"
}

// zoneTints paints the translucent zone areas and their chip labels. Booth
// tiles themselves are rendered separately (they carry live status colours
// and HTMX behaviour).
func zoneTints(s Spec, zones []domain.Zone) string {
	meta := map[string]domain.Zone{}
	for _, z := range zones {
		meta[z.ID] = z
	}
	// preserve block order for stable output; group bboxes per zone
	type bbox struct{ x0, y0, x1, y1 float64 }
	boxes := map[string]*bbox{}
	var order []string
	for _, blk := range s.Blocks {
		bb, ok := boxes[blk.Zone]
		if !ok {
			bb = &bbox{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
			boxes[blk.Zone] = bb
			order = append(order, blk.Zone)
		}
		bb.x0 = math.Min(bb.x0, blk.X0)
		bb.y0 = math.Min(bb.y0, blk.Y0)
		bb.x1 = math.Max(bb.x1, blk.X1)
		bb.y1 = math.Max(bb.y1, blk.Y1)
	}
	var b strings.Builder
	for _, id := range order {
		bb := boxes[id]
		color, name := "#8a7358", id
		if z, ok := meta[id]; ok {
			color, name = z.Color, z.Name
		}
		b.WriteString(rect(bb.x0-2, bb.y0-2, bb.x1+2, bb.y1+2, 3,
			fmt.Sprintf(`fill="%s" opacity="0.14" stroke="%s" stroke-width="0.45" stroke-dasharray="1.5 1.5"`, color, color)))
		// zone chip label at the top-left of the zone area
		lx, ly := bb.x0, bb.y1+2
		b.WriteString(fmt.Sprintf(`<g><circle cx="%s" cy="%s" r="3.4" fill="%s"/>`, f(lx), f(Y(ly)), color))
		b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" text-anchor="middle" font-size="4.2" fill="#fff8ea" font-weight="800">%s</text>`, f(lx), f(Y(ly)+1.5), esc(id)))
		b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" font-size="3.1" fill="%s" font-weight="700">%s</text></g>`, f(lx+5), f(Y(ly)+1.2), Mix(color, "#000000", 0.25), esc(name)))
	}
	return "<g>" + b.String() + "</g>"
}

func coffeeGlyph(x, y, size float64, color string) string {
	// simplified lucide "coffee" scaled from its 24×24 grid
	return fmt.Sprintf(`<g transform="translate(%s,%s) scale(%s) translate(-12,-13)" fill="none" stroke="%s" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M10 2v2"/><path d="M14 2v2"/><path d="M16 8a1 1 0 0 1 1 1v8a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4V9a1 1 0 0 1 1-1h14a4 4 0 1 1 0 8h-1"/><path d="M6 2v2"/></g>`,
		f(x), f(y), f(size/24), color)
}

func pois(s Spec) string {
	type glyph struct{ label, color string }
	glyphs := map[string]glyph{
		"info":     {"i", "#4a7fa5"},
		"toilet":   {"WC", "#4a7fa5"},
		"firstaid": {"+", "#c0392b"},
		"exit":     {"EXIT", "#2f6b4f"},
		"cafe":     {"coffee", "#8a5a2b"},
	}
	var b strings.Builder
	for _, p := range s.POIs {
		g, ok := glyphs[p.Kind]
		if !ok {
			continue // gate/food/arena/parking are drawn with their buildings
		}
		if p.Kind == "exit" {
			b.WriteString(fmt.Sprintf(`<g><rect x="%s" y="%s" width="8" height="3.4" rx="1" fill="#2f6b4f"/><text x="%s" y="%s" text-anchor="middle" font-size="2.4" fill="#eafff3" font-weight="800">EXIT</text></g>`,
				f(p.X-4), f(Y(p.Y)-1.7), f(p.X), f(Y(p.Y)+1.1)))
			continue
		}
		b.WriteString(fmt.Sprintf(`<g data-poi="%s"><circle cx="%s" cy="%s" r="2.6" fill="#fffdf7" stroke="%s" stroke-width="0.35"/>`, esc(p.ID), f(p.X), f(Y(p.Y)), g.color))
		if p.Kind == "cafe" {
			b.WriteString(coffeeGlyph(p.X, Y(p.Y), 3, g.color))
			b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" text-anchor="middle" font-size="2" fill="#8a5a2b" font-weight="700">%s</text>`, f(p.X), f(Y(p.Y)-3.4), esc(p.Name)))
		} else {
			b.WriteString(fmt.Sprintf(`<text x="%s" y="%s" text-anchor="middle" font-size="2.2" fill="%s" font-weight="800">%s</text>`, f(p.X), f(Y(p.Y)+0.9), g.color, esc(g.label)))
		}
		b.WriteString("</g>")
	}
	return "<g>" + b.String() + "</g>"
}

// Scene renders the full illustrated venue backdrop (everything except the
// live booth tiles) as SVG markup. Deterministic: same spec → same bytes.
func Scene(s Spec, zones []domain.Zone, title string) string {
	defs := `<defs><pattern id="imigongo" width="8" height="8" patternUnits="userSpaceOnUse" patternTransform="rotate(45)"><rect width="8" height="8" fill="none"/><rect width="4" height="4" fill="#e9cf9a"/><rect x="4" y="4" width="4" height="4" fill="#e9cf9a"/></pattern></defs>`

	site := s.Site
	ground := rect(site.X0-120, site.Y0-130, site.X1+120, site.Y1+90, 0, `fill="#e5e9e5"`) +
		rect(site.X0, site.Y0, site.X1, site.Y1, 8, `fill="#f7f9f6" stroke="#68766e" stroke-width="1.4"`)
	titleEl := fmt.Sprintf(`<text x="%s" y="%s" font-size="4.2" fill="#526159" font-weight="900" letter-spacing="1.1">%s</text>`,
		f(site.X0+7), f(Y(site.Y1-4)), esc(title))

	return defs +
		`<g id="v-ground">` + ground + titleEl + `</g>` +
		surroundings(s) +
		parkingLot(s) +
		`<g id="v-corridors">` + corridors(s) + `</g>` +
		gardens(s) +
		plaza(s) +
		zoneTints(s, zones) +
		foodCourt(s) +
		arena(s) +
		adminBld(s) +
		gate(s) +
		pois(s)
}

// ViewBox returns the SVG viewBox covering the site and the parking lot
// plus a scenic margin.
func ViewBox(s Spec, pad float64) (x, y, w, h float64) {
	x0 := math.Min(s.Site.X0, s.Parking.X0) - pad
	y0 := math.Min(s.Site.Y0, s.Parking.Y0) - pad
	x1 := math.Max(s.Site.X1, s.Parking.X1) + pad
	y1 := math.Max(s.Site.Y1, s.Parking.Y1) + pad
	return x0, -y1, x1 - x0, y1 - y0
}
