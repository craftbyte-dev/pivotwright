// Package drive works out a tower's speed from its drive train: a motor turning a
// centre gearbox, drive shafts to a wheel gearbox at each tyre, and the tyre rolling on
// the ground.
//
//	speed = motor rpm / (centre ratio x wheel ratio) x rolling circumference
//
// Tyres are named the way they are sold, section width and rim in inches, 11.2-38. An
// agricultural tyre's section stands about nine tenths as high as it is wide, and a
// loaded tyre rolls about five percent short of its free circumference.
package drive

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/pivotwright/units"
)

// Train is a tower's drive.
type Train struct {
	Motor  float64 // motor speed, rpm
	Centre float64 // centre gearbox ratio
	Wheel  float64 // wheel gearbox ratio
	Tyre   Tyre
}

// Tyre is a tyre by its section width and rim diameter.
type Tyre struct {
	Name         string
	Width, Rim   float64 // m
	SectionRatio float64 // section height over width
}

// Rolling is the loaded rolling circumference.
func (t Tyre) Rolling() float64 {
	d := t.Rim + 2*t.SectionRatio*t.Width
	return 0.95 * math.Pi * d
}

// ParseTyre reads a size such as "11.2-38" or "14.9x24".
func ParseTyre(text string) (Tyre, error) {
	s := strings.ToLower(strings.TrimSpace(text))
	s = strings.NewReplacer("x", "-", "r", "-", " ", "").Replace(s)
	w, rim, ok := strings.Cut(s, "-")
	wv, err1 := strconv.ParseFloat(w, 64)
	rv, err2 := strconv.ParseFloat(strings.Trim(rim, "-"), 64)
	if !ok || err1 != nil || err2 != nil || !(wv >= 6 && wv <= 24) || !(rv >= 14 && rv <= 54) {
		return Tyre{}, fmt.Errorf("%q is not a tyre size such as 11.2-38", text)
	}
	return Tyre{Name: text, Width: wv * units.Inch, Rim: rv * units.Inch, SectionRatio: 0.9}, nil
}

// Validate reports a drive that cannot turn.
func (t Train) Validate() error {
	switch {
	case !(t.Motor >= 300 && t.Motor <= 3600):
		return fmt.Errorf("a motor turning at %g rpm", t.Motor)
	case !(t.Centre >= 5 && t.Centre <= 100):
		return fmt.Errorf("a centre gearbox ratio of %g", t.Centre)
	case !(t.Wheel >= 10 && t.Wheel <= 100):
		return fmt.Errorf("a wheel gearbox ratio of %g", t.Wheel)
	case !(t.Tyre.Rolling() > 0):
		return fmt.Errorf("no tyre")
	}
	return nil
}

// Speed is the tower's speed while its motor runs, m/s.
func (t Train) Speed() float64 {
	return t.Motor / (t.Centre * t.Wheel) * t.Tyre.Rolling() / 60
}

// MotorAt is the speed of a four pole induction motor on a supply of hz, at the usual
// three and a half percent slip.
func MotorAt(hz float64) float64 { return 120 * hz / 4 * 0.965 }
