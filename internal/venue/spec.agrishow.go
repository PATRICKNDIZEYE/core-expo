package venue

import "strconv"

// AgriSpec ports the real AgriShow Mulindi site plan — measured off the
// official MINAGRI plan — from the client app (yoguide's
// src/layout/spec.agrishow.ts) into expo-hub's booth pipeline via
// FixedBooths. The site is irregular (paired numbered strips, oddly-shaped
// halls, a livestock row), which doesn't fit the parametric Block grid model
// GenerateBooths otherwise uses, so its geometry — already measured and
// tested client-side — is ported once and reused as-is.
//
// The source plan uses its own independent 500x350, y-up world with the real
// main gate near (490,88). This package's convention is "origin = entrance
// gate centre" (see spec.go), so every ported coordinate is recentred by
// subtracting the source gate position — a pure translation that preserves
// all relative geometry.
//
// Zone ids are prefixed (AA/AB/AL/AH, vs. the source's A/B/L/H) because
// zoneColors in the admin handler is a global, non-expo-scoped map already
// keyed A..G for RITF.

const (
	agriSVGScale    = 0.3125
	agriGateOffsetX = 490.0 // source plan's GATES[0].x (real main gate)
	agriGateOffsetY = 88.0  // source plan's GATES[0].y
)

func agriWX(svgX float64) float64 { return svgX * agriSVGScale }
func agriWY(svgY float64) float64 { return 350 - svgY*agriSVGScale }

func agriTX(x float64) float64 { return x - agriGateOffsetX }
func agriTY(y float64) float64 { return y - agriGateOffsetY }

type agriStripX struct{ x0, mid, x1 float64 }

type agriGroup struct {
	sy0, sy1  float64
	rows      int
	firstWest int
	sum       int
}

var agriEastX = agriStripX{x0: 1237.5, mid: 1253.55, x1: 1269.6}
var agriWestX = agriStripX{x0: 1189.8, mid: 1206.7, x1: 1223.6}

var agriEastGroups = []agriGroup{
	{sy0: 210.9, sy1: 273.1, rows: 3, firstWest: 25, sum: 49},
	{sy0: 292.6, sy1: 354.8, rows: 3, firstWest: 28, sum: 49},
	{sy0: 375.6, sy1: 437.8, rows: 6, firstWest: 31, sum: 49},
	{sy0: 461.6, sy1: 523.8, rows: 6, firstWest: 37, sum: 49},
}

var agriWestGroups = []agriGroup{
	{sy0: 210.9, sy1: 273.1, rows: 3, firstWest: 64, sum: 127},
	{sy0: 292.6, sy1: 354.8, rows: 6, firstWest: 67, sum: 127},
	{sy0: 375.6, sy1: 437.8, rows: 6, firstWest: 73, sum: 127},
	{sy0: 461.6, sy1: 523.8, rows: 6, firstWest: 79, sum: 127},
}

// agriStripBooths ports stripBooths() from spec.agrishow.ts: each row of a
// strip is a pair of booths (a west sub-column ascending top-to-bottom and
// an east sub-column descending) whose printed numbers sum to a fixed
// constant per strip.
func agriStripBooths(x agriStripX, groups []agriGroup, zone string, out *[]FixedBooth) {
	wx0, wxm, wx1 := agriWX(x.x0), agriWX(x.mid), agriWX(x.x1)
	for _, g := range groups {
		h := (g.sy1 - g.sy0) / float64(g.rows)
		for i := 0; i < g.rows; i++ {
			y1 := agriWY(g.sy0 + h*float64(i))
			y0 := agriWY(g.sy0 + h*float64(i+1))
			ym := (y0 + y1) / 2
			westNum := g.firstWest + i
			eastNum := g.sum - westNum
			*out = append(*out, FixedBooth{
				Code: strconv.Itoa(westNum), Zone: zone,
				X0: agriTX(wx0), Y0: agriTY(y0), X1: agriTX(wxm), Y1: agriTY(y1),
				DoorX: agriTX(wx0), DoorY: agriTY(ym),
			})
			*out = append(*out, FixedBooth{
				Code: strconv.Itoa(eastNum), Zone: zone,
				X0: agriTX(wxm), Y0: agriTY(y0), X1: agriTX(wx1), Y1: agriTY(y1),
				DoorX: agriTX(wx1), DoorY: agriTY(ym),
			})
		}
	}
}

