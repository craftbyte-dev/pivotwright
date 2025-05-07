package config_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/config"
)

func TestArc(t *testing.T) {
	f, err := config.Parse([]byte(strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "arc": {"from": 300, "to": 60}`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	a := f.Arc
	if !a.Partial || a.Sweep() != 120 || math.Abs(a.Share()-1.0/3) > 1e-12 {
		t.Errorf("%+v sweep %v", a, a.Sweep())
	}
	if !a.Holds(0) || !a.Holds(310) || !a.Holds(60) || a.Holds(90) || a.Holds(200) {
		t.Error("holds")
	}
	if math.Abs(f.Watered()-f.Machine.Area()/3) > 1e-6 {
		t.Errorf("watered %v", f.Watered())
	}
	whole, _ := config.Parse([]byte(north))
	if whole.Arc.Partial || whole.Arc.Sweep() != 360 || !whole.Arc.Holds(123) || whole.Watered() != whole.Machine.Area() {
		t.Errorf("%+v", whole.Arc)
	}
}
