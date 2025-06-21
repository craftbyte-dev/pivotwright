package cli_test

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

// lostShare reads the package's loss from the last line of a losses report.
func lostShare(t *testing.T, out string) float64 {
	t.Helper()
	i := strings.Index(out, "across the package ")
	if i < 0 {
		t.Fatalf("no summary in\n%s", out)
	}
	rest := out[i+len("across the package "):]
	v, err := strconv.ParseFloat(rest[:strings.Index(rest, "%")], 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestLosses(t *testing.T) {
	path := machineFile(t, north)
	r := run("losses", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "86 F, 30% humidity, wind 8.9 mph; spray plate, 50% of the nomograph's loss") || strings.Count(r.out, "tower ") != 7 {
		t.Errorf("%s", r.out)
	}
	base := lostShare(t, r.out)
	calm := lostShare(t, run("losses", "--wind", "0.5 m/s", "--humidity", "80", "--temperature", "68 F", path).out)
	gale := lostShare(t, run("losses", "--wind", "25 mph", "--humidity", "10", "--temperature", "38", path).out)
	if !(calm < base && base < gale) {
		t.Errorf("calm %v, base %v, gale %v", calm, base, gale)
	}
	m := run("losses", "--units", "metric", path)
	if !strings.Contains(m.out, "30.0 C, 30% humidity, wind 4.0 m/s") || !strings.Contains(m.out, "L/s reaches the ground") {
		t.Errorf("%s", m.out)
	}
}

func TestLossesMistakes(t *testing.T) {
	path := machineFile(t, north)
	for _, args := range [][]string{
		{"losses", "--temperature", "warm", path},
		{"losses", "--temperature", "80 C", path},
		{"losses", "--humidity", "130", path},
		{"losses", "--wind", "breezy", path},
		{"losses", "--wind", "50 m/s", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("losses", machineFile(t, with("flow", `"90000 gpm"`))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("losses", "/no/file.json"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

// A bubbler at the ground loses a tenth of what a spray hung at the same pressure does.
func TestLossesByDevice(t *testing.T) {
	spray := lostShare(t, run("losses", machineFile(t, north)).out)
	lepa := lostShare(t, run("losses", machineFile(t, strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "sprinkler": {"type": "lepa"}`, 1))).out)
	impact := lostShare(t, run("losses", machineFile(t, strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "sprinkler": {"type": "impact"}`, 1))).out)
	if !(lepa < spray && spray < impact) || math.Abs(lepa/spray-0.2) > 0.02 {
		t.Errorf("lepa %v, spray %v, impact %v", lepa, spray, impact)
	}
}
