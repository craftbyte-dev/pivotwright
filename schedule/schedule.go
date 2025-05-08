// Package schedule runs a pivot through a season, a day at a time.
//
// A pivot cannot water its whole field at once: a turn takes from half a day to several
// days, so the ground just behind the lateral is freshly watered while the ground just
// ahead of it has gone longest without. The field is split into sectors, each with its
// own root zone balance. Each day the pivot works its way round for the hours it may run,
// watering a sector only when the sector has room for what a pass puts on, and waits
// otherwise. A machine with too little capacity falls behind in a hot spell, and the
// sectors furthest behind it go short.
package schedule

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/balance"
)

// Pivot is how the machine runs.
type Pivot struct {
	Turn       float64 // seconds a turn takes at the timer setting in use
	Depth      float64 // gross depth a pass puts on, m
	Efficiency float64 // share of the gross depth that reaches the root zone
	Hours      float64 // hours a day the machine may run
	Sectors    int     // pieces the field is split into
	Start      float64 // where the lateral stands on the first day, as a share of a turn
	// Wiper is a machine on part of a circle: it runs to the end of its arc, reverses
	// and runs back, so Turn is a pass over the arc and the sectors split the arc.
	Wiper bool
}

// Validate reports a machine that cannot be run.
func (p Pivot) Validate() error {
	switch {
	case !(p.Turn > 0):
		return errors.New("a turn must take some time")
	case !(p.Depth > 0):
		return errors.New("a pass must put some water on")
	case !(p.Efficiency > 0 && p.Efficiency <= 1):
		return fmt.Errorf("an application efficiency of %g", p.Efficiency)
	case !(p.Hours > 0 && p.Hours <= 24):
		return fmt.Errorf("%g running hours a day", p.Hours)
	case p.Sectors < 4 || p.Sectors > 720:
		return fmt.Errorf("%d sectors; use 4 to 720", p.Sectors)
	case p.Start < 0 || p.Start >= 1:
		return fmt.Errorf("a starting place of %g of a turn", p.Start)
	}
	return nil
}

// Net is what a pass leaves in the root zone.
func (p Pivot) Net() float64 { return p.Depth * p.Efficiency }

// Daily is one day of the season across the field.
type Daily struct {
	Day       int
	ET0, Rain float64
	Ran       float64 // hours the machine ran
	Sectors   int     // sectors it watered
	Mean      float64 // mean depletion at the end of the day, m
	Worst     float64 // greatest depletion
	RAW       float64
	Stressed  int // sectors short of water
}

// Sector is one sector's season.
type Sector struct {
	Passes   int
	Stressed int // days short of water
	Drained  float64
	ETc      float64
}

// Result is a season.
type Result struct {
	Days     []Daily
	Sectors  []Sector
	Turns    float64 // turns made
	Hours    float64 // hours run
	Gross    float64 // gross depth applied, averaged over the field, m
	Stressed int     // sector days short of water
}

// WorstSector is the sector with the most days short of water.
func (r Result) WorstSector() (int, Sector) {
	best := 0
	for i, s := range r.Sectors {
		if s.Stressed > r.Sectors[best].Stressed {
			best = i
		}
	}
	return best, r.Sectors[best]
}

// next is the sector the machine moves into after `at`: round the circle, or for a wiper
// on to the end of its arc and back.
func next(at int, dir *int, n int, wiper bool) int {
	if !wiper {
		return (at + 1) % n
	}
	if at+*dir < 0 || at+*dir >= n {
		*dir = -*dir
		return at
	}
	return at + *dir
}

// Simulate runs the season from `first` days after planting, one entry of days a day.
func Simulate(f balance.Field, p Pivot, first int, days []balance.Day) (Result, error) {
	if err := f.Validate(); err != nil {
		return Result{}, err
	}
	if err := p.Validate(); err != nil {
		return Result{}, err
	}
	n := p.Sectors
	states := make([]balance.State, n)
	for i := range states {
		states[i].Depletion = f.Start
	}
	res := Result{Sectors: make([]Sector, n), Days: make([]Daily, len(days))}
	cross := p.Turn / float64(n) / 3600 // hours to cross a sector
	net := p.Net()
	at := int(math.Floor(p.Start * float64(n)))
	into := 0.0 // hours already spent crossing sector at
	dir := 1    // which way round the machine is going
	for d, in := range days {
		if in.ET0 < 0 || in.Rain < 0 || math.IsNaN(in.ET0+in.Rain) {
			return Result{}, fmt.Errorf("day %d: ET0 %v and rain %v", d, in.ET0, in.Rain)
		}
		irr := make([]float64, n)
		left := p.Hours
		watered := 0
		for left > 1e-9 && watered < n {
			// a sector is only started when it has room for the pass; once started the
			// machine carries on through it, into the next day if need be
			if into == 0 && states[at].Depletion < net {
				break
			}
			use := math.Min(left, cross-into)
			into += use
			left -= use
			if into >= cross-1e-9 {
				irr[at] += net
				res.Sectors[at].Passes++
				watered++
				into = 0
				at = next(at, &dir, n, p.Wiper)
			}
		}
		ran := p.Hours - left
		res.Hours += ran
		res.Turns += ran / cross / float64(n)
		res.Gross += float64(watered) / float64(n) * p.Depth
		day := Daily{Day: first + d, ET0: in.ET0, Rain: in.Rain, Ran: ran, Sectors: watered}
		sum := 0.0
		for k := range states {
			states[k] = f.Step(states[k], first+d, balance.Day{ET0: in.ET0, Rain: in.Rain, Irrigation: irr[k]})
			s := states[k]
			res.Sectors[k].Drained += s.Drained
			res.Sectors[k].ETc += s.ETc
			if s.Stressed() {
				res.Sectors[k].Stressed++
				day.Stressed++
			}
			sum += s.Depletion
			day.Worst = math.Max(day.Worst, s.Depletion)
			day.RAW = s.RAW
		}
		day.Mean = sum / float64(n)
		res.Stressed += day.Stressed
		res.Days[d] = day
	}
	return res, nil
}
