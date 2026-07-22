package venue

import (
	_ "embed"
	"fmt"
	"strings"
)

// ritf-base.svg is the official PSF vector site plan (pdftocairo output of
// "Expos Map 2026.pdf") — the EXACT same artwork the public yoguide app
// renders to visitors (copied from yoguide's src/venue/ritf-base.svg).
// RitfScene embeds it as the RITF backdrop so the CMS floor plan and the
// public map show the real Gikondo plan, not the old procedural Scene()
// illustration.
//
//go:embed ritf-base.svg
var ritfBaseSVG string

// RitfScene returns the RITF backdrop: everything inside the base SVG's root
// element, clipped to the drawn site (the page furniture — PSF/FSP logos,
// title, KEY legend — falls outside pt 6..834 x 126..441) and wrapped in a
// transform that lands the page's native pt coordinates (y-down) in
// expo-hub's gate-origin screen space.
//
// Mapping: yoguide's world = S*pt_x, S*(595.276-pt_y) with S = 500/841.89
// (y-up). RitfSpec then recentres on the main gate (pt 52,356 → ritfTX/TY)
// and the renderer flips y-up→y-down via Y(y)=-y. Composing those:
//
//	screen_x = S*pt_x - gateWX
//	screen_y = S*pt_y + (gateWY - S*595.276)
//
// which is exactly `translate(-gateWX, gateWY-S*595.276) scale(S)`. This
// keeps the embedded artwork aligned with the booth tiles, which are drawn
// from the same recentred coordinates.
func RitfScene(title string) string {
	inner := ""
	if open := strings.Index(ritfBaseSVG, "<svg"); open >= 0 {
		if gt := strings.Index(ritfBaseSVG[open:], ">"); gt >= 0 {
			if end := strings.LastIndex(ritfBaseSVG, "</svg>"); end > open+gt {
				inner = ritfBaseSVG[open+gt+1 : end]
			}
		}
	}
	titleEl := ""
	if title != "" {
		titleEl = fmt.Sprintf(
			`<text x="%.1f" y="%.1f" font-size="7" fill="#526159" font-weight="900" letter-spacing="1.1">%s</text>`,
			ritfTX(4), -ritfTY(ritfWY(120)), esc(title))
	}
	return fmt.Sprintf(
		`<defs><clipPath id="v-ritf-clip"><rect x="6" y="126" width="828" height="315"/></clipPath></defs>`+
			`<g id="v-plan" transform="translate(%.4f,%.4f) scale(%.6f)"><g clip-path="url(#v-ritf-clip)">%s</g></g>`,
		-ritfWX(52), ritfWY(356)-ritfS*ritfPageH, ritfS, inner) + titleEl
}
