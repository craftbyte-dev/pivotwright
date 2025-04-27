package config_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/units"
)

func withDrive(d string) string {
	return strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "drive": `+d, 1)
}

func TestDrive(t *testing.T) {
	f, err := config.Parse([]byte(withDrive(`{"motor": 1740, "centre": 40, "wheel": 52, "tyre": "11.2-38"}`)))
	if err != nil {
		t.Fatal(err)
	}
	if v := units.In(f.Speed, units.Speed, "ft/min"); math.Abs(v-12.1) > 0.1 {
		t.Errorf("speed %v ft/min", v)
	}
	slow, _ := config.Parse([]byte(withDrive(`{"hz": 50, "centre": 40, "wheel": 52}`)))
	usual, _ := config.Parse([]byte(withDrive(`{"centre": 40, "wheel": 52}`)))
	if math.Abs(slow.Speed/usual.Speed-5.0/6) > 1e-12 {
		t.Errorf("50 Hz %v against 60 Hz %v", slow.Speed, usual.Speed)
	}
}

func TestDriveMistakes(t *testing.T) {
	cases := map[string]string{
		`{"motor": 1740, "hz": 60, "centre": 40, "wheel": 52}`: "not both",
		`{"hz": 55, "centre": 40, "wheel": 52}`:                "drive.hz: 55",
		`{"centre": 40, "wheel": 52, "tyre": "big"}`:           "drive.tyre:",
		`{"centre": 0, "wheel": 52}`:                           "drive: a centre gearbox ratio of 0",
	}
	for d, want := range cases {
		if _, err := config.Parse([]byte(withDrive(d))); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	both := strings.Replace(withDrive(`{"centre": 40, "wheel": 52}`), `"drop": "8 ft"`, `"drop": "8 ft", "speed": "9 ft/min"`, 1)
	if _, err := config.Parse([]byte(both)); err == nil || !strings.Contains(err.Error(), "speed or its drive, not both") {
		t.Errorf("%v", err)
	}
}
