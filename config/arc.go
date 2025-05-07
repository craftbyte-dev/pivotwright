package config

import (
	"fmt"
	"math"
)

// Arc is the part of a circle a machine sweeps, clockwise from From to To in compass
// degrees; a machine on a part circle runs to one end of it, reverses and runs back.
type Arc struct {
	Partial  bool
	From, To float64
}

// Sweep is the degrees the arc covers, 360 for a full circle.
func (a Arc) Sweep() float64 {
	if !a.Partial {
		return 360
	}
	s := a.To - a.From
	if s <= 0 {
		s += 360
	}
	return s
}

// Share is the part of a full circle the arc covers.
func (a Arc) Share() float64 { return a.Sweep() / 360 }

// Holds reports whether a bearing lies on the arc.
func (a Arc) Holds(bearing float64) bool {
	if !a.Partial {
		return true
	}
	b := math.Mod(bearing-a.From+720, 360)
	return b <= a.Sweep()
}

type rawArc struct {
	From *float64 `json:"from"`
	To   *float64 `json:"to"`
}

func arc(r *rawArc) (Arc, error) {
	if r == nil {
		return Arc{}, nil
	}
	if r.From == nil || r.To == nil {
		return Arc{}, fmt.Errorf("arc: give the bearings it runs between, from and to")
	}
	for _, v := range []float64{*r.From, *r.To} {
		if v < 0 || v >= 360 {
			return Arc{}, fmt.Errorf("arc: %g is not a compass bearing", v)
		}
	}
	a := Arc{Partial: true, From: *r.From, To: *r.To}
	if a.Sweep() < 10 {
		return Arc{}, fmt.Errorf("arc: %g degrees is too little for a machine to run over", a.Sweep())
	}
	return a, nil
}
