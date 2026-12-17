package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders paired water/sewage coverage bars per neighborhood with a
// loss marker, sorted by priority. Deterministic byte-for-byte.
func ChartSVG(places []Neighborhood) string {
	s, err := MapAtlas(places)
	if err != nil {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 120"><rect width="880" height="120" fill="#04141d"/></svg>` + "\n"
	}
	rs := append([]PlaceReport(nil), s.Reports...)
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].PriorityScore > rs[j].PriorityScore })
	h := 110 + len(rs)*58
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="Water and sewage coverage by neighborhood">`, h) + "\n")
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#04141d"/><text x="40" y="44" font-family="monospace" font-size="23" font-weight="700" fill="#e6fbff">ARA 1092 — Coverage by neighborhood (%%)</text>`, h) + "\n")
	b.WriteString(`<rect x="250" y="56" width="18" height="12" rx="4" fill="#35d3f4"/><text x="274" y="67" font-family="monospace" font-size="13" fill="#bfeefb">water</text><rect x="340" y="56" width="18" height="12" rx="4" fill="#2dd4bf"/><text x="364" y="67" font-family="monospace" font-size="13" fill="#bfeefb">sewage</text><line x1="470" y1="54" x2="470" y2="70" stroke="#fbbf24" stroke-width="4"/><text x="480" y="67" font-family="monospace" font-size="13" fill="#fde68a">losses</text>` + "\n")
	// scale 0..100% -> x 250..760
	for _, g := range []float64{0, 25, 50, 75, 100} {
		x := 250 + g/100*510
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="80" x2="%.1f" y2="%d" stroke="#35d3f4" stroke-dasharray="4 6" opacity="0.35"/><text x="%.1f" y="%d" font-family="monospace" font-size="12" fill="#7dd3fc">%.0f%%</text>`+"\n", x, x, h-24, x-12, h-8, g))
	}
	for i, r := range rs {
		y := 92 + i*58
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#d9f4fd">%s</text>`, y+24, r.Name))
		b.WriteString(fmt.Sprintf(`<rect x="250" y="%d" width="%.1f" height="15" rx="7" fill="#35d3f4"/>`, y, r.WaterPct/100*510))
		b.WriteString(fmt.Sprintf(`<rect x="250" y="%d" width="%.1f" height="15" rx="7" fill="#2dd4bf"/>`, y+20, r.SewagePct/100*510))
		lx := 250 + r.LossPct/100*510
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#fbbf24" stroke-width="4"/>`, lx, y-3, lx, y+38))
		b.WriteString(fmt.Sprintf(`<text x="772" y="%d" font-family="monospace" font-size="14" font-weight="700" fill="#ffffff">%.0f/%.0f</text>`+"\n", y+24, r.WaterPct, r.SewagePct))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
