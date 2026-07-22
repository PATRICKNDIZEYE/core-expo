package venue

// RitfSpec ports the real RITF Gikondo Expo Ground plan — extracted from the
// official PSF "Detailed Map of Gikondo Expo Ground" (Expos Map 2026.pdf) —
// from the client app (yoguide's src/layout/spec.ritf.ts + ritf-booths.ts)
// into expo-hub's booth pipeline via FixedBooths, replacing the old
// parametric Gikondo approximation that DefaultSpec used to generate.
//
// The source plan lives in a 500 x 353.51 y-up world converted from the PDF
// page (841.89 x 595.276 pt, y-down): world_x = S*pt_x and
// world_y = S*(595.276 - pt_y) with S = 500/841.89. Gates, POIs and
// corridors below are kept in PDF points exactly as the client keeps them,
// so the numbers stay traceable to the source plan.
//
// This package's convention is "origin = entrance gate centre" (see
// spec.go), so every coordinate is recentred by subtracting the main gate's
// world position (pt 52,356) — a pure translation.

const (
	ritfS     = 500.0 / 841.89
	ritfPageH = 595.276
)

// PDF pt → source world (y-up).
func ritfWX(ptX float64) float64 { return ptX * ritfS }
func ritfWY(ptY float64) float64 { return (ritfPageH - ptY) * ritfS }

// Source world → gate-origin world.
func ritfTX(x float64) float64 { return x - ritfWX(52) }
func ritfTY(y float64) float64 { return y - ritfWY(356) }

// PDF pt → gate-origin world, for the gates/POIs/corridors kept in pt.
func ritfPtX(ptX float64) float64 { return ritfTX(ritfWX(ptX)) }
func ritfPtY(ptY float64) float64 { return ritfTY(ritfWY(ptY)) }

// ritfPath ports path() from spec.ritf.ts: consecutive PDF-pt points become
// consecutive recentred centreline segments.
func ritfPath(pts ...[2]float64) [][4]float64 {
	out := make([][4]float64, 0, len(pts)-1)
	for i := 1; i < len(pts); i++ {
		out = append(out, [4]float64{
			ritfPtX(pts[i-1][0]), ritfPtY(pts[i-1][1]),
			ritfPtX(pts[i][0]), ritfPtY(pts[i][1]),
		})
	}
	return out
}

// ritfCorridors ports CORRIDORS from spec.ritf.ts verbatim (point lists
// copied as-is, traced along the white WALK WAY bands of the plan).
func ritfCorridors() [][4]float64 {
	var out [][4]float64
	add := func(pts ...[2]float64) { out = append(out, ritfPath(pts...)...) }

	// entrance road: main gate east into the grounds
	add([2]float64{52, 356}, [2]float64{120, 366}, [2]float64{200, 376}, [2]float64{290, 380})
	// west exit spur onto the entrance road
	add([2]float64{58, 302}, [2]float64{100, 336}, [2]float64{130, 358}, [2]float64{148, 369})
	// main south walkway across the whole stand field
	add([2]float64{290, 380}, [2]float64{330, 380}, [2]float64{381, 380}, [2]float64{427, 380}, [2]float64{458, 380}, [2]float64{480, 380},
		[2]float64{540, 380}, [2]float64{600, 384}, [2]float64{666, 384}, [2]float64{712, 384}, [2]float64{745, 384}, [2]float64{820, 384})
	// north exit road down the west edge of the stand field
	add([2]float64{322.8, 166.8}, [2]float64{330, 190}, [2]float64{330, 232}, [2]float64{330, 305}, [2]float64{330, 380})
	// north cross lane (above the Z/F blocks, below the X grid)
	add([2]float64{330, 232}, [2]float64{381, 232}, [2]float64{427, 232}, [2]float64{458, 232}, [2]float64{500, 228}, [2]float64{540, 222})
	// top lane above the X grid / recreation area
	add([2]float64{330, 184}, [2]float64{390, 184}, [2]float64{440, 184}, [2]float64{470, 196}, [2]float64{540, 207})
	// vertical aisles through the strip field
	add([2]float64{381, 232}, [2]float64{381, 305}, [2]float64{381, 380})
	add([2]float64{427, 232}, [2]float64{427, 305}, [2]float64{427, 380})
	add([2]float64{458, 232}, [2]float64{458, 305}, [2]float64{458, 380})
	add([2]float64{480, 232}, [2]float64{480, 305}, [2]float64{480, 380})
	// west lane between strips and the halls
	add([2]float64{540, 207}, [2]float64{540, 260}, [2]float64{540, 305}, [2]float64{540, 380})
	// hall way above Hall 2, plus the mid lane between the two halls
	add([2]float64{540, 207}, [2]float64{592, 207}, [2]float64{666, 212})
	add([2]float64{540, 305}, [2]float64{592, 305}, [2]float64{666, 305})
	// east lane between the halls and the eastern grids
	add([2]float64{666, 212}, [2]float64{666, 260}, [2]float64{666, 305}, [2]float64{666, 384})
	// eastern grids: two cross lanes + far-east vertical
	add([2]float64{666, 260}, [2]float64{712, 260}, [2]float64{745, 260}, [2]float64{790, 260}, [2]float64{820, 260})
	add([2]float64{666, 212}, [2]float64{712, 212}, [2]float64{745, 212}, [2]float64{788, 212})
	add([2]float64{712, 212}, [2]float64{712, 260}, [2]float64{712, 384})
	add([2]float64{745, 212}, [2]float64{745, 260}, [2]float64{745, 384})
	add([2]float64{820, 260}, [2]float64{820, 384})
	// mid link across V strips toward the halls
	add([2]float64{480, 305}, [2]float64{510, 305}, [2]float64{540, 305})

	return out
}

