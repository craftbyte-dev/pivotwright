package cli_test

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func seasonFile(t *testing.T, season string) string { return seasonOn(t, "silt loam", season) }

func seasonOn(t *testing.T, texture, season string) string {
	text := strings.Replace(withSpeed, `"speed": "9 ft/min"`, `"speed": "9 ft/min", "soil": {"texture": "`+texture+`"}, "season": `+season, 1)
	return machineFile(t, text)
}

const maizeSeason = `{"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 41.2, "elevation": "1200 ft", "windAt": "10 ft"}, "depth": "1 in"`

func TestScheduleKeepsUp(t *testing.T) {
	r := run("schedule", seasonFile(t, maizeSeason+"}"), julyWeather)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"maize planted 1 May on silt loam; 1.00 in a pass at 20% timer, a turn in 73.5 h, up to 24 h a day", "2025-07-08", "the crop never went short of water"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
	if strings.Count(r.out, "2025-07-") != 2 {
		t.Errorf("weekly lines:\n%s", r.out)
	}
	daily := run("schedule", "--daily", seasonFile(t, maizeSeason+"}"), julyWeather)
	if strings.Count(daily.out, "2025-07-") != 14 || !strings.Contains(daily.out, "mid season") && !strings.Contains(daily.out, "development") {
		t.Errorf("%s", daily.out)
	}
}

func TestScheduleFallsBehind(t *testing.T) {
	// an hour's running a day cannot keep a crop on sand in July
	r := run("schedule", seasonOn(t, "sand", maizeSeason+`, "hours": 1}`), julyWeather)
	if r.code != cli.Findings || !strings.Contains(r.out, "the crop went short on") || !strings.Contains(r.out, "the worst sector") {
		t.Errorf("%+v", r)
	}
}

