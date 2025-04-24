package svg

import (
	"math"
	"strconv"
)

// Series is one line on a chart.
type Series struct {
	Name   string
	Colour string
	X, Y   []float64
	Fill   bool // shade under the line
}

// Chart is a line chart of one or more series against shared axes.
type Chart struct {
	Title          string
	XLabel, YLabel string
	Series         []Series
}

// nice is a round tick step giving about n ticks over a span.
func nice(span float64, n int) float64 {
	if !(span > 0) {
		return 1
	}
	raw := span / float64(n)
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if m*mag >= raw {
			return m * mag
		}
	}
	return 10 * mag
}

// Draw makes the chart.
func (c Chart) Draw() string {
	const w, h, left, right, top, bottom = 640.0, 400.0, 60.0, 20.0, 40.0, 50.0
	maxX, maxY := 0.0, 0.0
	for _, s := range c.Series {
		for i := range s.X {
			maxX, maxY = math.Max(maxX, s.X[i]), math.Max(maxY, s.Y[i])
		}
	}
	xs, ys := nice(maxX, 6), nice(maxY, 5)
	maxX, maxY = math.Ceil(maxX/xs)*xs, math.Ceil(maxY/ys)*ys
	if maxX == 0 {
		maxX = 1
	}
	if maxY == 0 {
		maxY = 1
	}
	px := func(x float64) float64 { return left + x/maxX*(w-left-right) }
	py := func(y float64) float64 { return h - bottom - y/maxY*(h-top-bottom) }
	d := New(w, h)
	d.Text(w/2, 22, "middle", c.Title)
	grid := Style{Stroke: "#e2e2e2", Width: 1}
	for x := 0.0; x <= maxX+xs/2; x += xs {
		d.Line(px(x), py(0), px(x), py(maxY), grid)
		d.Text(px(x), h-bottom+16, "middle", strconv.FormatFloat(x, 'f', -1, 64))
	}
	for y := 0.0; y <= maxY+ys/2; y += ys {
		d.Line(px(0), py(y), px(maxX), py(y), grid)
		d.Text(left-6, py(y)+4, "end", strconv.FormatFloat(y, 'f', -1, 64))
	}
	axis := Style{Stroke: "#222", Width: 1.2}
	d.Line(px(0), py(0), px(maxX), py(0), axis)
	d.Line(px(0), py(0), px(0), py(maxY), axis)
	d.Text(w/2, h-10, "middle", c.XLabel)
	d.Text(14, top-10, "start", c.YLabel)
	for k, s := range c.Series {
		xs := make([]float64, 0, len(s.X)+2)
		ys := make([]float64, 0, len(s.Y)+2)
		for i := range s.X {
			xs = append(xs, px(s.X[i]))
			ys = append(ys, py(math.Min(s.Y[i], maxY)))
		}
		if s.Fill && len(xs) > 0 {
			fx := append([]float64{xs[0]}, append(append([]float64(nil), xs...), xs[len(xs)-1])...)
			fy := append([]float64{py(0)}, append(append([]float64(nil), ys...), py(0))...)
			d.Poly(fx, fy, true, Style{Fill: s.Colour + "33"})
		}
		d.Poly(xs, ys, false, Style{Stroke: s.Colour, Width: 2})
		ly := top + 4 + float64(k)*16
		d.Line(w-right-150, ly, w-right-130, ly, Style{Stroke: s.Colour, Width: 3})
		d.Text(w-right-125, ly+4, "start", s.Name)
	}
	return d.String()
}
