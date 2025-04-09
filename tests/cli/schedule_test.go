package cli_test

import (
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
