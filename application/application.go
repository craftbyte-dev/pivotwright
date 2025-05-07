// Package application works out how much water a pivot puts on and how long a turn
// takes.
//
// The last tower sets the pace: it runs on a percent timer, moving for that share of
// each minute at its full speed, and every tower inside it keeps the lateral straight.
// Everything the nozzles pass in a turn spreads over the circle they water, so the depth
// applied is the flow times the time a turn takes, over the area.
package application

import (
	"fmt"
	"math"
)

// Machine is what the depth applied depends on.
type Machine struct {
	Flow      float64 // what the nozzles pass, m3/s
	Area      float64 // ground watered in a turn, m2
	LastTower float64 // radius of the last tower, m
	Speed     float64 // the last tower's full speed, m/s
	// Sweep is the degrees a pass covers, for a machine on part of a circle that runs to
	// the end of its arc and back; 0 or 360 for a full circle. Area is then the area the
	// arc waters.
	Sweep float64
}

func (m Machine) share() float64 {
	if m.Sweep <= 0 || m.Sweep >= 360 {
		return 1
	}
	return m.Sweep / 360
}

// Validate reports anything that leaves the depth undefined.
func (m Machine) Validate() error {
	switch {
	case !(m.Flow > 0):
		return fmt.Errorf("the flow must be above zero")
	case !(m.Area > 0):
		return fmt.Errorf("the watered area must be above zero")
	case !(m.LastTower > 0):
		return fmt.Errorf("the last tower must stand away from the pivot")
	case !(m.Speed > 0):
		return fmt.Errorf("the last tower's speed must be above zero")
	case m.Sweep < 0 || m.Sweep > 360:
		return fmt.Errorf("an arc of %g degrees", m.Sweep)
	}
	return nil
}

// Turn is the time a full turn, or a pass over the arc, takes at a timer setting between
// 0 and 100 percent.
func (m Machine) Turn(timer float64) float64 {
	return m.share() * 2 * math.Pi * m.LastTower / m.Speed / (timer / 100)
}

// Depth is the gross depth a turn puts on at a timer setting.
func (m Machine) Depth(timer float64) float64 { return m.Flow * m.Turn(timer) / m.Area }

// Daily is the gross depth the machine can put on in a day of running.
func (m Machine) Daily() float64 { return m.Flow * 86400 / m.Area }

// Least is the smallest depth a turn can put on: the depth at full speed.
func (m Machine) Least() float64 { return m.Depth(100) }

// TimerFor is the timer setting that puts on a gross depth in one turn.
func (m Machine) TimerFor(depth float64) (float64, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if !(depth > 0) {
		return 0, fmt.Errorf("the depth must be above zero")
	}
	least := m.Least()
	if depth < least*(1-1e-9) {
		return 0, fmt.Errorf("at full speed a turn puts on %.1f mm; less than that cannot be applied in one turn", least*1000)
	}
	return math.Min(100, 100*(least/depth)), nil
}

// Setting is one row of a timer chart.
type Setting struct {
	Timer float64 // percent
	Turn  float64 // seconds
	Depth float64 // metres
}

// Chart lists the turn time and depth at each of the timer settings.
func (m Machine) Chart(timers []float64) ([]Setting, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	out := make([]Setting, 0, len(timers))
	for _, t := range timers {
		if !(t > 0 && t <= 100) {
			return nil, fmt.Errorf("a timer setting of %g percent", t)
		}
		out = append(out, Setting{Timer: t, Turn: m.Turn(t), Depth: m.Depth(t)})
	}
	return out, nil
}

// Settings are the timer settings a chart lists by default.
var Settings = []float64{100, 90, 80, 70, 60, 50, 40, 30, 20, 15, 10, 5}
