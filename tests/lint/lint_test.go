package lint_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/lint"
)

const north = `{
  "name": "North quarter",
  "units": "us",
  "spans": [
    {"count": 5, "length": "180 ft", "pipe": "6 5/8", "spacing": "114 in"},
    {"count": 2, "length": "180 ft", "pipe": "6", "spacing": "114 in"}
  ],
  "overhang": {"length": "82 ft", "pipe": "4 1/2", "spacing": "57 in"},
  "flow": "800 gpm",
  "endPressure": "25 psi",
  "regulator": "15 psi",
  "drop": "8 ft",
  "speed": "9 ft/min"
}`

func check(t *testing.T, text string) []lint.Finding {
	t.Helper()
	f, err := config.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	found, err := lint.Check(f)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func has(found []lint.Finding, key string, level lint.Level) bool {
	for _, f := range found {
		if f.Key == key && f.Level == level {
			return true
		}
	}
	return false
}

func TestAGoodMachine(t *testing.T) {
	if found := check(t, north); len(found) != 0 {
		t.Errorf("%+v", found)
	}
	if _, any := lint.Worst(nil); any {
		t.Error("no findings had a level")
	}
}

func TestSlips(t *testing.T) {
	cases := []struct {
		from, to, key string
		level         lint.Level
	}{
		{`"drop": "8 ft"`, `"drop": "8 ft", "sprinkler": {"type": "lepa"}`, "spans[0].spacing", lint.Warning},
		{`"regulator": "15 psi"`, `"regulator": "25 psi"`, "regulator", lint.Warning},
		{`"regulator": "15 psi"`, `"regulator": "12 psi"`, "regulator", lint.Note},
		{`"drop": "8 ft"`, `"drop": "1 ft", "sprinkler": {"type": "impact"}`, "endPressure", lint.Warning},
		{`"800 gpm"`, `"1200 gpm"`, "spans[0].pipe", lint.Warning},
		{`"800 gpm"`, `"400 gpm"`, "flow", lint.Warning},
		{`"drop": "8 ft"`, `"drop": "16 ft"`, "drop", lint.Warning},
		{`"length": "82 ft"`, `"length": "110 ft"`, "overhang", lint.Note},
		{`"drop": "8 ft"`, `"drop": "8 ft", "endGun": {"nozzle": "0.6 in"}`, "endGun", lint.Note},
		{`"drop": "8 ft"`, `"drop": "8 ft", "soil": {"texture": "loam"}, "season": {"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 41}, "depth": "0.1 in"}`, "season.depth", lint.Warning},
		{`"drop": "8 ft"`, `"drop": "8 ft", "soil": {"texture": "loam", "storage": "2 in"}`, "soil.storage", lint.Note},
		{`"drop": "8 ft"`, `"drop": "8 ft", "sprinkler": {"type": "lepa"}`, "sprinkler", lint.Warning},
		{`"drop": "8 ft"`, `"drop": "8 ft", "sprinkler": {"type": "impact"}`, "sprinkler", lint.Note},
		{`"drop": "8 ft"`, `"drop": "8 ft", "supply": {"lift": "100 ft", "main": {"length": "2000 ft", "pipe": "6 in"}}`, "supply.main.pipe", lint.Note},
		{`"drop": "8 ft"`, `"drop": "8 ft", "soil": {"texture": "clay"}, "season": {"crop": "maize", "planted": "2025-05-01", "site": {"latitude": 41}, "depth": "1 in"}`, "season.depth", lint.Warning},
	}
	for _, c := range cases {
		if !strings.Contains(north, c.from) {
			t.Fatalf("no %q to replace", c.from)
		}
		found := check(t, strings.Replace(north, c.from, c.to, 1))
		if !has(found, c.key, c.level) {
			t.Errorf("%s: no %v on %s in %+v", c.to, c.level, c.key, found)
		}
	}
	// a field near enough round, 8 ft past the circle: a gun told to run on the least
	// scrap of field throws most of its water over the boundary
	var corners []string
	for i := 0; i < 36; i++ {
		a := float64(i) * math.Pi / 18
		corners = append(corners, fmt.Sprintf("[%.1f, %.1f]", 1350*math.Cos(a), 1350*math.Sin(a)))
	}
	round := `"drop": "8 ft", "endGun": {"nozzle": "0.6 in", "cover": 0.05}, "field": {"unit": "ft", "pivot": [0, 0], "boundary": [` + strings.Join(corners, ", ") + `]}`
	if found := check(t, strings.Replace(north, `"drop": "8 ft"`, round, 1)); !has(found, "endGun.cover", lint.Warning) {
		t.Errorf("%+v", found)
	}
	// 1500 gpm on 129.9 acres, on outlets close enough for the nozzles to carry it
	heavy := strings.ReplaceAll(strings.Replace(north, "800 gpm", "1500 gpm", 1), "114 in", "57 in")
	if found := check(t, heavy); !has(found, "flow", lint.Note) {
		t.Errorf("%+v", found)
	}
	if lint.Warning.String() != "warning" || lint.Note.String() != "note" {
		t.Error("level names")
	}
}

func TestCheckRefuses(t *testing.T) {
	f, _ := config.Parse([]byte(strings.Replace(north, "800 gpm", "90000 gpm", 1)))
	if _, err := lint.Check(f); err == nil {
		t.Error("a machine that cannot be designed was looked over")
	}
}
