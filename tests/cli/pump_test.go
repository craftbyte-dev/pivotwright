package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func withSupply(supply string) string {
	return strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "supply": `+supply, 1)
}

const wellSupply = `{"lift": "150 ft", "rise": "6 ft", "riser": "14 ft",
  "main": {"length": "1300 ft", "pipe": "8 in", "friction": {"c": 140}, "fittings": 0.1},
  "pump": {"shutoff": "340 ft", "flow": "800 gpm", "head": "290 ft", "efficiency": 0.77},
  "motor": 0.93, "price": 0.11}`

func TestPump(t *testing.T) {
	r := run("pump", machineFile(t, withSupply(wellSupply)))
	if r.code != cli.OK && r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"total dynamic head at 799.6 gpm:", "pivot pressure 36.9 psi, 85.3 ft of head", "riser 14.0 ft, rise to the pivot 6.0 ft, lift 150.0 ft", "main line 1300.0 ft of 8.000 in bore", "the pump runs at", "kWh an acre inch", "an acre inch at 0.110 a kWh"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	m := run("pump", "--units", "metric", machineFile(t, withSupply(wellSupply)))
	if !strings.Contains(m.out, "kWh a hectare millimetre") || !strings.Contains(m.out, " kW") {
		t.Errorf("%s", m.out)
	}
}

// A regulated package takes its design flow whatever the pump gives.
func TestPumpOnARegulatedPackage(t *testing.T) {
	r := run("pump", machineFile(t, withSupply(wellSupply)))
	if r.code != cli.OK || !strings.Contains(r.out, "the pump runs at 799.6 gpm") || !strings.Contains(r.out, "burnt in the regulators") {
		t.Errorf("%+v", r)
	}
	// 67 kW over 182 m3 an hour lifting 270 ft is about 37 kWh an acre inch
	i := strings.Index(r.out, " kWh an acre inch")
	if i < 0 {
		t.Fatal(r.out)
	}
	fields := strings.Fields(r.out[:i])
	if v := fields[len(fields)-1]; v < "30" || v > "45" || len(v) != 4 {
		t.Errorf("energy %s kWh an acre inch", v)
	}
}

// The season's energy is the hourly figure the pump command gives, times the hours.
func TestPumpHourlyEnergy(t *testing.T) {
	r := run("pump", machineFile(t, withSupply(wellSupply)))
	if !strings.Contains(r.out, "with a 93% motor, 61.0 kWh an hour of running") {
		t.Errorf("%s", r.out)
	}
}

func TestPumpWithoutACurve(t *testing.T) {
	r := run("pump", machineFile(t, withSupply(`{"lift": "40 m"}`)))
	if r.code != cli.OK || !strings.Contains(r.out, "water power") || strings.Contains(r.out, "the pump runs") || strings.Contains(r.out, "main line") {
		t.Errorf("%+v", r)
	}
}

func TestPumpOffItsDesign(t *testing.T) {
	big := strings.Replace(wellSupply, `"shutoff": "340 ft"`, `"shutoff": "420 ft"`, 1)
	big = strings.Replace(big, `"head": "290 ft"`, `"head": "360 ft"`, 1)
	r := run("pump", machineFile(t, strings.Replace(withSupply(big), `"regulator": "15 psi",`, "", 1)))
	if r.code != cli.Findings || !strings.Contains(r.out, "more than the package was designed for") {
		t.Errorf("%+v", r)
	}
	free := `{"pump": {"shutoff": "200 ft", "flow": "800 gpm", "head": "170 ft"}}`
	r = run("pump", machineFile(t, strings.Replace(withSupply(free), `"regulator": "15 psi",`, "", 1)))
	if r.code != cli.Findings || !strings.Contains(r.out, "past the end of the pump's curve") && !strings.Contains(r.out, "than the package") {
		t.Errorf("%+v", r)
	}
}

func TestPumpMistakes(t *testing.T) {
	if r := run("pump", machineFile(t, north)); r.code != cli.Failed || !strings.Contains(r.err, `gives no "supply"`) {
		t.Errorf("%+v", r)
	}
	cases := map[string]string{
		`{"lift": "deep"}`:                           "supply.lift:",
		`{"rise": "up"}`:                             "supply.rise:",
		`{"riser": "-1 m"}`:                          "supply.riser: -1 m is below zero",
		`{"main": {"pipe": "8 in"}}`:                 "supply.main.length: is needed",
		`{"main": {"length": "1 m"}}`:                "supply.main.pipe: is needed",
		`{"main": {"length": "1 m", "pipe": "3 m"}}`: "is not the bore of a main",
		`{"main": {"length": "1 m", "pipe": "8 in", "friction": {"c": 9}}}`:    "supply.main: friction.c",
		`{"main": {"length": "1 m", "pipe": "8 in", "fittings": 5}}`:           "supply.main.fittings",
		`{"pump": {"flow": "1 gpm", "head": "1 ft"}}`:                          "supply.pump.shutoff: is needed",
		`{"pump": {"shutoff": "1 ft", "head": "1 ft"}}`:                        "supply.pump.flow: is needed",
		`{"pump": {"shutoff": "1 ft", "flow": "1 gpm"}}`:                       "supply.pump.head: is needed",
		`{"pump": {"shutoff": "100 ft", "flow": "800 gpm", "head": "120 ft"}}`: "supply.pump: the shutoff head",
		`{"motor": 2}`:  "supply.motor",
		`{"price": -1}`: "supply.price",
		`{"lift": "2000 ft", "pump": {"shutoff": "100 ft", "flow": "800 gpm", "head": "90 ft"}}`: "cannot lift the water",
	}
	for supply, want := range cases {
		if r := run("pump", machineFile(t, withSupply(supply))); r.code != cli.Failed || !strings.Contains(r.err, want) {
			t.Errorf("%s: %+v", want, r)
		}
	}
	if r := run("pump", machineFile(t, strings.Replace(withSupply(wellSupply), "800 gpm", "90000 gpm", 1))); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestPivotFittings(t *testing.T) {
	with := strings.Replace(wellSupply, `"riser": "14 ft",`, `"riser": "14 ft", "pivotLoss": "3 psi",`, 1)
	r := run("pump", machineFile(t, withSupply(with)))
	base := run("pump", machineFile(t, withSupply(wellSupply)))
	// 3 psi of fittings is 6.9 ft more head: 270.4 becomes 277.3
	if !strings.Contains(r.out, "pivot fittings 6.9 ft") || !strings.Contains(r.out, "total dynamic head at 799.6 gpm: 277.3 ft") || !strings.Contains(base.out, ": 270.4 ft") {
		t.Errorf("%s\n%s", r.out, base.out)
	}
	for loss, want := range map[string]string{`"x"`: "supply.pivotLoss", `"30 bar"`: "more than fittings lose"} {
		bad := strings.Replace(wellSupply, `"riser": "14 ft",`, `"riser": "14 ft", "pivotLoss": `+loss+`,`, 1)
		if r := run("pump", machineFile(t, withSupply(bad))); r.code != cli.Failed || !strings.Contains(r.err, want) {
			t.Errorf("%s: %+v", want, r)
		}
	}
}
