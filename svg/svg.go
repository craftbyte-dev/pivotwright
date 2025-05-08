// Package svg writes the drawings pivotwright makes: plans of a machine in its field and
// charts of the water landing against the soil taking it in.
package svg

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
)

// Doc is an SVG drawing being built.
type Doc struct {
	W, H float64
	b    strings.Builder
}

// New starts a drawing of the given size in pixels, with a white ground.
func New(w, h float64) *Doc {
	d := &Doc{W: w, H: h}
	fmt.Fprintf(&d.b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" font-family="sans-serif" font-size="12">`+"\n", f(w), f(h), f(w), f(h))
	fmt.Fprintf(&d.b, `<rect width="%s" height="%s" fill="white"/>`+"\n", f(w), f(h))
	return d
}

// f writes a coordinate to two decimals without trailing zeros.
func f(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

// Style is how a shape is drawn.
type Style struct {
	Stroke string
	Width  float64
	Fill   string
	Dash   string
}

func (s Style) attrs() string {
	var b strings.Builder
	stroke := s.Stroke
	if stroke == "" {
		stroke = "none"
	}
	fill := s.Fill
	if fill == "" {
		fill = "none"
	}
	fmt.Fprintf(&b, ` stroke="%s" fill="%s"`, stroke, fill)
	if s.Width > 0 {
		fmt.Fprintf(&b, ` stroke-width="%s"`, f(s.Width))
	}
	if s.Dash != "" {
		fmt.Fprintf(&b, ` stroke-dasharray="%s"`, s.Dash)
	}
	return b.String()
}

// Line draws a straight line.
func (d *Doc) Line(x1, y1, x2, y2 float64, s Style) {
	fmt.Fprintf(&d.b, `<line x1="%s" y1="%s" x2="%s" y2="%s"%s/>`+"\n", f(x1), f(y1), f(x2), f(y2), s.attrs())
}

// Circle draws a circle.
func (d *Doc) Circle(cx, cy, r float64, s Style) {
	fmt.Fprintf(&d.b, `<circle cx="%s" cy="%s" r="%s"%s/>`+"\n", f(cx), f(cy), f(r), s.attrs())
}

// Poly draws a polyline, closed into a polygon when `closed`.
func (d *Doc) Poly(xs, ys []float64, closed bool, s Style) {
	pts := make([]string, len(xs))
	for i := range xs {
		pts[i] = f(xs[i]) + "," + f(ys[i])
	}
	tag := "polyline"
	if closed {
		tag = "polygon"
	}
	fmt.Fprintf(&d.b, `<%s points="%s"%s/>`+"\n", tag, strings.Join(pts, " "), s.attrs())
}

// Arc draws a circular arc about (cx, cy) of radius r, clockwise on screen from angle a0
// to a1, the angles being compass bearings with up as north.
func (d *Doc) Arc(cx, cy, r, a0, a1 float64, s Style) {
	sweep := a1 - a0
	for sweep <= 0 {
		sweep += 360
	}
	if sweep >= 359.999 {
		d.Circle(cx, cy, r, s)
		return
	}
	x0, y0 := cx+r*math.Sin(a0*math.Pi/180), cy-r*math.Cos(a0*math.Pi/180)
	x1, y1 := cx+r*math.Sin(a1*math.Pi/180), cy-r*math.Cos(a1*math.Pi/180)
	large := 0
	if sweep > 180 {
		large = 1
	}
	fmt.Fprintf(&d.b, `<path d="M %s %s A %s %s 0 %d 1 %s %s"%s/>`+"\n", f(x0), f(y0), f(r), f(r), large, f(x1), f(y1), s.attrs())
}

// Wedge draws a slice of a circle from its centre, clockwise from bearing a0 to a1.
func (d *Doc) Wedge(cx, cy, r, a0, a1 float64, s Style) {
	sweep := a1 - a0
	for sweep <= 0 {
		sweep += 360
	}
	x0, y0 := cx+r*math.Sin(a0*math.Pi/180), cy-r*math.Cos(a0*math.Pi/180)
	x1, y1 := cx+r*math.Sin(a1*math.Pi/180), cy-r*math.Cos(a1*math.Pi/180)
	large := 0
	if sweep > 180 {
		large = 1
	}
	fmt.Fprintf(&d.b, `<path d="M %s %s L %s %s A %s %s 0 %d 1 %s %s Z"%s/>`+"\n", f(cx), f(cy), f(x0), f(y0), f(r), f(r), large, f(x1), f(y1), s.attrs())
}

// Text writes a label; anchor is start, middle or end.
func (d *Doc) Text(x, y float64, anchor, text string) {
	fmt.Fprintf(&d.b, `<text x="%s" y="%s" text-anchor="%s">%s</text>`+"\n", f(x), f(y), anchor, html.EscapeString(text))
}

// String closes the drawing and returns it.
func (d *Doc) String() string { return d.b.String() + "</svg>\n" }
