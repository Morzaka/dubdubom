package main

import (
	"fmt"
	"html/template"
	"strings"
)

// stairsSVG draws the oak staircase of the home page. The near side is a flat
// profile; depth runs up and to the left, so treads and risers are visible.
func stairsSVG() template.HTML {
	const (
		n, tread, rise = 8, 58, 40
		x0, y0         = 110, 520
		dx, dy         = -46, -26
		right, railH   = 760, 92
	)
	var s strings.Builder
	poly := func(fill string, pts ...int) {
		s.WriteString(`<polygon fill="` + fill + `" points="`)
		for i := 0; i < len(pts); i += 2 {
			fmt.Fprintf(&s, "%d,%d ", pts[i], pts[i+1])
		}
		s.WriteString(`"/>`)
	}
	rect := func(fill string, x, y, w, h int) {
		fmt.Fprintf(&s, `<rect fill="%s" x="%d" y="%d" width="%d" height="%d"/>`, fill, x, y, w, h)
	}
	topX, topY := x0+n*tread, y0-n*rise

	s.WriteString(`<svg viewBox="0 0 760 600" preserveAspectRatio="xMidYMax slice" role="img" aria-label="Малюнок: дубові сходи з поручнем і двері на верхньому поверсі">`)
	rect("#f3d9ac", 0, 0, 760, 600)
	poly("#f9e8c8", 250, 0, 470, 0, 190, 494, 0, 494, 0, 440) // light from a window
	rect("#8a5424", 0, y0+dy, 760, 600)
	for i := range 5 {
		rect("#7a481d", 0, y0+dy+14+i*19, 760, 2)
	}
	// door on the upper floor
	dX, dH := topX+44, 158
	dY := topY + dy - dH
	rect("#6d3f19", dX-9, dY-9, 108, dH+9)
	rect("#b8752f", dX, dY, 90, dH)
	rect("#cf8f45", dX+12, dY+14, 66, 56)
	rect("#cf8f45", dX+12, dY+84, 66, 58)
	rect("#a4642a", dX+12, dY+14, 66, 4)
	rect("#a4642a", dX+12, dY+84, 66, 4)
	fmt.Fprintf(&s, `<circle cx="%d" cy="%d" r="4.5" fill="#1b2f5b"/>`, dX+82, dY+80)
	// upper floor
	poly("#dba55c", topX, topY, topX+dx, topY+dy, right, topY+dy, right, topY)

	profile := []int{x0, y0}
	for i := range n {
		x, y := x0+i*tread, y0-i*rise
		poly("#fff8ea", x, y, x, y-rise, x+dx, y-rise+dy, x+dx, y+dy)
		if i < n-1 {
			poly("#e2ae66", x, y-rise, x+tread, y-rise, x+tread+dx, y-rise+dy, x+dx, y-rise+dy)
		}
		profile = append(profile, x, y-rise, x+tread, y-rise)
	}
	profile = append(profile, right, topY, right, topY+64, topX+30, topY+64, x0+120, y0)
	poly("#a7672b", profile...)
	poly("#8a5424", right, topY+48, right, topY+64, topX+30, topY+64, x0+120, y0, x0+96, y0, topX+24, topY+48)
	for i := range n {
		x, y := x0+i*tread, y0-(i+1)*rise
		rect("#c98943", x-7, y, tread+7, 8)
		for _, off := range []int{12, 41} {
			rect("#fff8ea", x+off, y-railH+18-off*rise/tread, 7, railH-18+off*rise/tread)
		}
	}
	for x := topX + 34; x < right; x += 29 {
		rect("#fff8ea", x, topY-railH-10, 7, railH+10)
	}
	// handrail and newel posts
	ry := func(x int) int { return y0 - rise - railH + 16 - (x-x0)*rise/tread }
	poly("#6d3f19", x0-8, ry(x0-8), topX+10, ry(topX+10), topX+10, ry(topX+10)+15, x0-8, ry(x0-8)+15)
	rect("#6d3f19", topX, topY-railH-22, right-topX, 14)
	for _, p := range [][2]int{{x0 - 12, y0}, {topX + 2, topY}} {
		top := p[1] - rise - railH - 4
		if p[1] == topY {
			top = topY - railH - 36
		}
		rect("#7a481d", p[0], top, 20, p[1]-top)
		rect("#a7672b", p[0], top, 6, p[1]-top)
		rect("#6d3f19", p[0]-4, top-8, 28, 9)
	}
	s.WriteString(`</svg>`)
	return template.HTML(s.String())
}
