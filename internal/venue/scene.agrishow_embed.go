package venue

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
)

// agrishow-base.svg is the official MINAGRI Mulindi vector site plan — the
// EXACT same artwork the public yoguide app renders to visitors (copied from
// yoguide's src/venue/agrishow-base.svg). AgriScene embeds it as the AgriShow
// backdrop so the CMS floor plan and the public map show the real plan, not
// the procedural Scene() illustration used for RITF.
//
//go:embed agrishow-base.svg
var agriBaseSVG string

// Drops Inkscape/Sodipodi editor attributes — their namespace prefixes are
// declared on the root <svg> we slice away, so leaving them on the fragment
// would make it non-namespaced. Mirrors yoguide's scene.agrishow.ts regex.
var agriEditorAttr = regexp.MustCompile(`\s(?:inkscape|sodipodi):[a-z-]+="[^"]*"`)

// AgriScene returns the AgriShow backdrop: the base map's <defs> + base-map
// group lifted verbatim from agrishow-base.svg, wrapped in a transform that
// lands the plan's native 1600x1120 (y-down) coordinates in expo-hub's
// gate-origin screen space.
//
// Mapping: yoguide's world = 0.3125*svg (y-up, 500x350). AgriSpec then
// recentres every coordinate on the main gate — world_x-490, world_y-88 (see
// agriTX/agriTY in spec.agrishow.go) — and the renderer flips y-up→y-down via
// Y(y)=-y. Composing those:
//
//	screen_x = 0.3125*svg_x - 490
//	screen_y = 0.3125*svg_y - 262   (262 = 350 - 88)
//
// which is exactly `translate(-490,-262) scale(0.3125)`. This keeps the
// embedded artwork aligned with the booth tiles, which are drawn from the
// same recentred coordinates.
func AgriScene(title string) string {
	defs := ""
	if di := strings.Index(agriBaseSVG, `<defs id="map-definitions"`); di >= 0 {
		if de := strings.Index(agriBaseSVG, "</defs>"); de > di {
			defs = agriBaseSVG[di : de+len("</defs>")]
		}
	}
	base := ""
	if bi := strings.Index(agriBaseSVG, `<g id="base-map"`); bi >= 0 {
		if be := strings.Index(agriBaseSVG, `<g id="zone-hit-areas"`); be > bi {
			base = agriEditorAttr.ReplaceAllString(agriBaseSVG[bi:be], "")
		}
	}
	titleEl := ""
	if title != "" {
		// Small corner label just inside the viewBox top-left, styled like
		// Scene()'s title. AgriShow greens rather than RITF's slate.
		titleEl = fmt.Sprintf(
			`<text x="-505" y="-272" font-size="9" fill="#3f6f4f" font-weight="900" letter-spacing="1.1">%s</text>`,
			esc(title))
	}
	return `<g id="v-plan" transform="translate(-490,-262) scale(0.3125)">` + defs + base + `</g>` + titleEl
}
