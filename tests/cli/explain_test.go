package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestExplain(t *testing.T) {
	all := run("explain")
	if all.code != cli.OK || !strings.Contains(all.out, "CU: Heermann and Hein") || !strings.Contains(all.out, "crops: cotton") || !strings.Contains(all.out, "soils: sand") {
		t.Errorf("%+v", all)
	}
	cases := map[string]string{
		"cu":        "CU: Heermann and Hein",
		"end gun":   "end gun: A large sprinkler",
		"maize":     "maize: Kc 0.30, 1.20 and 0.35; stages of 30, 40, 50 and 30 days; roots to 1.2 m; p 0.55",
		"silt loam": "silt loam: Ks 6.5 mm/h, wetting front suction 167 mm, effective porosity 0.486, holds 140 mm",
	}
	for term, want := range cases {
		r := run(append([]string{"explain"}, strings.Fields(term)...)...)
		if r.code != cli.OK || !strings.Contains(r.out, want) {
			t.Errorf("%s: %+v", term, r)
		}
	}
}

func TestExplainSuggests(t *testing.T) {
	r := run("explain", "potatoe")
	if r.code != cli.Usage || !strings.Contains(r.err, `did you mean "potato"?`) {
		t.Errorf("%+v", r)
	}
	r = run("explain", "regulater")
	if r.code != cli.Usage || !strings.Contains(r.err, `did you mean "regulator"?`) {
		t.Errorf("%+v", r)
	}
	if r := run("explain", "photosynthesis"); r.code != cli.Usage || !strings.Contains(r.err, "explain lists every term") {
		t.Errorf("%+v", r)
	}
}