// RitfSpec is the real RITF Gikondo layout: 798 fixed stands extracted from
// the PDF vectors (see ritf_booths_gen.go), the real gates, the security
// desk and the walkway network — replacing the old parametric approximation.
func RitfSpec() Spec {
	booths := make([]FixedBooth, len(ritfBoothsRaw))
	for i, b := range ritfBoothsRaw {
		b.X0, b.Y0 = ritfTX(b.X0), ritfTY(b.Y0)
		b.X1, b.Y1 = ritfTX(b.X1), ritfTY(b.Y1)
		b.DoorX, b.DoorY = ritfTX(b.DoorX), ritfTY(b.DoorY)
		booths[i] = b
	}

	// The camera bounds from spec.ritf.ts (WORLD: 0..500 x 88..281), recentred.
	return Spec{
		Site: Rect{X0: ritfTX(0), Y0: ritfTY(88), X1: ritfTX(500), Y1: ritfTY(281)},
		Gate: Gate{X: 0, Y: 0, HalfWidth: 15, Lanes: 8, LaneDepth: 12},
		POIs: []POI{
			{ID: "gate", Name: "Main Entrance", Kind: "gate", X: ritfPtX(52), Y: ritfPtY(356)},
			{ID: "exit-north", Name: "North Exit", Kind: "exit", X: ritfPtX(322.8), Y: ritfPtY(166.8)},
			{ID: "exit-west", Name: "West Exit", Kind: "exit", X: ritfPtX(58), Y: ritfPtY(302.2)},
			{ID: "security", Name: "Security Desk", Kind: "info", X: ritfPtX(295), Y: ritfPtY(401)},
		},
		Corridors:   ritfCorridors(),
		FixedBooths: booths,
	}
}

// RitfZones are the real RITF zones off the PSF plan legend, in the plan's
// display order. Ids are the plan's own two-character codes (PA, H1, …), so
// they can't collide with AgriShow's AA/AB/AL/AH/AD prefix family.
var RitfZones = []ZoneDef{
	{ID: "PA", Name: "Partners Area", Color: "#f57b17"},
	{ID: "PL", Name: "Platinum Sponsors", Color: "#3c4ca8"},
	{ID: "GD", Name: "Gold Sponsors", Color: "#dac710"},
	{ID: "SS", Name: "Silver Sponsors", Color: "#8f188f"},
	{ID: "H1", Name: "Hall 1 · Foreign Exhibitors", Color: "#fab66c"},
	{ID: "H2", Name: "Hall 2", Color: "#cb581e"},
	{ID: "P1", Name: "Prime Area 1", Color: "#a06425"},
	{ID: "P2", Name: "Prime Area 2", Color: "#e5a0d5"},
	{ID: "IN", Name: "Industry Pavilion", Color: "#f1491c"},
	{ID: "SV", Name: "Service Pavilion", Color: "#c3309f"},
	{ID: "AG", Name: "Agriculture Pavilion", Color: "#aea3d9"},
	{ID: "PE", Name: "Promotion & Entertainment", Color: "#ad7ac4"},
	{ID: "GT", Name: "General Trading", Color: "#9b9a9a"},
	{ID: "FB", Name: "Food & Beverage", Color: "#b2db18"},
	{ID: "KC", Name: "Kids Corner", Color: "#5aa5df"},
	{ID: "RC", Name: "Recreation Area", Color: "#ca9c83"},
}
