package svg

import (
	"math"

	"github.com/craftbyte-dev/pivotwright/geom"
)

// Plan is what a plan of a machine in its field shows.
type Plan struct {
	Title    string
	Boundary geom.Polygon // may be empty
	Pivot    geom.Point
	Radius   float64   // end of the lateral
	Towers   []float64 // radii of the tower tracks
	Gun      []GunArc  // stretches the end gun runs
	// Wedge, when Sweep is below 360, draws only the part of the circle the machine
	// sweeps, clockwise from bearing From.
	From, Sweep float64
	Scale       string  // label of the scale bar, such as "200 m"
	ScaleLen    float64 // its length in metres
}

// GunArc is a stretch of the turn the end gun waters out to Reach.
type GunArc struct{ From, To, Reach float64 }

// Size is the width and height of a plan in pixels.
const Size = 640

// Draw makes the plan.
func (p Plan) Draw() string {
	// the extent of everything drawn, in metres
	minX, maxX := p.Pivot.X-p.Radius, p.Pivot.X+p.Radius
	minY, maxY := p.Pivot.Y-p.Radius, p.Pivot.Y+p.Radius
	for _, g := range p.Gun {
		minX, maxX = math.Min(minX, p.Pivot.X-g.Reach), math.Max(maxX, p.Pivot.X+g.Reach)
		minY, maxY = math.Min(minY, p.Pivot.Y-g.Reach), math.Max(maxY, p.Pivot.Y+g.Reach)
	}
	for _, c := range p.Boundary {
		minX, maxX = math.Min(minX, c.X), math.Max(maxX, c.X)
		minY, maxY = math.Min(minY, c.Y), math.Max(maxY, c.Y)
	}
	margin := 40.0
	scale := (Size - 2*margin) / math.Max(maxX-minX, maxY-minY)
	sx := func(x float64) float64 { return margin + (x-minX)*scale }
	sy := func(y float64) float64 { return Size - margin - (y-minY)*scale }
	d := New(Size, Size+30)
	if p.Title != "" {
		d.Text(Size/2, 22, "middle", p.Title)
	}
	if len(p.Boundary) > 0 {
		xs := make([]float64, len(p.Boundary))
		ys := make([]float64, len(p.Boundary))
		for i, c := range p.Boundary {
			xs[i], ys[i] = sx(c.X), sy(c.Y)
		}
		d.Poly(xs, ys, true, Style{Stroke: "#5a4632", Width: 2, Fill: "#f3ecd9"})
	}
	cx, cy := sx(p.Pivot.X), sy(p.Pivot.Y)
	for _, g := range p.Gun {
		r := (p.Radius + g.Reach) / 2 * scale
		d.Arc(cx, cy, r, g.From, g.To, Style{Stroke: "#5b9bd5", Width: (g.Reach - p.Radius) * scale, Fill: ""})
	}
	if p.Sweep > 0 && p.Sweep < 360 {
		d.Wedge(cx, cy, p.Radius*scale, p.From, p.From+p.Sweep, Style{Stroke: "#2e6da4", Width: 1.5, Fill: "#cfe3f5"})
	} else {
		d.Circle(cx, cy, p.Radius*scale, Style{Stroke: "#2e6da4", Width: 1.5, Fill: "#cfe3f5"})
	}
	for _, t := range p.Towers {
		d.Circle(cx, cy, t*scale, Style{Stroke: "#7a8a99", Width: 0.8, Dash: "4 3"})
	}
	d.Line(cx, cy, cx, cy-p.Radius*scale, Style{Stroke: "#222", Width: 2})
	d.Circle(cx, cy, 4, Style{Fill: "#222"})
	// a north arrow and a scale bar
	d.Line(Size-25, 70, Size-25, 40, Style{Stroke: "#222", Width: 1.5})
	d.Poly([]float64{Size - 30, Size - 25, Size - 20}, []float64{48, 38, 48}, true, Style{Fill: "#222"})
	d.Text(Size-25, 84, "middle", "N")
	if p.ScaleLen > 0 {
		y := Size + 10.0
		d.Line(margin, y, margin+p.ScaleLen*scale, y, Style{Stroke: "#222", Width: 3})
		d.Text(margin+p.ScaleLen*scale+6, y+4, "start", p.Scale)
	}
	return d.String()
}
