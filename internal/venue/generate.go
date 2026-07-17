package venue

import (
	"fmt"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

const eps = 1e-6

type band struct {
	lo, hi float64
	facing int // -1 = door on lo edge, 1 = door on hi edge
}

// GenerateBooths derives every booth rectangle from the spec. Codes are
// stable ("B-3-12" = zone B, row 3, booth 12) so regeneration upserts
// cleanly: same code → same booth, geometry refreshed, status preserved.
func GenerateBooths(s Spec) []domain.Booth {
	var out []domain.Booth
	rowByZone := map[string]int{}
	for _, b := range s.Blocks {
		row := rowByZone[b.Zone]
		if row == 0 {
			row = 1
		}
		rowByZone[b.Zone] = blockBooths(b, row, &out)
	}
	for _, fb := range s.FixedBooths {
		out = append(out, domain.Booth{
			Code:   fb.Code,
			ZoneID: fb.Zone,
			X0:     fb.X0, Y0: fb.Y0, X1: fb.X1, Y1: fb.Y1,
			DoorX:  fb.DoorX,
			DoorY:  fb.DoorY,
			Status: "available",
		})
	}
	return out
}

func blockBooths(b Block, startRow int, out *[]domain.Booth) int {
	var along, across [2]float64
	if b.Orient == "h" {
		along = [2]float64{b.X0, b.X1}
		across = [2]float64{b.Y0, b.Y1}
	} else {
		along = [2]float64{b.Y0, b.Y1}
		across = [2]float64{b.X0, b.X1}
	}
	if b.BoothW <= 0 || b.BoothD <= 0 {
		return startRow
	}

	// booth positions along the row, leaving sub-aisle gaps between runs
	var slots []float64
	cursor, inRun := along[0], 0
	for cursor+b.BoothW <= along[1]+eps {
		slots = append(slots, cursor)
		cursor += b.BoothW
		inRun++
		if inRun == b.RunBooths && b.SubAisle > 0 {
			cursor += b.SubAisle
			inRun = 0
		}
	}

	// row bands across the block: double rows are back-to-back pairs
	var bands []band
	a := across[0]
	for a+b.BoothD <= across[1]+eps {
		if b.Rows == "double" {
			if a+2*b.BoothD > across[1]+eps {
				break
			}
			bands = append(bands, band{a, a + b.BoothD, -1}, band{a + b.BoothD, a + 2 * b.BoothD, 1})
			a += 2*b.BoothD + b.RowAisle
		} else {
			face := b.Face
			if face == 0 {
				face = -1
			}
			bands = append(bands, band{a, a + b.BoothD, face})
			a += b.BoothD + b.RowAisle
			if b.RowAisle == 0 {
				break
			}
		}
	}

	row := startRow
	for _, bd := range bands {
		for n, s := range slots {
			var x0, y0, x1, y1, doorX, doorY float64
			doorAcross := bd.lo
			if bd.facing == 1 {
				doorAcross = bd.hi
			}
			if b.Orient == "h" {
				x0, y0, x1, y1 = s, bd.lo, s+b.BoothW, bd.hi
				doorX, doorY = s+b.BoothW/2, doorAcross
			} else {
				x0, y0, x1, y1 = bd.lo, s, bd.hi, s+b.BoothW
				doorX, doorY = doorAcross, s+b.BoothW/2
			}
			*out = append(*out, domain.Booth{
				Code:    fmt.Sprintf("%s-%d-%d", b.Zone, row, n+1),
				ZoneID:  b.Zone,
				RowNum:  row,
				SeatNum: n + 1,
				X0:      x0, Y0: y0, X1: x1, Y1: y1,
				DoorX:  doorX,
				DoorY:  doorY,
				Status: "available",
			})
		}
		row++
	}
	return row
}
