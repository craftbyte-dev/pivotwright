package config

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/units"
)

// Ground is the lie of the land under the machine: either a field on an even slope or a
// profile measured along the lateral where it stands.
type Ground struct {
	Slope   float64 // rise per unit run of the steepest line across the field
	Toward  float64 // compass bearing, degrees, the field rises toward
	Profile func(r float64) float64
}

// Level reports whether the ground is flat.
func (g Ground) Level() bool { return g.Slope == 0 && g.Profile == nil }

// At is the height of the ground along the lateral when it points along a bearing: a
// profile is the same wherever the lateral points, a slope rises with the cosine of the
// angle between the lateral and the uphill line.
func (g Ground) At(bearing float64) func(r float64) float64 {
	if g.Profile != nil {
		return g.Profile
	}
	if g.Slope == 0 {
		return nil
	}
	return hydraulics.Slope(g.Slope * math.Cos((bearing-g.Toward)*math.Pi/180))
}

type rawPoint struct {
	At     string `json:"at"`
	Height string `json:"height"`
}

type rawGround struct {
	Slope   string     `json:"slope"`
	Toward  *float64   `json:"toward"`
	Profile []rawPoint `json:"profile"`
}

func ground(r *rawGround) (Ground, error) {
	var g Ground
	if r == nil {
		return g, nil
	}
	if r.Slope != "" && r.Profile != nil {
		return g, errors.New("ground: give a slope or a profile, not both")
	}
	if r.Slope != "" {
		v, err := percent(r.Slope)
		if err != nil {
			return g, fmt.Errorf("ground.slope: %v", err)
		}
		if v > 0.3 {
			return g, fmt.Errorf("ground.slope: %s is steeper than a pivot can climb", r.Slope)
		}
		g.Slope = v
		if r.Toward != nil {
			if *r.Toward < 0 || *r.Toward >= 360 {
				return g, fmt.Errorf("ground.toward: %g is not a compass bearing", *r.Toward)
			}
			g.Toward = *r.Toward
		}
		return g, nil
	}
	if r.Toward != nil {
		return g, errors.New("ground.toward: is for a slope")
	}
	if r.Profile == nil {
		return g, nil
	}
	radii := make([]float64, len(r.Profile))
	heights := make([]float64, len(r.Profile))
	for i, p := range r.Profile {
		path := fmt.Sprintf("ground.profile[%d]", i)
		var err error
		if radii[i], err = quantity(path+".at", p.At, units.Length, true); err != nil {
			return g, err
		}
		if p.Height == "" {
			return g, fmt.Errorf("%s.height: is needed", path)
		}
		if heights[i], err = units.Parse(p.Height, units.Length); err != nil {
			return g, fmt.Errorf("%s.height: %v", path, err)
		}
	}
	z, err := hydraulics.Profile(radii, heights)
	if err != nil {
		return g, fmt.Errorf("ground.profile: %v", err)
	}
	g.Profile = z
	return g, nil
}

// percent reads a grade written as "2%" or "2 %", and returns it as a fraction.
func percent(text string) (float64, error) {
	s := strings.TrimSpace(text)
	if !strings.HasSuffix(s, "%") {
		return 0, fmt.Errorf("%q is not a percentage such as 2%%", text)
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "%")), 64)
	if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%q is not a percentage such as 2%%", text)
	}
	return v / 100, nil
}