func TestScheduleMistakes(t *testing.T) {
	good := seasonFile(t, maizeSeason+"}")
	if r := run("schedule", good); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("schedule", machineFile(t, withSpeed), julyWeather); r.code != cli.Failed || !strings.Contains(r.err, `gives no "season"`) {
		t.Errorf("%+v", r)
	}
	noSoil := strings.Replace(withSpeed, `"speed": "9 ft/min"`, `"speed": "9 ft/min", "season": `+maizeSeason+"}", 1)
	if r := run("schedule", machineFile(t, noSoil), julyWeather); r.code != cli.Failed || !strings.Contains(r.err, `gives no "soil"`) {
		t.Errorf("%+v", r)
	}
	if r := run("schedule", seasonFile(t, strings.Replace(maizeSeason, "1 in", "0.05 in", 1)+"}"), julyWeather); r.code != cli.Failed || !strings.Contains(r.err, "season.depth:") {
		t.Errorf("%+v", r)
	}
	late := seasonFile(t, strings.Replace(maizeSeason, "2025-05-01", "2025-08-01", 1)+"}")
	if r := run("schedule", late, julyWeather); r.code != cli.Failed || !strings.Contains(r.err, "before the crop was planted") {
		t.Errorf("%+v", r)
	}
	if r := run("schedule", good, "/no/weather.csv"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("schedule", good, csvFile(t, "date,tmax (C)\n2025-07-01,30\n")); r.code != cli.Failed || !strings.Contains(r.err, "2025-07-01:") {
		t.Errorf("%+v", r)
	}
	nospeed := machineFile(t, strings.Replace(north, `"drop": "8 ft"`, `"drop": "8 ft", "soil": {"texture": "loam"}, "season": `+maizeSeason+"}", 1))
	if r := run("schedule", nospeed, julyWeather); r.code != cli.Failed || !strings.Contains(r.err, `"speed"`) {
		t.Errorf("%+v", r)
	}
}

func TestScheduleEnergy(t *testing.T) {
	text := strings.Replace(withSpeed, `"speed": "9 ft/min"`, `"speed": "9 ft/min", "soil": {"texture": "silt loam"}, "supply": `+wellSupply+`, "season": `+maizeSeason+"}", 1)
	r := run("schedule", machineFile(t, text), julyWeather)
	if r.code != cli.OK || !strings.Contains(r.out, "the pump draws 81.8 hp for that:") || !strings.Contains(r.out, "kWh, ") || !strings.Contains(r.out, "at 0.110 a kWh") {
		t.Errorf("%+v", r)
	}
	// a pump that cannot lift the water is refused before the season is run out
	bad := strings.Replace(text, `"lift": "150 ft"`, `"lift": "400 ft"`, 1)
	if r := run("schedule", machineFile(t, bad), julyWeather); r.code != cli.Failed || !strings.Contains(r.err, "cannot lift") {
		t.Errorf("%+v", r)
	}
	// the energy is the power drawn times the hours the machine ran, to the rounding of
	// the printed hours and horsepower
	kw, kwh, h := scheduleFigures(t, r.out)
	if math.Abs(kwh-kw*h) > 0.002*kwh {
		t.Errorf("%v kWh from %v kW over %v h", kwh, kw, h)
	}
	// a flat curved pump on an open package with nothing to lift runs out past twice its
	// rated flow, where it does no work, and the season says so
	off := strings.Replace(strings.Replace(text, `"shutoff": "340 ft", "flow": "800 gpm", "head": "290 ft"`, `"shutoff": "330 ft", "flow": "300 gpm", "head": "300 ft"`, 1), `"regulator": "15 psi",`, "", 1)
	off = strings.Replace(strings.Replace(off, `"lift": "150 ft", "rise": "6 ft", "riser": "14 ft",`, `"lift": "0 ft", "riser": "0 ft",`, 1), `"length": "1300 ft"`, `"length": "1 ft"`, 1)
	if r := run("schedule", machineFile(t, off), julyWeather); r.code != cli.Failed || !strings.Contains(r.err, "past the end of its curve") {
		t.Errorf("%+v", r)
	}
}

// scheduleFigures reads the pump's kW, the season's kWh and the hours run from a schedule.
func scheduleFigures(t *testing.T, out string) (kw, kwh, h float64) {
	t.Helper()
	m := regexp.MustCompile(`turns in ([0-9.]+) h, `).FindStringSubmatch(out)
	e := regexp.MustCompile(`draws ([0-9.]+) hp for that: ([0-9]+) kWh`).FindStringSubmatch(out)
	if m == nil || e == nil {
		t.Fatalf("no figures in\n%s", out)
	}
	h, _ = strconv.ParseFloat(m[1], 64)
	hp, _ := strconv.ParseFloat(e[1], 64)
	kwh, _ = strconv.ParseFloat(e[2], 64)
	return hp * 0.7457, kwh, h
}

func TestScheduleChart(t *testing.T) {
	out := filepath.Join(t.TempDir(), "season.svg")
	r := run("schedule", "--svg", out, seasonFile(t, maizeSeason+"}"), julyWeather)
	if r.code != cli.OK || !strings.Contains(r.err, "wrote "+out) {
		t.Fatalf("%+v", r)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), "maize: the root zone through the days") || strings.Count(string(data), "<polyline") != 3 {
		t.Errorf("%s", data)
	}
	if r := run("schedule", "--svg", filepath.Join(t.TempDir(), "no", "x.svg"), seasonFile(t, maizeSeason+"}"), julyWeather); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

// A season started from a dry soil falls short sooner than one started full.
func TestScheduleStartsDry(t *testing.T) {
	full := run("schedule", "--json", seasonOn(t, "loamy sand", maizeSeason+`, "hours": 6}`), julyWeather)
	dry := run("schedule", "--json", seasonOn(t, "loamy sand", maizeSeason+`, "hours": 6, "start": "2 in"}`), julyWeather)
	if !strings.Contains(full.out, `"sector_days_short"`) || !strings.Contains(dry.out, `"sector_days_short"`) {
		t.Fatalf("%+v %+v", full, dry)
	}
	short := func(out string) int {
		i := strings.Index(out, `"sector_days_short": `)
		n, _ := strconv.Atoi(strings.TrimRight(strings.Fields(out[i+len(`"sector_days_short": `):])[0], ","))
		return n
	}
	if short(dry.out) <= short(full.out) {
		t.Errorf("dry start %d short sector days, full start %d", short(dry.out), short(full.out))
	}
	if r := run("schedule", seasonFile(t, maizeSeason+`, "start": "30 in"}`), julyWeather); r.code != cli.Failed || !strings.Contains(r.err, "season.start") {
		t.Errorf("%+v", r)
	}
}
