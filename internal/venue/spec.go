// Package venue holds the editable floor-plan specification, the booth
// generator that derives booth rectangles from it, and the SVG scene
// renderer that paints the illustrated venue backdrop.
//
// All dimensions are metres. Origin = entrance gate centre, x grows east,
// y grows north. SVG output flips y (svgY = -worldY) so north is up.
package venue

import (
	"encoding/json"
	"fmt"
)

// maxFixedBooths caps how many pre-computed booths a spec may carry — mirrors
// the Blocks/POIs/Corridors caps below, protecting the DB and SVG the same way.
const maxFixedBooths = 500

// Rect is an axis-aligned rectangle in world metres (y0 south, y1 north).
type Rect struct {
	X0 float64 `json:"x0"`
	Y0 float64 `json:"y0"`
	X1 float64 `json:"x1"`
	Y1 float64 `json:"y1"`
}

type Gate struct {
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	HalfWidth float64 `json:"halfWidth"`
	Lanes     int     `json:"lanes"`
	LaneDepth float64 `json:"laneDepth"`
}

type Loop struct {
	West  float64 `json:"west"`
	East  float64 `json:"east"`
	South float64 `json:"south"`
	North float64 `json:"north"`
	Width float64 `json:"width"`
}

// Block describes one rectangular band of booths belonging to a zone.
type Block struct {
	Zone      string  `json:"zone"`
	X0        float64 `json:"x0"`
	Y0        float64 `json:"y0"`
	X1        float64 `json:"x1"`
	Y1        float64 `json:"y1"`
	BoothW    float64 `json:"boothW"`         // booth width along the row
	BoothD    float64 `json:"boothD"`         // booth depth
	Rows      string  `json:"rows"`           // "double" = back-to-back pairs, "single"
	RowAisle  float64 `json:"rowAisle"`       // aisle between rows
	RunBooths int     `json:"runBooths"`      // booths per run before a sub-aisle
	SubAisle  float64 `json:"subAisle"`       // width of sub-aisles
	Orient    string  `json:"orient"`         // "h" = rows run east-west, "v" = north-south
	Face      int     `json:"face,omitempty"` // door side for single rows: 1 or -1 (default -1)
}

type POI struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Kind string  `json:"kind"` // info|toilet|firstaid|exit|gate|food|arena|cafe|parking
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

// FixedBooth is a pre-computed booth rectangle that bypasses the Block grid
// algorithm entirely. Some venues (AgriShow's Mulindi ground) are irregular —
// paired strips, oddly-shaped halls, a livestock row — and don't fit the
// parametric row/column model that GenerateBooths derives from Blocks. A
// FixedBooth carries exactly the geometry a Block would have produced, so it
// flows through the same booth pipeline (ApplyBooths, the admin plan editor,
// the public map) without every consumer needing to know where it came from.
type FixedBooth struct {
	Code  string  `json:"code"`
	Zone  string  `json:"zone"`
	X0    float64 `json:"x0"`
	Y0    float64 `json:"y0"`
	X1    float64 `json:"x1"`
	Y1    float64 `json:"y1"`
	DoorX float64 `json:"doorX"`
	DoorY float64 `json:"doorY"`
}

// Spec is the complete editable floor plan. It is persisted as JSONB and
// regenerating booths from it is idempotent (booth codes are stable).
type Spec struct {
	Site        Rect         `json:"site"`
	Gate        Gate         `json:"gate"`
	Plaza       Rect         `json:"plaza"`
	Parking     Rect         `json:"parking"`
	Gardens     []Rect       `json:"gardens"`
	Loop        Loop         `json:"loop"`
	CrossY      float64      `json:"crossY"`
	SpineX      float64      `json:"spineX"`
	FoodCourt   Rect         `json:"foodCourt"`
	Arena       Rect         `json:"arena"`
	AdminBld    Rect         `json:"adminBld"`
	Blocks      []Block      `json:"blocks"`
	FixedBooths []FixedBooth `json:"fixedBooths,omitempty"`
	POIs        []POI        `json:"pois"`
	Corridors   [][4]float64 `json:"corridors"` // x0,y0,x1,y1 centrelines
}

// ParseSpec decodes and lightly validates a JSON spec.
func ParseSpec(raw []byte) (Spec, error) {
	var s Spec
	if err := json.Unmarshal(raw, &s); err != nil {
		return Spec{}, err
	}
	return s, nil
}

