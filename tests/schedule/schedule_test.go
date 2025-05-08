package schedule_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/balance"
	"github.com/craftbyte-dev/pivotwright/crop"
	"github.com/craftbyte-dev/pivotwright/schedule"
	"github.com/craftbyte-dev/pivotwright/soil"
)

func field() balance.Field {
	return balance.Field{Crop: crop.Crops["maize"], Available: soil.Textures["silt loam"].Available}
}

func season(et0 float64) []balance.Day {
	days := make([]balance.Day, 150)
	for i := range days {
		days[i].ET0 = et0
	}
	return days
}

// a quarter section pivot: 25 mm in 63 hours, 85 percent reaching the roots
func pivot() schedule.Pivot {
	return schedule.Pivot{Turn: 63 * 3600, Depth: 0.025, Efficiency: 0.85, Hours: 24, Sectors: 36}
}

func TestEnoughCapacityKeepsUp(t *testing.T) {
	// 25 mm in 63 hours is about 9.5 mm a day gross, 8.1 net, against a peak use of
	// 1.2 x 6 = 7.2 mm
	res, err := schedule.Simulate(field(), pivot(), 0, season(0.006))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stressed != 0 {
		_, worst := res.WorstSector()
		t.Errorf("%d sector days short; worst %+v", res.Stressed, worst)
	}
	if res.Turns < 10 || res.Hours <= 0 || res.Hours > 150*24 {
		t.Errorf("%v turns in %v hours", res.Turns, res.Hours)
	}
	// it waits early in the season when the crop uses little
	if res.Days[5].Ran > 0 && res.Days[6].Ran > 0 && res.Days[7].Ran > 0 && res.Days[8].Ran > 0 {
		t.Error("the pivot never waited for a small crop")
	}
	// a turn's water lands as each sector is finished, so the gross trails the turns
	// by at most the sector in hand
	if d := res.Turns*0.025 - res.Gross; d < -1e-12 || d > 0.025/36+1e-12 {
		t.Errorf("gross %v for %v turns", res.Gross, res.Turns)
	}
}

func TestTooLittleCapacityFallsBehind(t *testing.T) {
	p := pivot()
	p.Hours = 12 // half the day off for the electricity tariff
	res, err := schedule.Simulate(field(), p, 0, season(0.007))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stressed == 0 {
		t.Fatal("half the hours kept up with 8.4 mm a day")
	}
	i, worst := res.WorstSector()
	if worst.Stressed == 0 || i < 0 {
		t.Errorf("%+v", worst)
	}
	// the stress comes with the full canopy, not in the first weeks
	for _, d := range res.Days[:30] {
		if d.Stressed > 0 {
			t.Fatalf("stressed on day %d", d.Day)
		}
	}
	full, _ := schedule.Simulate(field(), pivot(), 0, season(0.007))
	if full.Stressed >= res.Stressed {
		t.Errorf("full hours %d against half %d", full.Stressed, res.Stressed)
	}
}

func TestSectorsAndRain(t *testing.T) {
	days := season(0.006)
	for i := 60; i < 150; i += 7 {
		days[i].Rain = 0.03
	}
	dry, _ := schedule.Simulate(field(), pivot(), 0, season(0.006))
	wet, _ := schedule.Simulate(field(), pivot(), 0, days)
	if wet.Gross >= dry.Gross {
		t.Errorf("rain saved no water: %v against %v", wet.Gross, dry.Gross)
	}
	passes := 0
	for _, s := range dry.Sectors {
		passes += s.Passes
	}
	if d := dry.Turns - float64(passes)/36; d < -1e-9 || d > 1.0/36 {
		t.Errorf("%d passes for %v turns", passes, dry.Turns)
	}
	for _, d := range dry.Days {
		if d.Worst < d.Mean-1e-12 || d.Ran > 24 {
			t.Fatalf("%+v", d)
		}
	}
}

// A machine allowed less time a day than a sector takes still gets round, a piece a day.
func TestShortDaysCarryOver(t *testing.T) {
	p := pivot()
	p.Hours = 1 // a sector takes 63 / 36 = 1.75 h
	res, err := schedule.Simulate(field(), p, 60, season(0.007)[:40])
	if err != nil {
		t.Fatal(err)
	}
	partial := 0
	for _, d := range res.Days {
		if d.Ran > 1+1e-12 {
			t.Fatalf("day %d ran %v h", d.Day, d.Ran)
		}
		if d.Ran > 0 && d.Sectors == 0 {
			partial++
		}
	}
	if res.Gross == 0 || partial == 0 {
		t.Errorf("gross %v, %d days part way through a sector", res.Gross, partial)
	}
	if res.Stressed == 0 {
		t.Error("an hour a day kept up in mid season")
	}
}

func TestStartingMidSeason(t *testing.T) {
	res, err := schedule.Simulate(field(), pivot(), 80, season(0.006)[:20])
	if err != nil {
		t.Fatal(err)
	}
	if res.Days[0].Day != 80 || res.Days[19].Day != 99 {
		t.Errorf("days %d to %d", res.Days[0].Day, res.Days[19].Day)
	}
	// mid season roots are full depth from the first day
	// silt loam's 0.168 m over full roots at p 0.462 is 0.078 m
	if res.Days[0].RAW < 0.07 {
		t.Errorf("RAW %v", res.Days[0].RAW)
	}
}

func TestSimulateRefuses(t *testing.T) {
	cases := map[string]func(*schedule.Pivot){
		"some time":      func(p *schedule.Pivot) { p.Turn = 0 },
		"some water":     func(p *schedule.Pivot) { p.Depth = 0 },
		"efficiency":     func(p *schedule.Pivot) { p.Efficiency = 1.2 },
		"running hours":  func(p *schedule.Pivot) { p.Hours = 30 },
		"sectors":        func(p *schedule.Pivot) { p.Sectors = 2 },
		"starting place": func(p *schedule.Pivot) { p.Start = 1 },
	}
	for want, change := range cases {
		p := pivot()
		change(&p)
		if _, err := schedule.Simulate(field(), p, 0, season(0.005)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	f := field()
	f.Available = 0
	if _, err := schedule.Simulate(f, pivot(), 0, season(0.005)); err == nil {
		t.Error("a bad field")
	}
	days := season(0.005)
	days[3].ET0 = -1
	if _, err := schedule.Simulate(field(), pivot(), 0, days); err == nil {
		t.Error("negative ET0")
	}
}

func TestWiperReversesAtTheEnds(t *testing.T) {
	p := pivot()
	p.Wiper = true
	p.Sectors = 12
	res, err := schedule.Simulate(field(), p, 60, season(0.007)[:60])
	if err != nil {
		t.Fatal(err)
	}
	// the end sectors are passed twice in a row on each reversal, the middle ones once
	// each way, so the ends get no fewer passes than the middle
	ends := res.Sectors[0].Passes + res.Sectors[11].Passes
	middle := res.Sectors[5].Passes + res.Sectors[6].Passes
	if ends < middle-2 || res.Gross == 0 {
		t.Errorf("ends %d middle %d", ends, middle)
	}
	round := pivot()
	round.Sectors = 12
	r2, _ := schedule.Simulate(field(), round, 60, season(0.007)[:60])
	if r2.Gross == 0 || res.Sectors[0].Passes == r2.Sectors[0].Passes && res.Sectors[11].Passes == r2.Sectors[11].Passes && res.Sectors[5].Passes == r2.Sectors[5].Passes {
		t.Error("a wiper ran the same as a full circle")
	}
}
