// Package lint looks a machine file over for the slips that read without error but make
// a poor machine: sprinklers too far apart for their throw, regulators set above what the
// pipe can give them, water run too fast down the first span.
package lint

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/application"
	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/nozzle"
	"github.com/craftbyte-dev/pivotwright/units"
)

// Level is how much a note matters.
type Level int

const (
	// Note is worth knowing.
	Note Level = iota
	// Warning is likely a mistake or a poor machine.
	Warning
)

func (l Level) String() string {
	if l == Warning {
		return "warning"
	}
	return "note"
}

// Finding is one thing lint found.
type Finding struct {
	Level Level
	Key   string // where in the file
	Text  string
}

// least is the pressure each kind of sprinkler wants at its nozzle.
var least = map[string]float64{
	"spray plate": 6 * units.PSI, "rotator": 10 * units.PSI, "impact sprinkler": 25 * units.PSI, "LEPA bubbler": 6 * units.PSI,
}

// Check looks the file over.
func Check(f config.File) ([]Finding, error) {
	var out []Finding
	add := func(l Level, key, format string, a ...any) {
		out = append(out, Finding{l, key, fmt.Sprintf(format, a...)})
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return nil, err
	}
	throw := f.Landing.Device.Throw
	for i, s := range f.Machine.Spans {
		if s.Spacing > throw/2 {
			add(Warning, fmt.Sprintf("spans[%d].spacing", i), "outlets %s m apart under a %s m throw overlap too little to water evenly; keep them within half the throw", num(s.Spacing), num(throw))
			break
		}
	}
	if f.Spec.Regulator > 0 {
		lowest := f.Spec.End + f.Spec.Drop*hydraulics.Gamma
		if need := f.Spec.Regulator + nozzle.NewRegulator(f.Spec.Regulator).Margin; lowest < need {
			add(Warning, "regulator", "a %s psi regulator wants %s psi, and the last outlet's drop gets %s psi", num(units.In(f.Spec.Regulator, units.Pressure, "psi")), num(units.In(need, units.Pressure, "psi")), num(units.In(lowest, units.Pressure, "psi")))
		}
		if !nozzle.Standard(f.Spec.Regulator) {
			add(Note, "regulator", "%s psi is not a setting regulators are sold at", num(units.In(f.Spec.Regulator, units.Pressure, "psi")))
		}
	}
	last := p.Sprinklers[len(p.Sprinklers)-1]
	if want, ok := least[f.Landing.Device.Name]; ok && last.Nozzle < want {
		add(Warning, "endPressure", "the last %s gets %s psi at its nozzle, less than the %s psi it wants", f.Landing.Device.Name, num(units.In(last.Nozzle, units.Pressure, "psi")), num(units.In(want, units.Pressure, "psi")))
	}
	if d := f.Machine.Spans[0].Pipe; d > 0 {
		v := (p.Flow + f.Spec.Conditions.EndFlow) / (math.Pi * d * d / 4)
		if v > 2.5 {
			add(Warning, "spans[0].pipe", "water runs %s m/s down the first span; above 2.5 m/s friction and surges climb fast", num(v))
		}
	}
	capacity := units.In(p.Flow/f.Watered()*units.Acre, units.Flow, "gpm")
	switch {
	case capacity < 4:
		add(Warning, "flow", "%s gpm an acre is little for a pivot; it will fall behind in any hot spell", num(capacity))
	case capacity > 11:
		add(Note, "flow", "%s gpm an acre is more than a pivot usually carries; check the runoff", num(capacity))
	}
	if f.Spec.Drop > 4.5 {
		add(Warning, "drop", "a %s m drop hangs below a pivot's usual pipe height", num(f.Spec.Drop))
	}
	if f.Machine.Overhang.Length > 30 {
		add(Note, "overhang", "a %s m overhang is long; check the maker allows it", num(f.Machine.Overhang.Length))
	}
	if f.EndGun.Given && !f.Field.Given {
		add(Note, "endGun", "without a field boundary the end gun is taken to run all the way round")
	}
	if f.Season.Given && f.Speed > 0 {
		app := application.Machine{Flow: p.Flow, Area: f.Watered(), LastTower: f.Machine.LastTower(), Speed: f.Speed, Sweep: f.Arc.Sweep()}
		if f.Season.Depth < app.Least() {
			add(Warning, "season.depth", "a pass cannot put on as little as %s mm; at full speed it puts on %s mm", num(f.Season.Depth*1000), num(app.Least()*1000))
		}
	}
	if f.Landing.HasSoil && f.Landing.Storage > 0.03 {
		add(Note, "soil.storage", "%s mm of surface storage takes basin tillage or dammer diking", num(f.Landing.Storage*1000))
	}
	return out, nil
}

func num(v float64) string {
	if math.Abs(v) >= 10 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}

// Worst is the highest level among the findings, and whether there were any.
func Worst(fs []Finding) (Level, bool) {
	worst, any := Note, false
	for _, f := range fs {
		any = true
		if f.Level > worst {
			worst = f.Level
		}
	}
	return worst, any
}
