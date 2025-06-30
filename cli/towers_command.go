package cli

import (
	"fmt"

	"github.com/craftbyte-dev/pivotwright/towers"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("towers", command{
		summary: "what each tower carries and how hard its wheels press on the ground",
		usage:   "pivotwright towers [--inflation P] [--wheels N] [--json] [--units metric|us] <machine.json>",
		run:     runTowers,
	})
}

func (d display) force(n float64) string {
	if d.us {
		return number(n/4.4482216, 0) + " lbf"
	}
	return number(n/1000, 1) + " kN"
}

func (d display) patch(m2 float64) string {
	if d.us {
		return number(m2/(units.Inch*units.Inch), 0) + " sq in"
	}
	return number(m2*1e4, 0) + " cm2"
}

func runTowers(e env, args []string) error {
	fs := flags("towers")
	override := unitsFlag(fs)
	inflation := fs.String("inflation", "22 psi", "the tyres' inflation pressure")
	wheels := fs.Int("wheels", 2, "wheels on each tower")
	asJSON := fs.Bool("json", false, "write the towers as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	p, err := units.Parse(*inflation, units.Pressure)
	if err != nil || !(p > 0) {
		return usagef("--inflation: %q is not a tyre pressure", *inflation)
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	ts, err := towers.Loads(f.Machine, towers.Tyres{Wheels: *wheels, Inflation: p})
	if err != nil {
		return usagef("%v", err)
	}
	if *asJSON {
		type towerJSON struct {
			Tower    int     `json:"tower"`
			Radius   float64 `json:"radius_m"`
			Load     float64 `json:"load_kN"`
			Wheel    float64 `json:"wheel_kN"`
			Patch    float64 `json:"patch_cm2"`
			Pressure float64 `json:"ground_kPa"`
			Rating   string  `json:"rating"`
			Track    float64 `json:"track_m"`
			Share    float64 `json:"speed_share"`
		}
		rows := make([]towerJSON, len(ts))
		heavy := false
		for i, tw := range ts {
			rows[i] = towerJSON{tw.Number, round(tw.Radius, 3), round(tw.Load/1000, 2), round(tw.PerWheel/1000, 2), round(tw.Patch*1e4, 1), round(tw.Pressure/1000, 1), towers.Rating(tw.Pressure), round(towers.Track(tw.Radius)*f.Arc.Share(), 2), round(tw.Share, 4)}
			heavy = heavy || rows[i].Rating == "heavy"
		}
		if err := writeJSON(e, rows); err != nil || !heavy {
			return err
		}
		return errFindings
	}
	w := table(e.stdout)
	track := "track a turn"
	if f.Arc.Partial {
		track = "track a pass"
	}
	fmt.Fprintf(w, "\tradius\tcarries\ta wheel\tpatch\tground\t%s\tspeed\t\n", track)
	heavy := 0
	for _, tw := range ts {
		rating := towers.Rating(tw.Pressure)
		if rating == "heavy" {
			heavy++
		}
		fmt.Fprintf(w, "tower %d\t%s\t%s\t%s\t%s\t%s %s\t%s\t%s%%\t\n", tw.Number, d.length(tw.Radius), d.force(tw.Load), d.force(tw.PerWheel), d.patch(tw.Patch), d.pressure(tw.Pressure), rating, d.length(towers.Track(tw.Radius)*f.Arc.Share()), number(tw.Share*100, 0))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if heavy > 0 {
		fmt.Fprintf(e.stdout, "\nthe wheels press hard enough to rut a wet track; softer tyres or wider ones spread the load\n")
		return errFindings
	}
	return nil
}
