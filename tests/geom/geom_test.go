package geom_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/geom"
)

func poly(xy ...float64) geom.Polygon {
	var p geom.Polygon
	for i := 0; i+1 < len(xy); i += 2 {
		p = append(p, geom.Point{X: xy[i], Y: xy[i+1]})
	}
	return p
}

// quarter is a quarter section, 804.67 m square, with the pivot at its centre.
func quarter() (geom.Polygon, geom.Point) {
	s := 804.672
	return poly(0, 0, s, 0, s, s, 0, s), geom.Point{X: s / 2, Y: s / 2}
}

func TestAreaAndContains(t *testing.T) {
	q, c := quarter()
	if a := q.Area(); math.Abs(a-647497) > 1 {
		t.Errorf("a quarter section is %v m2", a)
	}
	if !q.Contains(c) || q.Contains(geom.Point{X: -1, Y: 5}) || q.Contains(geom.Point{X: 900, Y: 400}) {
		t.Error("contains")
	}
	// an L shaped field the other way round
	l := poly(0, 0, 0, 20, 10, 20, 10, 10, 20, 10, 20, 0)
	if l.Area() != 300 || l.Contains(geom.Point{X: 15, Y: 15}) || !l.Contains(geom.Point{X: 5, Y: 15}) {
		t.Errorf("L area %v", l.Area())
	}
}

func TestValidate(t *testing.T) {
	q, _ := quarter()
	if err := q.Validate(); err != nil {
		t.Error(err)
	}
	cases := map[string]geom.Polygon{
		"at least 3 corners": poly(0, 0, 1, 1),
		"encloses no ground": poly(0, 0, 1, 0, 2, 0),
		"crosses itself":     poly(0, 0, 10, 10, 10, 0, 0, 20),
	}
	for want, p := range cases {
		if err := p.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func TestToward(t *testing.T) {
	p := geom.Point{}.Toward(90, 10)
	if math.Abs(p.X-10) > 1e-12 || math.Abs(p.Y) > 1e-12 {
		t.Errorf("east %+v", p)
	}
	p = geom.Point{X: 1, Y: 1}.Toward(180, 2)
	if math.Abs(p.X-1) > 1e-12 || math.Abs(p.Y+1) > 1e-12 {
		t.Errorf("south %+v", p)
	}
}

func TestRay(t *testing.T) {
	q, c := quarter()
	h := 804.672 / 2
	north := q.Ray(c, 0)
	if len(north) != 1 || north[0].Near != 0 || math.Abs(north[0].Far-h) > 1e-9 {
		t.Errorf("north %+v", north)
	}
	corner := q.Ray(c, 45)
	if len(corner) != 1 || math.Abs(corner[0].Far-h*math.Sqrt2) > 1e-6 {
		t.Errorf("to the corner %+v", corner)
	}
	// from outside, a ray across a U shaped field passes in and out twice
	u := poly(0, 0, 30, 0, 30, 30, 20, 30, 20, 10, 10, 10, 10, 30, 0, 30)
	iv := u.Ray(geom.Point{X: -5, Y: 20}, 90)
	if len(iv) != 2 || math.Abs(iv[0].Near-5) > 1e-9 || math.Abs(iv[0].Far-15) > 1e-9 || math.Abs(iv[1].Near-25) > 1e-9 {
		t.Errorf("%+v", iv)
	}
	if w := geom.Within(iv, 0, 30); math.Abs(w-15) > 1e-9 {
		t.Errorf("within %v", w)
	}
	if w := geom.Within(iv, 10, 27); math.Abs(w-7) > 1e-9 {
		t.Errorf("within part %v", w)
	}
}

func TestAreaInRing(t *testing.T) {
	q, c := quarter()
	h := 804.672 / 2
	// a circle that fits inside the square is all field
	if a := q.AreaInRing(c, 0, 390, 0, 360); math.Abs(a-math.Pi*390*390)/a > 1e-9 {
		t.Errorf("inside %v", a)
	}
	// a circle reaching the corners covers the whole square
	if a := q.AreaInRing(c, 0, h*1.5, 0, 360); math.Abs(a-q.Area())/q.Area() > 1e-6 {
		t.Errorf("all of it %v", a)
	}
	// the corners outside the inscribed circle: 4 h^2 - pi h^2
	corners := q.AreaInRing(c, h, 2*h, 0, 360)
	if want := (4 - math.Pi) * h * h; math.Abs(corners-want)/want > 1e-5 {
		t.Errorf("corners %v want %v", corners, want)
	}
	// a quarter of the turn has a quarter of the corners
	if a := q.AreaInRing(c, h, 2*h, 0, 90); math.Abs(a-corners/4)/a > 1e-5 {
		t.Errorf("one corner %v", a)
	}
}