// Validate sanity-checks the spec so a bad edit can't wedge the renderer or
// flood the booths table.
func (s Spec) Validate() error {
	sw, sh := s.Site.X1-s.Site.X0, s.Site.Y1-s.Site.Y0
	if sw < 50 || sh < 50 {
		return fmt.Errorf("site must be at least 50 × 50 m")
	}
	if sw > 5000 || sh > 5000 {
		return fmt.Errorf("site too large (max 5000 m per side)")
	}
	if s.Gate.Lanes < 1 || s.Gate.Lanes > 40 {
		return fmt.Errorf("gate lanes must be 1–40")
	}
	if len(s.Blocks) > 100 {
		return fmt.Errorf("too many zone blocks (max 100)")
	}
	if len(s.POIs) > 100 {
		return fmt.Errorf("too many POIs (max 100)")
	}
	if len(s.Corridors) > 200 {
		return fmt.Errorf("too many corridors (max 200)")
	}
	if len(s.Gardens) > 50 {
		return fmt.Errorf("too many gardens (max 50)")
	}
	if len(s.FixedBooths) > maxFixedBooths {
		return fmt.Errorf("too many fixed booths (max %d)", maxFixedBooths)
	}
	seenCode := make(map[string]bool, len(s.FixedBooths))
	for i, fb := range s.FixedBooths {
		n := i + 1
		if fb.Code == "" {
			return fmt.Errorf("fixed booth %d: code is required", n)
		}
		if seenCode[fb.Code] {
			return fmt.Errorf("fixed booth %d: duplicate code %q", n, fb.Code)
		}
		seenCode[fb.Code] = true
		if fb.Zone == "" {
			return fmt.Errorf("fixed booth %d (%s): zone is required", n, fb.Code)
		}
		if fb.X1 <= fb.X0 || fb.Y1 <= fb.Y0 {
			return fmt.Errorf("fixed booth %d (%s): x1/y1 must exceed x0/y0", n, fb.Code)
		}
	}
	for i, b := range s.Blocks {
		n := i + 1
		if b.Zone == "" {
			return fmt.Errorf("block %d: zone is required", n)
		}
		if b.Rows != "double" && b.Rows != "single" {
			return fmt.Errorf("block %d (%s): rows must be double or single", n, b.Zone)
		}
		if b.Orient != "h" && b.Orient != "v" {
			return fmt.Errorf("block %d (%s): orient must be h or v", n, b.Zone)
		}
		if b.BoothW < 1 || b.BoothW > 60 || b.BoothD < 1 || b.BoothD > 60 {
			return fmt.Errorf("block %d (%s): booth size must be 1–60 m", n, b.Zone)
		}
		if b.X1 <= b.X0 || b.Y1 <= b.Y0 {
			return fmt.Errorf("block %d (%s): x1/y1 must exceed x0/y0", n, b.Zone)
		}
		if b.RowAisle < 0 || b.SubAisle < 0 {
			return fmt.Errorf("block %d (%s): aisles cannot be negative", n, b.Zone)
		}
		if b.RunBooths < 1 {
			return fmt.Errorf("block %d (%s): run booths must be at least 1", n, b.Zone)
		}
		if b.Face != 0 && b.Face != 1 && b.Face != -1 {
			return fmt.Errorf("block %d (%s): face must be 1 or -1", n, b.Zone)
		}
	}
	return nil
}

func pav(x0, x1, y0 float64) Block {
	return Block{
		Zone: "A", X0: x0, Y0: y0, X1: x1, Y1: y0 + 6,
		BoothW: 6, BoothD: 6, Rows: "single",
		RowAisle: 0, RunBooths: 99, SubAisle: 0, Orient: "h",
	}
}

// BlankSpec is the starting canvas for an expo without a saved floor plan:
// bare grounds with a gate and plaza, no booth blocks. Admins draw the real
// plan in /admin/floorplan.
func BlankSpec() Spec {
	return Spec{
		Site:    Rect{-100, -5, 100, 120},
		Gate:    Gate{X: 0, Y: 0, HalfWidth: 12, Lanes: 6, LaneDepth: 10},
		Plaza:   Rect{-20, 10, 20, 40},
		Parking: Rect{-70, -40, 70, -12},
		Loop:    Loop{West: -80, East: 80, South: 48, North: 100, Width: 6},
		CrossY:  74,
		SpineX:  0,
		POIs: []POI{
			{ID: "gate", Name: "Main Entrance", Kind: "gate", X: 0, Y: 0},
			{ID: "parking", Name: "Visitor Parking", Kind: "parking", X: 0, Y: -26},
		},
	}
}

