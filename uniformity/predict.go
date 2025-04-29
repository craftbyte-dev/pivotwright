package uniformity

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/pattern"
)

// Source is one sprinkler on the lateral.
type Source struct {
	Radius float64
	Flow   float64 // m3/s
}

// strip is the share of a sprinkler's water that lands at offset u across the strip it
// sweeps, for a round pattern of radius R whose rate falls off from the middle in the
// given shape. It integrates to one over -R to R.
func strip(shape pattern.Shape, u, R float64) float64 {
	if math.Abs(u) >= R {
		return 0
	}
	switch shape {
	case pattern.Elliptical:
		// the line through a dome sqrt(1 - d^2/R^2) at offset u holds pi/2 (R^2 - u^2)/R
		return 3 / (4 * R) * (1 - u*u/(R*R))
	case pattern.Triangular:
		// a cone 1 - d/R: the line at offset u, worked out across the chord; the cone's
		// volume is pi R^2 / 3
		c := math.Sqrt(R*R - u*u)
		line := 2*c - (c*math.Sqrt(c*c+u*u)+u*u*math.Log((c+math.Sqrt(c*c+u*u))/math.Abs(u)))/R
		if u == 0 {
			line = R
		}
		return line / (math.Pi * R * R / 3)
	}
	// a disc of even rate
	return 2 * math.Sqrt(R*R-u*u) / (math.Pi * R * R)
}

// Predict is the catch a line of cans would show from `from` to `to` every `step`, for one
// turn of `turn` seconds with the sprinklers throwing a pattern of the given shape and
// wetted diameter.
func Predict(sources []Source, shape pattern.Shape, throw, turn, from, to, step float64) ([]Can, error) {
	if len(sources) == 0 {
		return nil, errors.New("no sprinklers to predict from")
	}
	if !(throw > 0) || !(turn > 0) || !(step > 0) || !(to > from) || from <= 0 {
		return nil, fmt.Errorf("a prediction needs a throw, a turn, a step and a stretch to predict over")
	}
	R := throw / 2
	var cans []Can
	for rho := from; rho <= to+1e-9; rho += step {
		sum := 0.0
		for _, s := range sources {
			sum += s.Flow * strip(shape, rho-s.Radius, R)
		}
		cans = append(cans, Can{Radius: rho, Depth: turn / (2 * math.Pi * rho) * sum})
	}
	return cans, nil
}
