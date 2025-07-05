// Package losses estimates the water a sprinkler loses to wind drift and evaporation
// between the nozzle and the ground.
//
// The estimate is Trimmer's (1987) fit to the Frost and Schwalen nomograph:
//
//	E = (1.98 D^-0.72 + 0.22 (es - ea)^0.63 + 3.6e-4 h^1.16 + 0.14 U^0.7)^4.2
//
// in percent, for a nozzle of D mm at h kPa in wind of U km/h with a vapour pressure
// deficit es - ea in kPa. Small nozzles at high pressure in hot dry wind lose most. The
// nomograph was drawn for sprinklers on risers; for sprays hung low under a pivot it is
// an upper figure.
package losses

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/et"
)

// Deficit is the vapour pressure deficit, kPa, at a temperature and a relative humidity
// in percent.
func Deficit(t, rh float64) float64 { return et.Saturation(t) * (1 - rh/100) }

// Weather is the air a pass is made in.
type Weather struct {
	Temperature float64 // Celsius
	Humidity    float64 // relative, percent
	Wind        float64 // m/s
}

// Validate reports weather that cannot be.
func (w Weather) Validate() error {
	switch {
	case w.Temperature < -10 || w.Temperature > 55:
		return fmt.Errorf("a temperature of %g C is not irrigating weather", w.Temperature)
	case w.Humidity < 0 || w.Humidity > 100:
		return fmt.Errorf("a relative humidity of %g%%", w.Humidity)
	case w.Wind < 0 || w.Wind > 30:
		return fmt.Errorf("a wind of %g m/s", w.Wind)
	}
	return nil
}

// Trimmer is the share of a nozzle's flow lost, 0 to 1, for a bore of d metres at a
// pressure of p pascals.
func Trimmer(d, p float64, w Weather) float64 {
	if d <= 0 || p <= 0 {
		return 0
	}
	dmm := d * 1000
	hkpa := p / 1000
	ukmh := w.Wind * 3.6
	vpd := math.Max(0, Deficit(w.Temperature, w.Humidity))
	s := 1.98*math.Pow(dmm, -0.72) + 0.22*math.Pow(vpd, 0.63) + 3.6e-4*math.Pow(hkpa, 1.16) + 0.14*math.Pow(ukmh, 0.7)
	return math.Min(1, math.Pow(s, 4.2)/100)
}

// Nozzle is one nozzle's share of a package for a weighted loss.
type Nozzle struct {
	Bore     float64
	Pressure float64
	Flow     float64
}

// Weighted is the loss of a whole package, each nozzle weighted by its flow.
func Weighted(nozzles []Nozzle, w Weather) float64 {
	var q, lost float64
	for _, n := range nozzles {
		q += n.Flow
		lost += n.Flow * Trimmer(n.Bore, n.Pressure, w)
	}
	if q == 0 {
		return 0
	}
	return lost / q
}

// Height is the share of the nomograph's loss a device sees for how high it throws
// from: the nomograph was drawn for sprinklers on risers well above the crop, and drops
// hung under a pivot throw from much lower.
var Height = map[string]float64{
	"impact sprinkler": 1.0,
	"rotator":          0.6,
	"spray plate":      0.5,
	"LEPA bubbler":     0.1,
}

// For is the loss of a nozzle on a named device, scaled for the height it throws from.
func For(device string, d, p float64, w Weather) float64 {
	k, ok := Height[device]
	if !ok {
		k = 1
	}
	return k * Trimmer(d, p, w)
}

// Package is the share of a package's water lost, each nozzle weighted by its flow and
// scaled for the height its device throws from.
func Package(device string, nozzles []Nozzle, w Weather) float64 {
	k, ok := Height[device]
	if !ok {
		k = 1
	}
	return k * Weighted(nozzles, w)
}
