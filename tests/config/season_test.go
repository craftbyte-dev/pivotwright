package config_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/units"
)

func withSeason(season, soil string) string {
	extra := `"drop": "8 ft", "season": ` + season
	if soil != "" {
		extra += `, "soil": ` + soil
	}
	return strings.Replace(north, `"drop": "8 ft"`, extra, 1)
}

const maize = `{"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 41.2, "elevation": "1200 ft", "windAt": "10 ft"}, "depth": "1 in"`

func TestSeason(t *testing.T) {
	f, err := config.Parse([]byte(withSeason(maize+`, "hours": 20, "efficiency": 0.9, "sectors": 72, "stages": [25, 40, 50, 35]}`, `{"texture": "silt loam", "available": "2 in/ft"}`)))
	if err != nil {
		t.Fatal(err)
	}
	s := f.Season
	if !s.Given || s.Crop.Name != "maize" || s.Crop.Stages != [4]int{25, 40, 50, 35} || s.Planted.YearDay() != 121 {
		t.Errorf("%+v", s)
	}
	if s.Site.Latitude != 41.2 || math.Abs(s.Site.Elevation-1200*units.Foot) > 1e-9 || math.Abs(s.Site.WindAt-10*units.Foot) > 1e-12 {
		t.Errorf("%+v", s.Site)
	}
	if math.Abs(s.Depth-units.Inch) > 1e-15 || s.Hours != 20 || s.Efficiency != 0.9 || s.Sectors != 72 {
		t.Errorf("%+v", s)
	}
	if math.Abs(f.Landing.Soil.Available-2.0/12) > 1e-12 {
		t.Errorf("available %v", f.Landing.Soil.Available)
	}
	d, _ := config.Parse([]byte(withSeason(maize+"}", "")))
	if d.Season.Hours != 24 || d.Season.Efficiency != 0.85 || d.Season.Sectors != 36 || d.Season.Crop.Stages != [4]int{30, 40, 50, 30} {
		t.Errorf("defaults %+v", d.Season)
	}
	none, _ := config.Parse([]byte(north))
	if none.Season.Given {
		t.Error("a file without a season has one")
	}
}

func TestSeasonMistakes(t *testing.T) {
	cases := map[string]string{
		`{}`:                                  "season.crop: is needed",
		`{"crop": "hops"}`:                    `no crop "hops"`,
		`{"crop": "maize", "stages": [1, 2]}`: "four stages, not 2",
		`{"crop": "maize", "stages": [0, 2, 3, 4]}`:                                                 "season.stages: maize: stage 1 lasts 0 days",
		`{"crop": "maize", "planted": "May"}`:                                                       `season.planted: "May" is not a date`,
		`{"crop": "maize", "planted": "2025-05-01"}`:                                                "season.site.latitude: is needed",
		`{"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 75}}`:                      "not a latitude pivots",
		`{"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 40, "elevation": "high"}}`: "season.site.elevation:",
		`{"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 40, "windAt": "2"}}`:       "season.site.windAt:",
		`{"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 40}}`:                      "season.depth: is needed",
		`{"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 40}, "depth": "0 in"}`:     "a pass must put some water on",
		maize + `, "hours": 30}`:     "season.hours: 30",
		maize + `, "efficiency": 0}`: "season.efficiency: 0",
		maize + `, "sectors": 3}`:    "season.sectors: 3",
	}
	for season, want := range cases {
		if _, err := config.Parse([]byte(withSeason(season, ""))); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	for soil, want := range map[string]string{
		`{"texture": "loam", "available": "2 in"}`:      "is not a depth of water a depth of soil",
		`{"texture": "loam", "available": "2 gal/ft"}`:  `"2 gal" is not a depth`,
		`{"texture": "loam", "available": "2 in/acre"}`: `"acre" is not a unit of soil depth`,
		`{"texture": "loam", "available": "11 in/ft"}`:  "more water than soil holds",
	} {
		if _, err := config.Parse([]byte(withSeason(maize+"}", soil))); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}
