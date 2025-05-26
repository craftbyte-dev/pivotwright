package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/hydraulics"
)

func init() {
	register("pressure", command{
		summary: "pressure and flow in the pipe at each tower, and around a sloping field",
		usage:   "pivotwright pressure [--bearing DEG] [--units metric|us] <machine.json>",
		run:     runPressure,
	})
}

func runPressure(e env, args []string) error {
	fs := flags("pressure")
	override := unitsFlag(fs)
	bearing := fs.Float64("bearing", math.NaN(), "show the lateral pointing along this compass bearing on a sloping field")
	asJSON := fs.Bool("json", false, "write the towers as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	if !math.IsNaN(*bearing) && (*bearing < 0 || *bearing >= 360) {
		return usagef("--bearing takes a compass bearing from 0 up to 360, not %g", *bearing)
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return err
	}
	shown := p
	if !math.IsNaN(*bearing) {
		c := f.Spec.Conditions
		c.Elevation = f.Ground.At(*bearing)
		if shown, err = p.Run(f.Machine, p.Inlet, c); err != nil {
			return err
		}
	}
	points, err := shown.Points(f.Machine)
	if err != nil {
		return err
	}
	if *asJSON {
		return pressureJSON(e, f.Machine.Towers(), shown, points)
	}
	w := table(e.stdout)
	fmt.Fprintln(w, "\tradius\tground\tflow in pipe\tfriction\tpressure\t")
	fmt.Fprintf(w, "pivot\t%s\t%s\t%s\t%s\t%s\t\n", d.length(0), d.length(0), d.flow(shown.Flow+f.Spec.Conditions.EndFlow), d.length(0), d.pressure(shown.Inlet))
	for i, r := range f.Machine.Towers() {
		pt, ok := lastBefore(points, r)
		if !ok {
			continue
		}
		fmt.Fprintf(w, "tower %d\t%s\t%s\t%s\t%s\t%s\t\n", i+1, d.length(r), d.length(pt.Rise), d.flow(pt.Flow), d.length(pt.Loss), d.pressure(pt.Pressure))
	}
	end := points[len(points)-1]
	fmt.Fprintf(w, "last outlet\t%s\t%s\t%s\t%s\t%s\t\n", d.length(end.Radius), d.length(end.Rise), d.flow(end.Flow), d.length(end.Loss), d.pressure(end.Pressure))
	if err := w.Flush(); err != nil {
		return err
	}
	if f.Ground.Slope == 0 {
		return nil
	}
	fmt.Fprintf(e.stdout, "\nthe field rises %s%% toward %s degrees; the package is designed pointing uphill\n", number(f.Ground.Slope*100, 1), number(f.Ground.Toward, 0))
	starved := false
	for _, pos := range []struct {
		name string
		turn float64
	}{{"uphill", 0}, {"across the slope", 90}, {"downhill", 180}} {
		run, err := p.Run(f.Machine, p.Inlet, conditionsAt(f, f.Ground.Toward+pos.turn))
		if err != nil {
			return err
		}
		last := run.Sprinklers[len(run.Sprinklers)-1]
		note := ""
		if n := starvedRegulators(f, run); n > 0 {
			note = fmt.Sprintf(", %s too short of pressure to regulate", count(n, "regulator"))
			starved = true
		}
		fmt.Fprintf(e.stdout, "  pointing %s: %s at the last outlet, %s through the nozzles%s\n", pos.name, d.pressure(last.Pipe), d.flow(run.Flow), note)
	}
	if starved {
		return errFindings
	}
	return nil
}

func conditionsAt(f config.File, bearing float64) hydraulics.Conditions {
	c := f.Spec.Conditions
	c.Elevation = f.Ground.At(math.Mod(bearing, 360))
	return c
}

func starvedRegulators(f config.File, p design.Package) int {
	if f.Spec.Regulator == 0 {
		return 0
	}
	n := 0
	for _, sp := range p.Sprinklers {
		if !sp.Plugged && !sp.Regulating {
			n++
		}
	}
	return n
}

// lastBefore is the last point at or inside radius r.
func lastBefore(points []hydraulics.Point, r float64) (hydraulics.Point, bool) {
	var out hydraulics.Point
	found := false
	for _, p := range points {
		if p.Radius > r {
			break
		}
		out, found = p, true
	}
	return out, found
}

type pointJSON struct {
	Name     string  `json:"name"`
	Radius   float64 `json:"radius_m"`
	Rise     float64 `json:"ground_m"`
	Flow     float64 `json:"flow_L_s"`
	Friction float64 `json:"friction_m"`
	Pressure float64 `json:"pressure_kPa"`
}

func pressureJSON(e env, towers []float64, p design.Package, points []hydraulics.Point) error {
	row := func(name string, pt hydraulics.Point) pointJSON {
		return pointJSON{Name: name, Radius: round(pt.Radius, 3), Rise: round(pt.Rise, 3), Flow: round(pt.Flow*1000, 3), Friction: round(pt.Loss, 3), Pressure: round(pt.Pressure/1000, 2)}
	}
	rows := []pointJSON{{Name: "pivot", Flow: round((p.Flow+p.Spec.Conditions.EndFlow)*1000, 3), Pressure: round(p.Inlet/1000, 2)}}
	for i, r := range towers {
		if pt, ok := lastBefore(points, r); ok {
			rows = append(rows, row(fmt.Sprintf("tower %d", i+1), pt))
		}
	}
	rows = append(rows, row("last outlet", points[len(points)-1]))
	return writeJSON(e, rows)
}
