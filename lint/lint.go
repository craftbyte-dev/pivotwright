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
	"github.com/craftbyte-dev/pivotwright/endgun"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
	"github.com/craftbyte-dev/pivotwright/losses"
	"github.com/craftbyte-dev/pivotwright/nozzle"
	"github.com/craftbyte-dev/pivotwright/pattern"
	"github.com/craftbyte-dev/pivotwright/uniformity"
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
	if f.EndGun.Given && f.Field.Given {
		r, added := f.Machine.Length(), f.EndGun.Gun.Added()
		arcs := endgun.Within(endgun.Arcs(f.Field.Boundary, f.Field.Pivot, r, added, f.EndGun.Cover), f.Arc.From, f.Arc.Sweep())
		if in, out := endgun.Coverage(f.Field.Boundary, f.Field.Pivot, r, added, arcs); in+out > 0 && out/(in+out) > 0.25 {
			add(Warning, "endGun.cover", "the end gun throws %s%% of its water past the boundary; raise the cover it needs to run", num(100*out/(in+out)))
		}
	}
	if m := f.Supply.System.Main; f.Supply.Given && m.Length > 0 {
		if v := (p.Flow + f.Spec.Conditions.EndFlow) / (math.Pi * m.Pipe * m.Pipe / 4); v > 1.5 {
			add(Note, "supply.main.pipe", "water runs %s m/s in the main; a size up would save pumping", num(v))
		}
	}
	if f.Season.Given && f.Speed > 0 {
		app := application.Machine{Flow: p.Flow, Area: f.Watered(), LastTower: f.Machine.LastTower(), Speed: f.Speed, Sweep: f.Arc.Sweep()}
		if f.Season.Depth < app.Least() {
			add(Warning, "season.depth", "a pass cannot put on as little as %s mm; at full speed it puts on %s mm", num(f.Season.Depth*1000), num(app.Least()*1000))
		}
	}
	var src []uniformity.Source
	for _, sp := range p.Sprinklers {
		if !sp.Plugged {
			src = append(src, uniformity.Source{Radius: sp.Radius, Flow: sp.Flow})
		}
	}
	if cans, err := uniformity.Predict(src, f.Landing.Device.Shape, throw, 86400, f.Machine.Length()/10, last.Radius, 1); err == nil {
		if res, err := uniformity.Score(cans, 0); err == nil && res.CU < 85 {
			add(Warning, "sprinkler", "the package should score a CU of %s%%; closer outlets or a wider throw would even it", num(res.CU))
		}
	}
	if f.Landing.HasSoil && f.Season.Given {
		l := f.Landing
		pass, err := pattern.PassAt(l.Device.Shape, p.Flow/f.Machine.Area(), last.Radius, throw, f.Season.Depth)
		if err == nil {
			if res, err := l.Soil.Pass(pass.Rate, pass.Duration, l.Soil.Deficit(l.Wetness), l.Storage); err == nil && res.Share() > 0.1 {
				add(Warning, "season.depth", "%s%% of a %s mm pass runs off at the end of the lateral", num(res.Share()*100), num(f.Season.Depth*1000))
			}
		}
	}
	// in a hot dry wind, 35 C, 20 percent humidity and 6 m/s, fine nozzles at high
	// pressure lose a share worth knowing about
	hot := losses.Weather{Temperature: 35, Humidity: 20, Wind: 6}
	var lost, flow float64
	for _, sp := range p.Sprinklers {
		if !sp.Plugged {
			lost += sp.Flow * losses.For(f.Landing.Device.Name, sp.Size.Bore, sp.Nozzle, hot)
			flow += sp.Flow
		}
	}
	if flow > 0 && lost/flow > 0.3 {
		add(Note, "sprinkler", "on a hot windy day the package loses %s%% of its water to drift and evaporation", num(100*lost/flow))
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
