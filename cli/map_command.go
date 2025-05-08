package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/pivotwright/endgun"
	"github.com/craftbyte-dev/pivotwright/svg"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("map", command{
		summary: "a plan of the machine in its field as SVG",
		usage:   "pivotwright map [--out FILE] <machine.json>",
		run:     runMap,
	})
}

// writeOut writes a drawing to the named file, or to standard output for "" or "-".
func writeOut(e env, out, text string) error {
	if out == "" || out == "-" {
		_, err := fmt.Fprint(e.stdout, text)
		return err
	}
	if err := os.WriteFile(out, []byte(text), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(e.stderr, "wrote %s\n", out)
	return nil
}

// scaleBar picks a round length near a quarter of the radius for the plan's scale bar.
func scaleBar(d display, radius float64) (string, float64) {
	unit, per := "m", 1.0
	if d.us {
		unit, per = "ft", units.Foot
	}
	want := radius / 4 / per
	best := 1.0
	for _, step := range []float64{1, 2, 5} {
		for mag := 1.0; mag <= 1e5; mag *= 10 {
			if v := step * mag; v <= want && v > best {
				best = v
			}
		}
	}
	return number(best, 0) + " " + unit, best * per
}

func runMap(e env, args []string) error {
	fs := flags("map")
	override := unitsFlag(fs)
	out := fs.String("out", "", "write the drawing to this file rather than to the screen")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	p := svg.Plan{Title: f.Name, Radius: f.Machine.Length(), Towers: f.Machine.Towers(), From: f.Arc.From, Sweep: f.Arc.Sweep()}
	if f.Field.Given {
		p.Boundary, p.Pivot = f.Field.Boundary, f.Field.Pivot
		if f.EndGun.Given {
			added := f.EndGun.Gun.Added()
			for _, a := range endgun.Within(endgun.Arcs(p.Boundary, p.Pivot, p.Radius, added, f.EndGun.Cover), f.Arc.From, f.Arc.Sweep()) {
				p.Gun = append(p.Gun, svg.GunArc{From: a.From, To: a.To, Reach: p.Radius + added})
			}
		}
	}
	p.Scale, p.ScaleLen = scaleBar(d, p.Radius)
	return writeOut(e, *out, p.Draw())
}