// agriLivestockBooths ports the 8 livestock stalls (SVG block
// 982.5..1093.3 x 213.1..246.2), numbered 85..92 west to east.
func agriLivestockBooths(out *[]FixedBooth) {
	const svgX0, svgX1 = 982.5, 1093.3
	const svgYTop, svgYBottom = 213.1, 246.2
	stallW := (svgX1 - svgX0) / 8
	for i := 0; i < 8; i++ {
		sx0 := svgX0 + stallW*float64(i)
		x0, x1 := agriWX(sx0), agriWX(sx0+stallW)
		y0, y1 := agriWY(svgYBottom), agriWY(svgYTop)
		doorX, doorY := agriWX(sx0+stallW/2), agriWY(svgYBottom)
		*out = append(*out, FixedBooth{
			Code: strconv.Itoa(85 + i), Zone: "AL",
			X0: agriTX(x0), Y0: agriTY(y0), X1: agriTX(x1), Y1: agriTY(y1),
			DoorX: agriTX(doorX), DoorY: agriTY(doorY),
		})
	}
}

type agriHall struct {
	code           string
	x0, y0, x1, y1 float64
	doorX, doorY   float64
}

// agriHalls are the halls / institutional buildings, measured off the plan
// directly in the source plan's world coordinates (no SVG conversion).
var agriHalls = []agriHall{
	{code: "1", x0: 429, y0: 153, x1: 443, y1: 163, doorX: 436, doorY: 153},
	{code: "2a", x0: 444, y0: 153, x1: 457, y1: 163, doorX: 450.5, doorY: 153},
	{code: "2b", x0: 456.9, y0: 145.1, x1: 465.9, y1: 153.1, doorX: 461.4, doorY: 145.1},
	{code: "3", x0: 458.1, y0: 136.7, x1: 467.1, y1: 144.7, doorX: 462.6, doorY: 136.7},
	{code: "4a", x0: 383.3, y0: 118.5, x1: 394.3, y1: 127, doorX: 388.8, doorY: 127},
	{code: "4b", x0: 401.9, y0: 107.2, x1: 457.2, y1: 127.8, doorX: 429.5, doorY: 127.8},
	{code: "5", x0: 373.47, y0: 118.5, x1: 383.3, y1: 126.97, doorX: 378.4, doorY: 126.97},
	{code: "6", x0: 367.5, y0: 138, x1: 375.5, y1: 146, doorX: 367.5, doorY: 142},
}

func agriHallBooths(out *[]FixedBooth) {
	for _, h := range agriHalls {
		*out = append(*out, FixedBooth{
			Code: h.code, Zone: "AH",
			X0: agriTX(h.x0), Y0: agriTY(h.y0), X1: agriTX(h.x1), Y1: agriTY(h.y1),
			DoorX: agriTX(h.doorX), DoorY: agriTY(h.doorY),
		})
	}
}

type agriDemoPlot struct {
	code           string
	x0, y0, x1, y1 float64
	doorX, doorY   float64
}

// agriDemoPlots are the 5 demonstration plots along the west-approach road.
// They're drawn on the MINAGRI plan but not numbered; the client keeps them as
// a POI. Here they're modelled as bookable stands (zone AD, codes D1..D5) so
// visitors can claim them from the map. Placed as small squares stepped along
// the plotted strip (128,123)->(111,99) in the source plan's y-up world.
var agriDemoPlots = []agriDemoPlot{
	{code: "D1", x0: 123.8, y0: 118.1, x1: 128.8, y1: 123.1, doorX: 126.3, doorY: 120.6},
	{code: "D2", x0: 120.4, y0: 113.3, x1: 125.4, y1: 118.3, doorX: 122.9, doorY: 115.8},
	{code: "D3", x0: 117.0, y0: 108.5, x1: 122.0, y1: 113.5, doorX: 119.5, doorY: 111.0},
	{code: "D4", x0: 113.6, y0: 103.7, x1: 118.6, y1: 108.7, doorX: 116.1, doorY: 106.2},
	{code: "D5", x0: 110.2, y0: 98.9, x1: 115.2, y1: 103.9, doorX: 112.7, doorY: 101.4},
}