// DefaultSpec is the RITF Gikondo grounds layout ported from the
// ExpoMaps reference design.
func DefaultSpec() Spec {
	const (
		loopWest  = -113.0
		loopEast  = 113.0
		loopSouth = 60.0
		loopNorth = 124.0
		crossY    = 96.0
		spineX    = 0.0
	)
	return Spec{
		Site:    Rect{-160, -5, 160, 156},
		Gate:    Gate{X: 0, Y: 0, HalfWidth: 15, Lanes: 8, LaneDepth: 12},
		Plaza:   Rect{-25, 12, 25, 52},
		Parking: Rect{-95, -46, 95, -14},
		Gardens: []Rect{
			{-152, 4, -122, 50},
			{122, 4, 152, 50},
			{-25, 54, 25, 58},
			{-152, 128, -122, 152},
			{122, 128, 152, 152},
		},
		Loop:      Loop{West: loopWest, East: loopEast, South: loopSouth, North: loopNorth, Width: 6},
		CrossY:    crossY,
		SpineX:    spineX,
		FoodCourt: Rect{-30, 102, 30, 118},
		Arena:     Rect{-80, 131, -10, 151},
		AdminBld:  Rect{10, 131, 80, 151},
		Blocks: []Block{
			// A — Country Pavilions: six 6 m pavilion strips
			pav(-105, -35, 14), pav(-105, -35, 29), pav(-105, -35, 44),
			pav(35, 105, 14), pav(35, 105, 29), pav(35, 105, 44),
			// B — Manufacturing & Industry
			{Zone: "B", X0: -105, Y0: 66, X1: -9, Y1: 92, BoothW: 3, BoothD: 3, Rows: "double", RowAisle: 4, RunBooths: 10, SubAisle: 3, Orient: "h"},
			// C — SMEs & Made in Rwanda
			{Zone: "C", X0: 9, Y0: 66, X1: 105, Y1: 92, BoothW: 3, BoothD: 3, Rows: "double", RowAisle: 4, RunBooths: 10, SubAisle: 3, Orient: "h"},
			// D — Agriculture & Agro-processing
			{Zone: "D", X0: -105, Y0: 102, X1: -34, Y1: 118, BoothW: 3, BoothD: 3, Rows: "double", RowAisle: 4, RunBooths: 11, SubAisle: 3, Orient: "h"},
			// E — Services & Fintech
			{Zone: "E", X0: 34, Y0: 102, X1: 105, Y1: 118, BoothW: 3, BoothD: 3, Rows: "double", RowAisle: 4, RunBooths: 11, SubAisle: 3, Orient: "h"},
			// F — International Exhibitors (vertical strip, east)
			{Zone: "F", X0: 120, Y0: 66, X1: 126, Y1: 120, BoothW: 3, BoothD: 3, Rows: "double", RowAisle: 0, RunBooths: 18, SubAisle: 0, Orient: "v"},
			// G — Government & Institutions (vertical strip, west)
			{Zone: "G", X0: -126, Y0: 66, X1: -120, Y1: 120, BoothW: 6, BoothD: 6, Rows: "single", RowAisle: 0, RunBooths: 99, SubAisle: 0, Orient: "v", Face: 1},
		},
		POIs: []POI{
			{ID: "gate", Name: "Main Entrance", Kind: "gate", X: 0, Y: 0},
			{ID: "parking", Name: "Visitor Parking", Kind: "parking", X: 0, Y: -30},
			{ID: "info", Name: "Info Desk", Kind: "info", X: 10, Y: 32},
			{ID: "cafe-w", Name: "Café Ikawa", Kind: "cafe", X: -60, Y: 55},
			{ID: "cafe-e", Name: "Café Urwibutso", Kind: "cafe", X: 60, Y: 55},
			{ID: "cafe-n", Name: "Juice & Brochettes", Kind: "cafe", X: -70, Y: 99},
			{ID: "wc-sw", Name: "Toilets SW", Kind: "toilet", X: -140, Y: 60},
			{ID: "wc-se", Name: "Toilets SE", Kind: "toilet", X: 140, Y: 60},
			{ID: "wc-nw", Name: "Toilets NW", Kind: "toilet", X: -140, Y: 96},
			{ID: "wc-ne", Name: "Toilets NE", Kind: "toilet", X: 140, Y: 96},
			{ID: "aid", Name: "First Aid", Kind: "firstaid", X: -30, Y: 8},
			{ID: "exit-w", Name: "Emergency Exit W", Kind: "exit", X: -160, Y: 96},
			{ID: "exit-e", Name: "Emergency Exit E", Kind: "exit", X: 160, Y: 96},
			{ID: "exit-n", Name: "Emergency Exit N", Kind: "exit", X: 0, Y: 156},
			{ID: "food", Name: "Food Court", Kind: "food", X: 0, Y: 110},
			{ID: "arena", Name: "Events Arena", Kind: "arena", X: -45, Y: 141},
		},
		Corridors: [][4]float64{
			// spine: gate → plaza → avenue → north emergency exit
			{spineX, 0, spineX, 156},
			// loop boulevard ring (sides extended south to serve Zone A aisles)
			{loopWest, 11, loopWest, loopNorth},
			{loopEast, 11, loopEast, loopNorth},
			{loopWest, loopSouth, loopEast, loopSouth},
			{loopWest, loopNorth, loopEast, loopNorth},
			// Zone A pavilion aisles
			{loopWest, 11, loopEast, 11},
			{loopWest, 26, loopEast, 26},
			{loopWest, 41, loopEast, 41},
			// B/C row aisles
			{loopWest, 74, loopEast, 74},
			{loopWest, 84, loopEast, 84},
			// main cross aisle, extended to emergency exits
			{-160, crossY, 160, crossY},
			// D/E row aisle (skips the food court)
			{loopWest, 110, -32, 110},
			{32, 110, loopEast, 110},
			// food court perimeter connectors
			{-32, crossY, -32, loopNorth},
			{32, crossY, 32, loopNorth},
			// arena / admin door links
			{-45, loopNorth, -45, 131},
			{45, loopNorth, 45, 131},
			// F strip service corridor (east side, ties into cross aisle)
			{128, loopSouth, 128, loopNorth},
		},
	}
}
