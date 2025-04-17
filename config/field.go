package config

import (
	"errors"
	"fmt"

	"github.com/craftbyte-dev/pivotwright/endgun"
	"github.com/craftbyte-dev/pivotwright/geom"
	"github.com/craftbyte-dev/pivotwright/units"
)

// Field is the ground the machine stands in.
type Field struct {
	Given    bool
	Pivot    geom.Point
	Boundary geom.Polygon
}

// EndGun is the end gun and when it runs.
type EndGun struct {
	Given   bool
	Gun     endgun.Gun
	Booster float64 // pressure the booster pump adds, Pa
	Cover   float64 // share of its strip that must be field for it to run
}

type rawField struct {
	Unit     string       `json:"unit"`
	Pivot    []float64    `json:"pivot"`
	Boundary [][2]float64 `json:"boundary"`
}

type rawEndGun struct {
	Nozzle  string   `json:"nozzle"`
	Cd      float64  `json:"cd"`
	Booster string   `json:"booster"`
	Reach   float64  `json:"reach"`
	Cover   *float64 `json:"cover"`
}

func field(r *rawField) (Field, error) {
	var f Field
	if r == nil {
		return f, nil
	}
	f.Given = true
	if r.Unit == "" {
		return f, errors.New(`field.unit: is needed, such as "m" or "ft"`)
	}
	k, ok := units.Factor(units.Length, r.Unit)
	if !ok {
		return f, fmt.Errorf("field.unit: %q is not a unit of length", r.Unit)
	}
	if len(r.Pivot) != 2 {
		return f, errors.New("field.pivot: give the pivot point as [x, y]")
	}
	f.Pivot = geom.Point{X: r.Pivot[0] * k, Y: r.Pivot[1] * k}
	for _, c := range r.Boundary {
		f.Boundary = append(f.Boundary, geom.Point{X: c[0] * k, Y: c[1] * k})
	}
	if err := f.Boundary.Validate(); err != nil {
		return f, fmt.Errorf("field.boundary: %v", err)
	}
	if !f.Boundary.Contains(f.Pivot) {
		return f, errors.New("field.pivot: the pivot point is outside the boundary")
	}
	return f, nil
}

func endGun(r *rawEndGun, end float64) (EndGun, error) {
	g := EndGun{Cover: 0.5}
	if r == nil {
		return g, nil
	}
	g.Given = true
	var err error
	if g.Gun.Bore, err = quantity("endGun.nozzle", r.Nozzle, units.Length, true); err != nil {
		return g, err
	}
	if g.Booster, err = quantity("endGun.booster", r.Booster, units.Pressure, false); err != nil {
		return g, err
	}
	g.Gun.Cd = r.Cd
	if g.Gun.Cd == 0 {
		g.Gun.Cd = 0.97
	}
	g.Gun.Reach = r.Reach
	if g.Gun.Reach == 0 {
		g.Gun.Reach = 0.75
	}
	g.Gun.Pressure = end + g.Booster
	if err := g.Gun.Validate(); err != nil {
		return g, fmt.Errorf("endGun: %v", err)
	}
	if r.Cover != nil {
		if !(*r.Cover > 0 && *r.Cover <= 1) {
			return g, fmt.Errorf("endGun.cover: %g is not a share", *r.Cover)
		}
		g.Cover = *r.Cover
	}
	return g, nil
}