func agriDemoBooths(out *[]FixedBooth) {
	for _, d := range agriDemoPlots {
		*out = append(*out, FixedBooth{
			Code: d.code, Zone: "AD",
			X0: agriTX(d.x0), Y0: agriTY(d.y0), X1: agriTX(d.x1), Y1: agriTY(d.y1),
			DoorX: agriTX(d.doorX), DoorY: agriTY(d.doorY),
		})
	}
}

// agriPath ports path() from spec.agrishow.ts: consecutive points become
// consecutive centreline segments.
func agriPath(pts ...[2]float64) [][2][2]float64 {
	out := make([][2][2]float64, 0, len(pts)-1)
	for i := 1; i < len(pts); i++ {
		out = append(out, [2][2]float64{pts[i-1], pts[i]})
	}
	return out
}

// agriCorridors ports CORRIDORS from spec.agrishow.ts verbatim (point lists
// copied as-is; only the recentring translation is new).
func agriCorridors() [][4]float64 {
	var raw [][2][2]float64
	add := func(pts ...[2]float64) { raw = append(raw, agriPath(pts...)...) }

	// main road, southwest gate -> east gate
	add([2]float64{77, 38}, [2]float64{99, 46}, [2]float64{123, 56}, [2]float64{147, 65}, [2]float64{180, 71}, [2]float64{227, 79},
		[2]float64{279, 86}, [2]float64{341, 89}, [2]float64{366, 88.6}, [2]float64{403, 88}, [2]float64{452, 87}, [2]float64{485, 89}, [2]float64{491, 88})
	// east side road heading north
	add([2]float64{485, 89}, [2]float64{480, 156}, [2]float64{471, 213}, [2]float64{465, 268}, [2]float64{462, 278})
	// north road along the top of the stand strips
	add([2]float64{462, 278}, [2]float64{456, 282}, [2]float64{436, 287}, [2]float64{415, 290}, [2]float64{389, 293}, [2]float64{366, 294})
	// mid link past the restaurant
	add([2]float64{399.5, 250}, [2]float64{442, 250}, [2]float64{457, 250}, [2]float64{471, 213})
	// stand aisles (west / center / east) + ties into the north road
	add([2]float64{368.5, 178}, [2]float64{368.5, 294}, [2]float64{366, 294})
	add([2]float64{384.5, 178}, [2]float64{384.5, 290}, [2]float64{389, 293})
	add([2]float64{399.5, 178}, [2]float64{399.5, 286}, [2]float64{389, 293})
	// south lane below the stand strips
	add([2]float64{368.5, 178}, [2]float64{384.5, 178}, [2]float64{399.5, 178}, [2]float64{430, 181}, [2]float64{461, 185}, [2]float64{480, 156})
	// wooden bridge across the stream
	add([2]float64{356, 239}, [2]float64{384.5, 239})
	// west stream bank walk
	add([2]float64{356, 183}, [2]float64{356, 294}, [2]float64{366, 294})
	// halls: vertical spine + lanes
	add([2]float64{366, 88.6}, [2]float64{366, 133}, [2]float64{366, 178})
	add([2]float64{366, 133}, [2]float64{395, 133}, [2]float64{430, 133}, [2]float64{460, 133}, [2]float64{480, 156})
	add([2]float64{420, 151}, [2]float64{477, 151}, [2]float64{480, 156})
	// livestock front lane + west livestock road
	add([2]float64{307, 271}, [2]float64{345, 271}, [2]float64{356, 271})
	add([2]float64{180, 255}, [2]float64{214, 258}, [2]float64{250, 262}, [2]float64{281, 266}, [2]float64{307, 271})
	// ceremony ground spur
	add([2]float64{294, 215}, [2]float64{294, 268.5})
	// finance aisle + tie up to the farm road
	add([2]float64{245, 157}, [2]float64{236, 209}, [2]float64{236, 258 + 22.0/9})
	add([2]float64{245, 157}, [2]float64{252, 142})
	// mechanization spur (starts exactly on the finance aisle)
	add([2]float64{242.75, 170}, [2]float64{290, 190})
	// farm road + its loop back to the main road
	add([2]float64{252, 142}, [2]float64{305, 161}, [2]float64{356, 160})
	add([2]float64{356, 160}, [2]float64{360, 135}, [2]float64{317, 105}, [2]float64{310, 101}, [2]float64{310, 87.5})
	// modern farm spur down to the main road
	add([2]float64{273, 120}, [2]float64{279, 86})
	// west approach road (west gate area)
	add([2]float64{9, 173}, [2]float64{109, 130}, [2]float64{147, 116}, [2]float64{152, 65.9})
	add([2]float64{109, 130}, [2]float64{107, 172}) // parking
	add([2]float64{128, 123}, [2]float64{111, 99})  // demonstration plots
	add([2]float64{9, 173}, [2]float64{17, 225})    // sericulture center
	// cross road: finance/ceremony area straight to the wooden bridge
	add([2]float64{236, 252}, [2]float64{248, 250}, [2]float64{265, 245}, [2]float64{328.7, 238.4}, [2]float64{356, 239})
	// refreshment + conference spurs
	add([2]float64{428, 226}, [2]float64{430, 250})
	add([2]float64{325, 215}, [2]float64{325, 241}, [2]float64{356, 239})

	out := make([][4]float64, len(raw))
	for i, seg := range raw {
		out[i] = [4]float64{agriTX(seg[0][0]), agriTY(seg[0][1]), agriTX(seg[1][0]), agriTY(seg[1][1])}
	}
	return out
}

