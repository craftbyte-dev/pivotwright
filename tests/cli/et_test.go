package cli_test

import (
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
