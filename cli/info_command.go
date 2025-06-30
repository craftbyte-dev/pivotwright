package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("info", command{
		summary: "the machine: spans, towers, length, area and outlets",
		usage:   "pivotwright info [--json] [--units metric|us] <machine.json>",
		run:     runInfo,
	})
}

func runInfo(e env, args []string) error {
	fs := flags("info")
	override := unitsFlag(fs)
	asJSON := fs.Bool("json", false, "write the machine as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	m := f.Machine
	if *asJSON {
		towers := make([]float64, 0, len(m.Spans))
		for _, r := range m.Towers() {
			towers = append(towers, round(r, 3))
		}
		doc := map[string]any{
			"name": f.Name, "spans": len(m.Spans), "overhang_m": round(m.Overhang.Length, 3), "length_m": round(m.Length(), 3),
			"towers_m": towers, "outlets": len(m.Outlets()), "watered_ha": round(f.Watered()/1e4, 3),
			"flow_L_s": round(f.Spec.Flow*1000, 3), "arc_deg": round(f.Arc.Sweep(), 1),
		}
		if f.Speed > 0 {
			doc["speed_m_min"] = round(f.Speed*60, 3)
			doc["turn_h"] = round(f.Arc.Share()*2*math.Pi*m.LastTower()/f.Speed/3600, 2)
		}
		return writeJSON(e, doc)
	}
	name := f.Name
	if name == "" {
		name = "(unnamed machine)"
	}
	w := e.stdout
	fmt.Fprintln(w, name)
	fmt.Fprintf(w, "  %d spans and %s of overhang, %s to the end of the lateral\n", len(m.Spans), d.length(m.Overhang.Length), d.length(m.Length()))
	towers := make([]string, 0, len(m.Spans))
	for _, r := range m.Towers() {
		towers = append(towers, number(r/d.lengthUnit(), 1))
	}
	fmt.Fprintf(w, "  towers at %s %s\n", strings.Join(towers, ", "), d.pick("m", "ft"))
	if f.Arc.Partial {
		fmt.Fprintf(w, "  %d outlets; the arc from %s to %s degrees, %s of the circle, waters %s\n", len(m.Outlets()), number(f.Arc.From, 0), number(f.Arc.To, 0), number(f.Arc.Sweep(), 0), d.area(f.Watered()))
	} else {
		fmt.Fprintf(w, "  %d outlets; a full turn waters %s\n", len(m.Outlets()), d.area(m.Area()))
	}
	fmt.Fprintf(w, "  system flow %s, %s\n", d.flow(f.Spec.Flow), d.capacity(f.Spec.Flow/f.Watered()))
	if f.Speed > 0 {
		turn := f.Arc.Share() * 2 * math.Pi * m.LastTower() / f.Speed
		what := "a turn"
		if f.Arc.Partial {
			what = "a pass over the arc"
		}
		fmt.Fprintf(w, "  the last tower runs %s, %s at full speed in %s\n", d.speed(f.Speed), what, hours(turn))
	}
	return nil
}

func (d display) lengthUnit() float64 {
	if d.us {
		return units.Foot
	}
	return 1
}

// capacity writes a flow per area the way each system does: gpm per acre, or L/s per
// hectare.
func (d display) capacity(perArea float64) string {
	if d.us {
		return number(units.In(perArea*units.Acre, units.Flow, "gpm"), 2) + " gpm/ac"
	}
	return number(units.In(perArea*1e4, units.Flow, "L/s"), 2) + " L/s per ha"
}

func (d display) speed(v float64) string {
	if d.us {
		return units.Format(v, units.Speed, "ft/min", 1)
	}
	return units.Format(v, units.Speed, "m/min", 2)
}
