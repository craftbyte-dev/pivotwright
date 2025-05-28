package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestNeed(t *testing.T) {
	r := run("need", seasonFile(t, maizeSeason+"}"), julyWeather)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	// planted on 1 May, maize is in development to 9 July and mid season after
	lines := strings.Split(r.out, "\n")
	if !strings.Contains(lines[1], "development") || !strings.Contains(lines[1], " 9 ") || !strings.Contains(lines[2], "mid season") || !strings.Contains(lines[2], " 5 ") || !strings.Contains(lines[3], "all") || !strings.Contains(lines[3], " 14 ") {
		t.Errorf("%q", lines[:4])
	}
	if !strings.Contains(r.out, "the crop wants") || !strings.Contains(r.out, "at 85% efficiency") {
		t.Errorf("%s", r.out)
	}
	adj := run("need", "--adjust", "--units", "metric", seasonFile(t, maizeSeason+"}"), julyWeather)
	if adj.code != cli.OK || !strings.Contains(adj.out, "coefficients adjusted for") || !strings.Contains(adj.out, " mm") {
		t.Errorf("%+v", adj)
	}
}

func TestNeedMistakes(t *testing.T) {
	good := seasonFile(t, maizeSeason+"}")
	if r := run("need", good); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("need", machineFile(t, north), julyWeather); r.code != cli.Failed || !strings.Contains(r.err, `"season"`) {
		t.Errorf("%+v", r)
	}
	noRH := csvFile(t, "date,tmax (C),tmin (C),wind (m/s)\n2025-07-01,30,15,2\n")
	if r := run("need", "--adjust", good, noRH); r.code != cli.Failed || !strings.Contains(r.err, "no minimum humidity") {
		t.Errorf("%+v", r)
	}
	if r := run("need", good, csvFile(t, "date,tmax (C)\n2025-07-01,30\n")); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("need", good, "/no/weather.csv"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
