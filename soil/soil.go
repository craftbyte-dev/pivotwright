// Package soil works out how much of a sprinkler pass the ground takes in and how much
// runs off.
//
// Infiltration follows Green and Ampt: a wetting front moves down behind which the soil
// is saturated, pulled by the suction ahead of it, so the soil takes water fast while
// the front is shallow and slows towards its saturated conductivity:
//
//	f = Ks (1 + psi dtheta / F)
//
// with F the depth taken in so far and dtheta the room the soil has for water. What
// lands faster than the soil takes it first fills the hollows of the surface and runs
// off once they are full.
package soil

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Soil is a soil's Green-Ampt parameters and the water it holds for a crop.
type Soil struct {
	Name     string
	Ks       float64 // saturated hydraulic conductivity, m/s
	Psi      float64 // wetting front suction head, m
	Porosity float64 // effective porosity, a fraction
	// Available is the water held between field capacity and wilting point, metres of
	// water a metre of soil.
	Available float64
}

func cmh(v float64) float64 { return v / 100 / 3600 }

// Textures are the Green-Ampt parameters of Rawls, Brakensiek and Miller (1983) for each
// texture class, and the available water at the middle of the ranges of FAO 56 table 19
// (estimated for the three sandy and clay loams that table leaves out). A sealed or
// crusted surface takes water more slowly than these.
var Textures = map[string]Soil{
	"sand":            {"sand", cmh(11.78), 0.0495, 0.417, 0.075},
	"loamy sand":      {"loamy sand", cmh(2.99), 0.0613, 0.401, 0.085},
	"sandy loam":      {"sandy loam", cmh(1.09), 0.1101, 0.412, 0.12},
	"loam":            {"loam", cmh(0.34), 0.0889, 0.434, 0.13},
	"silt loam":       {"silt loam", cmh(0.65), 0.1668, 0.486, 0.14},
	"sandy clay loam": {"sandy clay loam", cmh(0.15), 0.2185, 0.330, 0.11},
	"clay loam":       {"clay loam", cmh(0.10), 0.2088, 0.309, 0.12},
	"silty clay loam": {"silty clay loam", cmh(0.10), 0.2730, 0.432, 0.13},
	"sandy clay":      {"sandy clay", cmh(0.06), 0.2390, 0.321, 0.10},
	"silty clay":      {"silty clay", cmh(0.05), 0.2922, 0.423, 0.13},
	"clay":            {"clay", cmh(0.03), 0.3163, 0.385, 0.14},
}

// TextureNames lists the classes from the fastest draining.
func TextureNames() []string {
	out := make([]string, 0, len(Textures))
	for n := range Textures {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool {
		return Textures[out[i]].Ks > Textures[out[j]].Ks || Textures[out[i]].Ks == Textures[out[j]].Ks && out[i] < out[j]
	})
	return out
}

// Find looks a texture class up by name.
func Find(name string) (Soil, error) {
	key := strings.Join(strings.Fields(strings.ToLower(name)), " ")
	if s, ok := Textures[key]; ok {
		return s, nil
	}
	return Soil{}, fmt.Errorf("no soil texture %q (%s)", name, strings.Join(TextureNames(), ", "))
}

// Validate reports a parameter that cannot be.
func (s Soil) Validate() error {
	if !(s.Ks > 0) || !(s.Psi >= 0) || !(s.Porosity > 0 && s.Porosity < 1) {
		return fmt.Errorf("soil %q: conductivity, suction and porosity must be above zero, porosity below one", s.Name)
	}
	return nil
}

// Deficit is the room for water ahead of the wetting front when the soil is `wetness`
// of the way from dry to saturated.
func (s Soil) Deficit(wetness float64) float64 {
	return s.Porosity * (1 - math.Max(0, math.Min(1, wetness)))
}

// Capacity is the rate the soil can take water once F has gone in.
func (s Soil) Capacity(F, deficit float64) float64 {
	if F <= 0 {
		return math.Inf(1)
	}
	return s.Ks * (1 + s.Psi*deficit/F)
}

// take is the most the soil can take in over dt starting from F, by the implicit
// Green-Ampt equation
//
//	F2 - F1 - m ln((F2 + m) / (F1 + m)) = Ks dt,  m = psi dtheta
func (s Soil) take(F, deficit, dt float64) float64 {
	m := s.Psi * deficit
	if m == 0 {
		return s.Ks * dt
	}
	F2 := F + s.Ks*dt + math.Sqrt(2*m*s.Ks*dt)
	for i := 0; i < 50; i++ {
		g := F2 - F - m*math.Log((F2+m)/(F+m)) - s.Ks*dt
		dg := 1 - m/(F2+m)
		next := F2 - g/dg
		if next <= F {
			next = (F2 + F) / 2
		}
		if math.Abs(next-F2) < 1e-15 {
			F2 = next
			break
		}
		F2 = next
	}
	return F2 - F
}

// Result is what became of a pass.
type Result struct {
	Applied     float64 // depth that landed
	Infiltrated float64 // depth the soil took in, the ponded water included
	Runoff      float64 // depth that ran off
	Ponding     float64 // seconds into the pass water first stood on the surface; -1 if never
}

// Share is the runoff as a share of what landed.
func (r Result) Share() float64 {
	if r.Applied == 0 {
		return 0
	}
	return r.Runoff / r.Applied
}

// Steps is how many steps a pass is worked out in.
const Steps = 4000

// Pass works out a pass of the given rate (m/s against seconds) and duration on soil with
// the given deficit, where the surface holds up to `storage` in its hollows.
func (s Soil) Pass(rate func(t float64) float64, duration, deficit, storage float64) (Result, error) {
	res, _, err := s.run(rate, duration, deficit, storage, false)
	return res, err
}

// Sample is the state of a pass at one moment.
type Sample struct {
	T        float64 // seconds into the pass
	Rate     float64 // landing, m/s
	Capacity float64 // what the soil could take, m/s
	Ponded   float64 // standing on the surface, m
}

// Trace works out a pass as Pass does and returns the state at each step as well.
func (s Soil) Trace(rate func(t float64) float64, duration, deficit, storage float64) (Result, []Sample, error) {
	return s.run(rate, duration, deficit, storage, true)
}

func (s Soil) run(rate func(t float64) float64, duration, deficit, storage float64, record bool) (Result, []Sample, error) {
	if err := s.Validate(); err != nil {
		return Result{}, nil, err
	}
	if !(duration > 0) {
		return Result{}, nil, errors.New("a pass must last some time")
	}
	if storage < 0 || deficit < 0 {
		return Result{}, nil, errors.New("surface storage and the soil's deficit cannot be below zero")
	}
	res := Result{Ponding: -1}
	var trace []Sample
	if record {
		trace = make([]Sample, 0, Steps)
	}
	dt := duration / Steps
	F, h := 0.0, 0.0
	for i := 0; i < Steps; i++ {
		t := (float64(i) + 0.5) * dt
		r := rate(t)
		in := r * dt
		res.Applied += in
		avail := h + in
		can := s.take(F, deficit, dt)
		took := math.Min(avail, can)
		F += took
		h = avail - took
		if h > 1e-12 && res.Ponding < 0 {
			res.Ponding = t
		}
		if h > storage {
			res.Runoff += h - storage
			h = storage
		}
		if record {
			trace = append(trace, Sample{T: t, Rate: r, Capacity: can / dt, Ponded: h})
		}
	}
	// what stands in the hollows soaks in after the band has gone
	res.Infiltrated = F + h
	return res, trace, nil
}
