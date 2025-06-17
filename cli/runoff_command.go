package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/pattern"
	"github.com/craftbyte-dev/pivotwright/svg"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("runoff", command{
		summary: "application rate against the soil's intake at each tower",
		usage:   "pivotwright runoff --depth D [--allow PERCENT] [--units metric|us] <machine.json>",
		run:     runRunoff,
	})
}

func runRunoff(e env, args []string) error {
	fs := flags("runoff")
	override := unitsFlag(fs)
	want := fs.String("depth", "", "the gross depth a turn puts on, such as 1 in or 25 mm")
	allow := fs.Float64("allow", 2, "percent of a pass that may run off before it is a finding")
	chart := fs.String("svg", "", "also draw the pass at the last outlet against the soil, to this file")
	asJSON := fs.Bool("json", false, "write the passes as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *want == "" {
		return usagef("give the depth a turn puts on with --depth")
	}
	depth, err := units.Parse(*want, units.Depth)
	if err != nil || !(depth > 0) {
		return usagef("--depth: %q is not a depth", *want)
	}
	if *allow < 0 || *allow > 100 {
		return usagef("--allow takes a percentage, not %g", *allow)
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	l := f.Landing
	if !l.HasSoil {
		return missing("soil", "for the water to land on")
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return err
	}
	capacity := p.Flow / f.Machine.Area()
	deficit := l.Soil.Deficit(l.Wetness)
	if *asJSON {
		return runoffJSON(e, f.Machine.Towers(), p.Sprinklers[len(p.Sprinklers)-1].Radius, capacity, depth, deficit, l, *allow)
	}
	fmt.Fprintf(e.stdout, "%s of %s on %s, %s wetted, the soil %s of the way to saturated\n\n",
		d.depth(depth), l.Device.Name, l.Soil.Name, d.length(l.Device.Throw), number(l.Wetness*100, 0)+"%")
	w := table(e.stdout)
	fmt.Fprintln(w, "\tradius\taverage\tpeak\twet for\tponds after\trunoff\t")
	worst := 0.0
	places := append(f.Machine.Towers(), p.Sprinklers[len(p.Sprinklers)-1].Radius)
	for i, r := range places {
		pass, err := pattern.PassAt(l.Device.Shape, capacity, r, l.Device.Throw, depth)
		if err != nil {
			return err
		}
		res, err := l.Soil.Pass(pass.Rate, pass.Duration, deficit, l.Storage)
		if err != nil {
			return err
		}
		name := fmt.Sprintf("tower %d", i+1)
		if i == len(places)-1 {
			name = "last outlet"
		}
		ponds := "never"
		if res.Ponding >= 0 {
			ponds = minutes(res.Ponding)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s%%\t\n", name, d.length(r), d.rate(pass.Average), d.rate(pass.Peak), minutes(pass.Duration), ponds, number(res.Share()*100, 1))
		if res.Share() > worst {
			worst = res.Share()
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if *chart != "" {
		end := places[len(places)-1]
		pass, _ := pattern.PassAt(l.Device.Shape, capacity, end, l.Device.Throw, depth)
		if err := runoffChart(e, d, *chart, f.Name, pass, l, deficit); err != nil {
			return err
		}
	}
	if worst*100 > *allow {
		fmt.Fprintf(e.stdout, "\nup to %s%% runs off, more than the %s%% allowed: a wider throw, more storage or a lighter turn would help\n", number(worst*100, 1), number(*allow, 1))
		return errFindings
	}
	return nil
}

func minutes(seconds float64) string { return number(seconds/60, 1) + " min" }

// runoffChart draws a pass against what the soil can take through it.
func runoffChart(e env, d display, out, name string, pass pattern.Pass, l config.Landing, deficit float64) error {
	_, trace, err := l.Soil.Trace(pass.Rate, pass.Duration, deficit, l.Storage)
	if err != nil {
		return err
	}
	unit := d.pick("mm/h", "in/h")
	landing := svg.Series{Name: "landing", Colour: "#2e6da4", Fill: true}
	takes := svg.Series{Name: "the soil can take", Colour: "#a0522d"}
	// the soil takes without limit as the first water lands; keep the chart to scale
	top := 3 * pass.Peak
	for i, x := range trace {
		if i%20 != 0 && i != len(trace)-1 {
			continue
		}
		m := x.T / 60
		landing.X, landing.Y = append(landing.X, m), append(landing.Y, units.In(x.Rate, units.Rate, unit))
		takes.X, takes.Y = append(takes.X, m), append(takes.Y, units.In(math.Min(x.Capacity, top), units.Rate, unit))
	}
	title := "a pass at the last outlet"
	if name != "" {
		title = name + ": " + title
	}
	c := svg.Chart{Title: title, XLabel: "minutes into the pass", YLabel: unit, Series: []svg.Series{landing, takes}}
	return writeOut(e, out, c.Draw())
}

type passJSON struct {
	Name    string  `json:"name"`
	Radius  float64 `json:"radius_m"`
	Average float64 `json:"average_mm_h"`
	Peak    float64 `json:"peak_mm_h"`
	Wet     float64 `json:"wet_min"`
	Ponds   float64 `json:"ponds_min"` // -1 when it never ponds
	Runoff  float64 `json:"runoff_share"`
}

func runoffJSON(e env, towers []float64, end, capacity, depth, deficit float64, l config.Landing, allow float64) error {
	places := append(append([]float64(nil), towers...), end)
	rows := make([]passJSON, 0, len(places))
	worst := 0.0
	for i, r := range places {
		pass, err := pattern.PassAt(l.Device.Shape, capacity, r, l.Device.Throw, depth)
		if err != nil {
			return err
		}
		res, err := l.Soil.Pass(pass.Rate, pass.Duration, deficit, l.Storage)
		if err != nil {
			return err
		}
		name := fmt.Sprintf("tower %d", i+1)
		if i == len(places)-1 {
			name = "last outlet"
		}
		ponds := -1.0
		if res.Ponding >= 0 {
			ponds = round(res.Ponding/60, 2)
		}
		worst = math.Max(worst, res.Share())
		rows = append(rows, passJSON{name, round(r, 2), round(units.In(pass.Average, units.Rate, "mm/h"), 2), round(units.In(pass.Peak, units.Rate, "mm/h"), 2), round(pass.Duration/60, 2), ponds, round(res.Share(), 4)})
	}
	if err := writeJSON(e, rows); err != nil {
		return err
	}
	if worst*100 > allow {
		return errFindings
	}
	return nil
}
