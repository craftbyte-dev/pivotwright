// Package geom is the plane geometry of a field around a pivot: field boundaries as
// polygons, and how much of a field lies within rings about the pivot point.
//
// X runs east and Y north, in metres. Directions are compass bearings in degrees,
// clockwise from north, the way a pivot's position is read.
package geom

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Point is a place on the ground.
type Point struct{ X, Y float64 }

// Toward is the point at distance r from p along a bearing.
func (p Point) Toward(bearing, r float64) Point {
	b := bearing * math.Pi / 180
	return Point{p.X + r*math.Sin(b), p.Y + r*math.Cos(b)}
}

// Polygon is a field boundary, its corners in order either way round.
type Polygon []Point

// Area is the area the polygon encloses.
func (p Polygon) Area() float64 {
	s := 0.0
	for i := range p {
		a, b := p[i], p[(i+1)%len(p)]
		s += a.X*b.Y - b.X*a.Y
	}
	return math.Abs(s) / 2
}

// Validate reports a boundary that encloses nothing or crosses itself.
func (p Polygon) Validate() error {
	if len(p) < 3 {
		return fmt.Errorf("a boundary needs at least 3 corners, not %d", len(p))
	}
	if p.Area() < 1 {
		return errors.New("the boundary encloses no ground")
	}
	n := len(p)
	for i := 0; i < n; i++ {
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue
			}
			if crosses(p[i], p[(i+1)%n], p[j], p[(j+1)%n]) {
				return fmt.Errorf("the boundary crosses itself between corners %d and %d", i+1, j+1)
			}
		}
	}
	return nil
}

func cross(o, a, b Point) float64 { return (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X) }

func crosses(a, b, c, d Point) bool {
	d1, d2 := cross(c, d, a), cross(c, d, b)
	d3, d4 := cross(a, b, c), cross(a, b, d)
	return (d1 > 0) != (d2 > 0) && (d3 > 0) != (d4 > 0) && d1 != 0 && d2 != 0 && d3 != 0 && d4 != 0
}

// Contains reports whether q is inside the polygon, by the even-odd rule.
func (p Polygon) Contains(q Point) bool {
	in := false
	for i := range p {
		a, b := p[i], p[(i+1)%len(p)]
		if (a.Y > q.Y) != (b.Y > q.Y) {
			x := a.X + (q.Y-a.Y)/(b.Y-a.Y)*(b.X-a.X)
			if q.X < x {
				in = !in
			}
		}
	}
	return in
}

// Interval is a stretch along a ray, from Near to Far.
type Interval struct{ Near, Far float64 }

// Ray is the stretches of a ray from c along a bearing that lie inside the polygon.
func (p Polygon) Ray(c Point, bearing float64) []Interval {
	b := bearing * math.Pi / 180
	dx, dy := math.Sin(b), math.Cos(b)
	var ts []float64
	for i := range p {
		a, e := p[i], p[(i+1)%len(p)]
		ex, ey := e.X-a.X, e.Y-a.Y
		den := dx*ey - dy*ex
		if den == 0 {
			continue
		}
		t := ((a.X-c.X)*ey - (a.Y-c.Y)*ex) / den
		u := ((a.X-c.X)*dy - (a.Y-c.Y)*dx) / den
		// count an edge's start but not its end, so a corner on the ray counts once
		if u >= 0 && u < 1 && t > 0 {
			ts = append(ts, t)
		}
	}
	sort.Float64s(ts)
	var out []Interval
	start := 0.0
	inside := p.Contains(c)
	for _, t := range ts {
		if inside {
			out = append(out, Interval{start, t})
		}
		start = t
		inside = !inside
	}
	if inside {
		// a ray cannot leave an unclosed polygon; guard against rounding at a corner
		out = append(out, Interval{start, math.Inf(1)})
	}
	return out
}

// Within is the length of the intervals that lies between r0 and r1.
func Within(iv []Interval, r0, r1 float64) float64 {
	s := 0.0
	for _, v := range iv {
		a, b := math.Max(v.Near, r0), math.Min(v.Far, r1)
		if b > a {
			s += b - a
		}
	}
	return s
}

// ringArea is the area between radii a and b over a small turn dtheta, inside the
// intervals.
func ringArea(iv []Interval, r0, r1, dtheta float64) float64 {
	s := 0.0
	for _, v := range iv {
		a, b := math.Max(v.Near, r0), math.Min(v.Far, r1)
		if b > a {
			s += (b*b - a*a) / 2 * dtheta
		}
	}
	return s
}

// Steps is how many bearings a ring is worked out over.
const Steps = 3600

// AreaInRing is the area of the polygon between radii r0 and r1 about c, over the arc
// from bearing `from` clockwise through `sweep` degrees.
func (p Polygon) AreaInRing(c Point, r0, r1, from, sweep float64) float64 {
	n := int(math.Max(1, math.Round(Steps*sweep/360)))
	dt := sweep / float64(n) * math.Pi / 180
	s := 0.0
	for i := 0; i < n; i++ {
		th := from + (float64(i)+0.5)*sweep/float64(n)
		s += ringArea(p.Ray(c, th), r0, r1, dt)
	}
	return s
}