// AgriSpec is the real AgriShow Mulindi Showground layout: 99 fixed booths
// (78 numbered strip stands, 8 livestock stalls, 8 halls, 5 demonstration
// plots), the real gates, POIs and corridors — everything the parametric
// Block model can't express.
func AgriSpec() Spec {
	var booths []FixedBooth
	agriStripBooths(agriEastX, agriEastGroups, "AA", &booths)
	agriStripBooths(agriWestX, agriWestGroups, "AB", &booths)
	agriLivestockBooths(&booths)
	agriHallBooths(&booths)
	agriDemoBooths(&booths)

	return Spec{
		Site: Rect{X0: -500, Y0: -98, X1: 20, Y1: 272},
		Gate: Gate{X: 0, Y: 0, HalfWidth: 10, Lanes: 4, LaneDepth: 8},
		POIs: []POI{
			{ID: "gate", Name: "Main Gate", Kind: "gate", X: agriTX(490), Y: agriTY(88)},
			{ID: "gate-west", Name: "West Gate", Kind: "gate", X: agriTX(77), Y: agriTY(38)},
			{ID: "wc-west", Name: "Toilets — West", Kind: "toilet", X: agriTX(317), Y: agriTY(96)},
			{ID: "wc-east", Name: "Toilets — East", Kind: "toilet", X: agriTX(457), Y: agriTY(273)},
			{ID: "info-hub", Name: "Information Hub", Kind: "info", X: agriTX(487), Y: agriTY(95)},
			{ID: "firstaid", Name: "First Aid", Kind: "firstaid", X: agriTX(300), Y: agriTY(213)},
			{ID: "exit-main", Name: "Main Gate Exit", Kind: "exit", X: agriTX(490), Y: agriTY(88)},
		},
		Corridors:   agriCorridors(),
		FixedBooths: booths,
	}
}

// AgriZones are the real AgriShow zones (MINAGRI plan): two numbered stand
// strips, the livestock row, and the halls/institutions cluster. Ids are
// prefixed AA/AB/AL/AH (vs. the source's A/B/L/H) so they can't collide with
// zoneColors, which is keyed A..G for RITF.
type AgriZoneDef struct {
	ID    string
	Name  string
	Color string
}

var AgriZones = []AgriZoneDef{
	{ID: "AA", Name: "Stands 7–42 (East strip)", Color: "#3f8f4f"},
	{ID: "AB", Name: "Stands 43–84 (West strip)", Color: "#7fa04c"},
	{ID: "AL", Name: "Livestock stalls 85–92", Color: "#c98a2d"},
	{ID: "AH", Name: "Halls & Institutions", Color: "#4f7fa3"},
	{ID: "AD", Name: "Demonstration Plots", Color: "#7d5ba6"},
}
