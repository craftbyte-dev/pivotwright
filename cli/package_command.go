package cli

import (
	"encoding/json"
	"fmt"
	"math"
	"text/tabwriter"

	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("package", command{
		summary: "the sprinkler chart: a nozzle for every outlet",
		usage:   "pivotwright package [--json] [--units metric|us] <machine.json>",
		run:     runPackage,
	})
}

type sprinklerJSON struct {
	Outlet     int     `json:"outlet"`
	Radius     float64 `json:"radius_m"`
	Nozzle     string  `json:"nozzle"`
	PipeKPa    float64 `json:"pipe_kPa"`
	NozzleKPa  float64 `json:"nozzle_kPa"`
	Regulating bool    `json:"regulating"`
	Flow       float64 `json:"flow_L_min"`
	Want       float64 `json:"want_L_min"`
}

func runPackage(e env, args []string) error {
	fs := flags("package")
	override := unitsFlag(fs)
	asJSON := fs.Bool("json", false, "write the chart as JSON")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return err
	}
	if *asJSON {
		rows := make([]sprinklerJSON, 0, len(p.Sprinklers))
		for _, sp := range p.Sprinklers {
			name := sp.Size.String()
			if sp.Plugged {
				name = "plug"
			}
			rows = append(rows, sprinklerJSON{
				Outlet: sp.Number, Radius: round(sp.Radius, 3), Nozzle: name,
				PipeKPa: round(sp.Pipe/1000, 2), NozzleKPa: round(sp.Nozzle/1000, 2), Regulating: sp.Regulating,
				Flow: round(units.In(sp.Flow, units.Flow, "L/min"), 3), Want: round(units.In(sp.Want, units.Flow, "L/min"), 3),
			})
		}
		return writeJSON(e, map[string]any{
			"machine": f.Name, "inlet_kPa": round(p.Inlet/1000, 2),
			"flow_L_s": round(p.Flow*1000, 3), "sprinklers": rows,
		})
	}
	w := tabwriter.NewWriter(e.stdout, 2, 4, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "outlet\tradius\tnozzle\tpipe\tat nozzle\tflow\twanted\t")
	plugged, starved := 0, 0
	for _, sp := range p.Sprinklers {
		if sp.Plugged {
			plugged++
			fmt.Fprintf(w, "%d\t%s\tplug\t%s\t\t\t%s\t\n", sp.Number, d.length(sp.Radius), d.pressure(sp.Pipe), d.smallFlow(sp.Want))
			continue
		}
		note := ""
		if f.Spec.Regulator > 0 && !sp.Regulating {
			note = " *"
			starved++
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s%s\t%s\t%s\t\n", sp.Number, d.length(sp.Radius), sp.Size, d.pressure(sp.Pipe), d.pressure(sp.Nozzle), note, d.smallFlow(sp.Flow), d.smallFlow(sp.Want))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "\npivot pressure %s for %s at the last outlet; the nozzles pass %s\n", d.pressure(p.Inlet), d.pressure(f.Spec.End), d.flow(p.Flow))
	if f.EndGun.Given {
		g := f.EndGun.Gun
		fmt.Fprintf(e.stdout, "with the end gun running: %s more at %s, %s in all\n", d.flow(g.Flow()), d.pressure(g.Pressure), d.flow(p.Flow+g.Flow()))
	}
	if plugged > 0 {
		fmt.Fprintf(e.stdout, "%s near the pivot plugged; each passes its share to the next\n", count(plugged, "outlet"))
	}
	if starved > 0 {
		fmt.Fprintf(e.stdout, "* %s with too little pressure to regulate\n", count(starved, "regulator"))
		return errFindings
	}
	return nil
}

func writeJSON(e env, v any) error {
	enc := json.NewEncoder(e.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// round keeps a JSON figure to the given decimals, never as -0.
func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	r := math.Round(v*p) / p
	if r == 0 {
		return 0
	}
	return r
}
