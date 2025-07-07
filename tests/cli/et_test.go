package cli_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

var julyWeather = filepath.Join("..", "..", "examples", "july-weather.csv")

func TestETOverTheExample(t *testing.T) {
	r := run("et", "--lat", "41.2", "--elevation", "1200 ft", "--wind-at", "10 ft", "--units", "us", julyWeather)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	// a header, 14 days, a gap and two lines of summary
	if len(lines) != 18 || !strings.HasPrefix(strings.TrimSpace(lines[1]), "2025-07-01") || !strings.Contains(lines[1], "90 F") {
		t.Fatalf("%q", lines)
	}
	if !strings.Contains(r.out, "over 14 days") || !strings.Contains(r.out, "the hottest week, from") || !strings.Contains(r.out, "rain 0.97 in") {
		t.Errorf("%s", r.out)
	}
	if strings.Contains(r.out, "estimated") {
		t.Error("radiation was given but estimated")
	}
}

func TestETEstimatesRadiation(t *testing.T) {
	text := "date,tmax (C),tmin (C),rhmean (%),wind (m/s)\n2025-07-01,31,17,55,2.5\n2025-07-02,33,18,50,3\n"
	r := run("et", "--lat", "38", csvFile(t, text))
	if r.code != cli.OK || !strings.Contains(r.out, "* radiation estimated from the temperature spread on 2 days") || strings.Contains(r.out, "hottest week") {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(r.out, " mm") || !strings.Contains(r.out, "31.0 C") {
		t.Error("metric output has no millimetres")
	}
}

func TestETMistakes(t *testing.T) {
	good := julyWeather
	for _, args := range [][]string{
		{"et", good},
		{"et", "--lat", "north", good},
		{"et", "--lat", "80", good},
		{"et", "--lat", "40", "--elevation", "high", good},
		{"et", "--lat", "40", "--wind-at", "0.1 m", good},
		{"et", "--lat", "40", "--units", "si", good},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("et", "--lat", "40", "/no/weather.csv"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("et", "--lat", "40", csvFile(t, "date,tmax (C)\n2025-07-01,30\n")); r.code != cli.Failed || !strings.Contains(r.err, "2025-07-01:") {
		t.Errorf("%+v", r)
	}
	if r := run("et", "--lat", "40", csvFile(t, "date,tmax (K)\n2025-07-01,300\n")); r.code != cli.Failed || !strings.Contains(r.err, "weather") && !strings.Contains(r.err, "tmax") {
		t.Errorf("%+v", r)
	}
}

func TestETJSON(t *testing.T) {
	r := run("et", "--json", "--lat", "41.2", julyWeather)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	var days []struct {
		Date      string   `json:"date"`
		ET0       float64  `json:"et0_mm"`
		Estimated bool     `json:"radiation_estimated"`
		Rain      *float64 `json:"rain_mm"`
	}
	if err := json.Unmarshal([]byte(r.out), &days); err != nil {
		t.Fatal(err)
	}
	// the storm on the 9th brought 0.85 in, 21.6 mm, and the day's ET0 fell with it
	if len(days) != 14 || days[8].Date != "2025-07-09" || days[8].Rain == nil || *days[8].Rain != 21.59 || days[0].Rain != nil || days[8].ET0 >= days[7].ET0 || days[0].Estimated {
		t.Errorf("%+v", days)
	}
	bad := run("et", "--json", "--lat", "40", csvFile(t, "date,tmax (C)\n2025-07-01,30\n"))
	if bad.code != cli.Failed {
		t.Errorf("%+v", bad)
	}
}

func TestWeatherWindow(t *testing.T) {
	r := run("et", "--lat", "41.2", "--from", "2025-07-05", "--to", "2025-07-08", julyWeather)
	if r.code != cli.OK || !strings.Contains(r.out, "over 4 days") || strings.Contains(r.out, "2025-07-04") || strings.Contains(r.out, "2025-07-09") {
		t.Errorf("%+v", r)
	}
	if r := run("et", "--lat", "41.2", "--from", "2025-07-10", julyWeather); !strings.Contains(r.out, "over 5 days") {
		t.Errorf("%s", r.out)
	}
	need := run("need", "--to", "2025-07-08", seasonFile(t, maizeSeason+"}"), julyWeather)
	if need.code != cli.OK || strings.Contains(need.out, "mid season") {
		t.Errorf("the crop reached mid season before 9 July: %+v", need)
	}
	sched := run("schedule", "--daily", "--from", "2025-07-08", seasonFile(t, maizeSeason+"}"), julyWeather)
	if sched.code != cli.OK || strings.Count(sched.out, "2025-07-") != 7 {
		t.Errorf("%+v", sched)
	}
	if r := run("et", "--lat", "41.2", "--from", "2025-08-01", julyWeather); r.code != cli.Failed || !strings.Contains(r.err, "has no days from 2025-08-01 to its end") {
		t.Errorf("%+v", r)
	}
	if r := run("et", "--lat", "41.2", "--to", "July", julyWeather); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("need", "--from", "soon", seasonFile(t, maizeSeason+"}"), julyWeather); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
