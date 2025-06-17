package cli_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

func TestPressureJSON(t *testing.T) {
	r := run("pressure", "--json", machineFile(t, north))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	var rows []struct {
		Name     string  `json:"name"`
		Radius   float64 `json:"radius_m"`
		Pressure float64 `json:"pressure_kPa"`
		Flow     float64 `json:"flow_L_s"`
	}
	if err := json.Unmarshal([]byte(r.out), &rows); err != nil {
		t.Fatal(err)
	}
	// the pivot, seven towers and the last outlet; 36.9 psi at the pivot, 25 at the end
	if len(rows) != 9 || rows[0].Name != "pivot" || rows[8].Name != "last outlet" {
		t.Fatalf("%+v", rows)
	}
	if math.Abs(rows[0].Pressure-254.4) > 1 || math.Abs(rows[8].Pressure-172.4) > 0.1 || math.Abs(rows[0].Flow-50.45) > 0.05 {
		t.Errorf("%+v %+v", rows[0], rows[8])
	}
	for i := 1; i < len(rows); i++ {
		if rows[i].Pressure > rows[i-1].Pressure || rows[i].Radius <= rows[i-1].Radius {
			t.Errorf("row %d %+v after %+v", i, rows[i], rows[i-1])
		}
	}
}

func TestFieldJSON(t *testing.T) {
	r := run("field", "--json", machineFile(t, withField(quarterField+`, "endGun": {"nozzle": "0.6 in", "booster": "25 psi"}`)))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	var doc struct {
		Field   float64 `json:"field_ha"`
		Watered float64 `json:"watered_ha"`
		Dry     float64 `json:"dry_ha"`
		Gun     struct {
			Arcs []struct {
				From float64 `json:"from_deg"`
				To   float64 `json:"to_deg"`
			} `json:"arcs"`
			On float64 `json:"on_share"`
		} `json:"end_gun"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	// a quarter section is 64.75 ha
	if math.Abs(doc.Field-64.75) > 0.01 || math.Abs(doc.Watered+doc.Dry-doc.Field) > 0.002 || len(doc.Gun.Arcs) != 4 || doc.Gun.On <= 0 {
		t.Errorf("%+v", doc)
	}
	plain := run("field", "--json", machineFile(t, withField(quarterField)))
	if plain.code != cli.OK || json.Valid([]byte(plain.out)) == false {
		t.Errorf("%+v", plain)
	}
}

func TestRunoffJSON(t *testing.T) {
	r := run("runoff", "--json", "--depth", "1 in", machineFile(t, onSoil(`{"texture": "clay loam"}`, "")))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	var rows []struct {
		Name   string  `json:"name"`
		Peak   float64 `json:"peak_mm_h"`
		Ponds  float64 `json:"ponds_min"`
		Runoff float64 `json:"runoff_share"`
	}
	if err := json.Unmarshal([]byte(r.out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 8 || rows[7].Name != "last outlet" || rows[7].Peak <= rows[0].Peak || rows[7].Runoff <= rows[0].Runoff || rows[7].Ponds < 0 {
		t.Errorf("%+v", rows)
	}
	sand := run("runoff", "--json", "--depth", "0.5 in", machineFile(t, onSoil(`{"texture": "sand"}`, "")))
	if sand.code != cli.OK || !json.Valid([]byte(sand.out)) {
		t.Errorf("%+v", sand)
	}
}

func TestScheduleJSON(t *testing.T) {
	r := run("schedule", "--json", seasonFile(t, maizeSeason+"}"), julyWeather)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	var doc struct {
		Days []struct {
			Date  string  `json:"date"`
			Stage string  `json:"stage"`
			ET0   float64 `json:"et0_mm"`
		} `json:"days"`
		Turns float64 `json:"turns"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Days) != 14 || doc.Days[0].Date != "2025-07-01" || doc.Days[0].Stage != "development" || doc.Days[0].ET0 < 4 || doc.Turns <= 0 {
		t.Errorf("%+v", doc)
	}
	short := run("schedule", "--json", seasonOn(t, "sand", maizeSeason+`, "hours": 1}`), julyWeather)
	if short.code != cli.Findings || !json.Valid([]byte(short.out)) {
		t.Errorf("%+v", short)
	}
}
