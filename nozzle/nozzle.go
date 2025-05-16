// Package nozzle sizes the nozzles of a sprinkler package and models the pressure
// regulators above them.
//
// Pivot nozzles are sold by number, the bore in 128ths of an inch, so a #24 nozzle has a
// 24/128 inch (4.76 mm) bore. Flow through a nozzle follows the orifice law
//
//	q = Cd A sqrt(2 p / rho)
//
// and so rises with the square root of the pressure and the square of the bore.
package nozzle

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/pivotwright/units"
)

// Density of water at 20 C, kg/m3.
const Density = 998.2

// Flow through a bore of diameter d at pressure p with discharge coefficient cd.
func Flow(d, p, cd float64) float64 {
	if p <= 0 || d <= 0 {
		return 0
	}
	return cd * math.Pi * d * d / 4 * math.Sqrt(2*p/Density)
}

// Bore is the diameter that passes flow q at pressure p.
func Bore(q, p, cd float64) float64 {
	return math.Sqrt(4 * q / (math.Pi * cd * math.Sqrt(2*p/Density)))
}

// Diameter is the bore of nozzle number n.
func Diameter(n float64) float64 { return n / 128 * units.Inch }

// Catalog is a run of nozzle numbers a maker sells, from Min to Max in steps of Step.
type Catalog struct {
	Name           string
	Cd             float64
	Min, Max, Step float64
}

// Plain is a run of plain orifice nozzles from #3 to #50 in half sizes.
var Plain = Catalog{Name: "plain orifice", Cd: 0.96, Min: 3, Max: 50, Step: 0.5}

// Size is a nozzle chosen from a catalog.
type Size struct {
	Number float64
	Bore   float64
	Cd     float64
}

func (s Size) String() string { return "#" + strconv.FormatFloat(s.Number, 'f', -1, 64) }

// Flow through the nozzle at pressure p.
func (s Size) Flow(p float64) float64 { return Flow(s.Bore, p, s.Cd) }

// Sizes lists every nozzle in the catalog.
func (c Catalog) Sizes() []Size {
	var out []Size
	steps := int(math.Round((c.Max - c.Min) / c.Step))
	for i := 0; i <= steps; i++ {
		n := c.Min + float64(i)*c.Step
		out = append(out, Size{Number: n, Bore: Diameter(n), Cd: c.Cd})
	}
	return out
}

// Pick chooses the nozzle whose flow at pressure p is nearest q. It refuses a flow
// beyond the catalog either way, since the nearest size would then be far off.
func (c Catalog) Pick(q, p float64) (Size, error) {
	if !(p > 0) {
		return Size{}, fmt.Errorf("no nozzle passes water at %s", units.Format(p, units.Pressure, "psi", 1))
	}
	sizes := c.Sizes()
	if len(sizes) == 0 {
		return Size{}, fmt.Errorf("the %s catalog has no sizes", c.Name)
	}
	first, last := sizes[0], sizes[len(sizes)-1]
	if q < first.Flow(p)*0.75 {
		return Size{}, fmt.Errorf("%s at %s is below the smallest %s nozzle (%s)", flow(q), units.Format(p, units.Pressure, "psi", 1), c.Name, first)
	}
	if q > last.Flow(p)*1.05 {
		return Size{}, fmt.Errorf("%s at %s is beyond the largest %s nozzle (%s)", flow(q), units.Format(p, units.Pressure, "psi", 1), c.Name, last)
	}
	n := Bore(q, p, c.Cd) / units.Inch * 128
	k := math.Round((n - c.Min) / c.Step)
	best := Size{}
	for _, cand := range []float64{k - 1, k, k + 1} {
		if cand < 0 || cand > math.Round((c.Max-c.Min)/c.Step) {
			continue
		}
		s := sizes[int(cand)]
		if best.Number == 0 || math.Abs(s.Flow(p)-q) < math.Abs(best.Flow(p)-q) {
			best = s
		}
	}
	return best, nil
}

// ParseSize reads a nozzle number written as "#24", "24" or "24.5".
func ParseSize(text string, c Catalog) (Size, error) {
	s := strings.TrimPrefix(strings.TrimSpace(text), "#")
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || !(n > 0) || math.IsInf(n, 0) {
		return Size{}, fmt.Errorf("%q is not a nozzle number", text)
	}
	return Size{Number: n, Bore: Diameter(n), Cd: c.Cd}, nil
}

func flow(q float64) string { return units.Format(q, units.Flow, "gpm", 2) }

// Regulator holds the pressure at its nominal setting once its inlet is enough above it.
type Regulator struct {
	Nominal float64 // outlet pressure while regulating
	Margin  float64 // inlet must be this much above nominal to regulate
	Loss    float64 // pressure lost passing through when it cannot regulate
}

// Settings are the nominal pressures regulators are sold at, psi.
var Settings = []float64{6, 10, 15, 20, 25, 30, 40, 50}

// NewRegulator makes a regulator at nominal pressure p with the usual 5 psi margin and
// 2 psi loss.
func NewRegulator(p float64) Regulator {
	return Regulator{Nominal: p, Margin: 5 * units.PSI, Loss: 2 * units.PSI}
}

// Outlet is the pressure after the regulator for an inlet pressure, and whether it is
// regulating.
func (r Regulator) Outlet(inlet float64) (float64, bool) {
	if inlet >= r.Nominal+r.Margin {
		return r.Nominal, true
	}
	return math.Max(0, math.Min(r.Nominal, inlet-r.Loss)), false
}

// Standard reports whether p is one of the sold settings. Metric labels are the psi
// settings rounded, 15 psi sold as 100 kPa, so a setting within 0.6 psi counts.
func Standard(p float64) bool {
	for _, s := range Settings {
		if math.Abs(units.In(p, units.Pressure, "psi")-s) < 0.6 {
			return true
		}
	}
	return false
}
