package cli

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/pivotwright/endgun"
)

func init() {
	register("field", command{
		summary: "the circle in its field: dry corners, the end gun's arcs and its throw",
		usage:   "pivotwright field [--units metric|us] <machine.json>",
		run:     runField,
	})
}

func runField(e env, args []string) error {
	fs := flags("field")
	override := unitsFlag(fs)
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	if !f.Field.Given {
		return errors.New(`the machine file gives no "field" boundary`)
	}
	b, c := f.Field.Boundary, f.Field.Pivot
	r := f.Machine.Length()
	whole := b.Area()
	circle := math.Pi * r * r
	inside := b.AreaInRing(c, 0, r, 0, 360)
	w := e.stdout
	fmt.Fprintf(w, "the field is %s; the circle waters %s of it, %s%%\n", d.area(whole), d.area(inside), number(100*inside/whole, 1))
	if over := circle - inside; over > 0.001*circle {
		fmt.Fprintf(w, "%s of the circle lies outside the boundary\n", d.area(over))
	}
	fmt.Fprintf(w, "%s is left dry beyond the circle\n", d.area(whole-inside))
	if !f.EndGun.Given {
		return nil
	}
	g := f.EndGun
	added := g.Gun.Added()
	arcs := endgun.Arcs(b, c, r, added, g.Cover)
	in, out := endgun.Coverage(b, c, r, added, arcs)
	fmt.Fprintf(w, "\nend gun: %s at %s throws %s and adds %s to the radius\n", d.flow(g.Gun.Flow()), d.pressure(g.Gun.Pressure), d.length(g.Gun.Throw()), d.length(added))
	if len(arcs) == 0 {
		fmt.Fprintln(w, "  the field nowhere reaches far enough past the circle for it to run")
		return nil
	}
	parts := make([]string, len(arcs))
	for i, a := range arcs {
		parts[i] = number(a.From, 1) + " to " + number(math.Mod(a.To, 360), 1)
	}
	fmt.Fprintf(w, "  runs from %s degrees, %s%% of each turn\n", strings.Join(parts, ", "), number(100*endgun.OnShare(arcs), 0))
	fmt.Fprintf(w, "  waters %s more, bringing the field to %s%%; %s is thrown past the boundary\n", d.area(in), number(100*(inside+in)/whole, 1), d.area(out))
	return nil
}
