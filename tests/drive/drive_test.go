package drive_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/pivotwright/drive"
	"github.com/craftbyte-dev/pivotwright/units"
)

func TestTyres(t *testing.T) {
	ty, err := drive.ParseTyre("11.2-38")
	if err != nil {
		t.Fatal(err)
	}
	// 38 in rim plus twice 0.9 x 11.2 in is 58.2 in across, 4.41 m round loaded
	if r := ty.Rolling(); math.Abs(r-0.95*math.Pi*58.16*units.Inch) > 1e-9 || math.Abs(r-4.41) > 0.01 {
		t.Errorf("rolling %v m", r)
	}
	for _, s := range []string{"14.9x24", "16.9R24", " 11.2 - 24 "} {
		if _, err := drive.ParseTyre(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"big", "11.2", "40-38", "11.2-10", "11.2-x"} {
		if _, err := drive.ParseTyre(s); err == nil {
			t.Errorf("%q was read", s)
		}
	}
}

func TestSpeed(t *testing.T) {
	ty, _ := drive.ParseTyre("11.2-38")
	tr := drive.Train{Motor: 1740, Centre: 40, Wheel: 52, Tyre: ty}
	if err := tr.Validate(); err != nil {
		t.Fatal(err)
	}
	// 1740 / 2080 = 0.8365 rpm at the wheel, times 4.41 m, is 3.69 m/min, 12.1 ft/min
	if v := units.In(tr.Speed(), units.Speed, "ft/min"); math.Abs(v-12.1) > 0.1 {
		t.Errorf("speed %v ft/min", v)
	}
	// on 50 Hz the same machine runs five sixths as fast
	if r := drive.MotorAt(50) / drive.MotorAt(60); math.Abs(r-5.0/6) > 1e-12 || math.Abs(drive.MotorAt(60)-1737) > 1 {
		t.Errorf("motor %v", drive.MotorAt(60))
	}
	for _, bad := range []drive.Train{
		{Motor: 100, Centre: 40, Wheel: 52, Tyre: ty},
		{Motor: 1740, Centre: 1, Wheel: 52, Tyre: ty},
		{Motor: 1740, Centre: 40, Wheel: 500, Tyre: ty},
		{Motor: 1740, Centre: 40, Wheel: 52},
	} {
		if bad.Validate() == nil {
			t.Errorf("%+v was taken", bad)
		}
	}
}
