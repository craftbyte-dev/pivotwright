package geom_test

import (
	"math"
	"math/rand"
	"sort"
	"testing"

	"github.com/craftbyte-dev/pivotwright/geom"
)

// randomField is a star shaped field about the origin: corners at random radii, in
// order of bearing, so it never crosses itself.
func randomField(r *rand.Rand) geom.Polygon {
	n := 5 + r.Intn(8)
	angles := make([]float64, n)
	for i := range angles {
		angles[i] = r.Float64() * 2 * math.Pi
	}
	sort.Float64s(angles)
	p := make(geom.Polygon, n)
	for i, a := range angles {
		rad := 200 + r.Float64()*400
		p[i] = geom.Point{X: rad * math.Sin(a), Y: rad * math.Cos(a)}
	}
	return p
}

// The area of a field in a ring agrees with a count of random points.
func TestAreaInRingAgreesWithSampling(t *testing.T) {
	r := rand.New(rand.NewSource(29))
	for trial := 0; trial < 12; trial++ {
		field := randomField(r)
		if field.Validate() != nil {
			continue
		}
		c := geom.Point{X: r.Float64()*100 - 50, Y: r.Float64()*100 - 50}
		r0, r1 := 100+r.Float64()*100, 300+r.Float64()*150
		from, sweep := r.Float64()*360, 60+r.Float64()*300
		got := field.AreaInRing(c, r0, r1, from, sweep)
		hits, n := 0, 40000
		for i := 0; i < n; i++ {
			// a point spread evenly over the ring's sector
			rad := math.Sqrt(r0*r0 + r.Float64()*(r1*r1-r0*r0))
			b := from + r.Float64()*sweep
			if field.Contains(c.Toward(b, rad)) {
				hits++
			}
		}
		sector := math.Pi * (r1*r1 - r0*r0) * sweep / 360
		want := sector * float64(hits) / float64(n)
		// three standard errors of the count
		tol := 3 * sector * math.Sqrt(float64(hits)*(1-float64(hits)/float64(n))) / float64(n)
		if math.Abs(got-want) > tol+1 {
			t.Errorf("trial %d: worked out %.0f m2, sampled %.0f m2 (within %.0f)", trial, got, want, tol)
		}
	}
}
