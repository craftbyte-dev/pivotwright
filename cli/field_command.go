package cli

import (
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
		return missing("field", "boundary")
	}
	b, c := f.Field.Boundary, f.Field.Pivot
	r := f.Machine.Length()
	whole := b.Area()
	from, sweep := f.Arc.From, f.Arc.Sweep()
	circle := math.Pi * r * r * f.Arc.Share()
	inside := b.AreaInRing(c, 0, r, from, sweep)
	w := e.stdout
	what := "the circle"
	if f.Arc.Partial {
		what = "the arc"
	}
	fmt.Fprintf(w, "the field is %s; %s waters %s of it, %s%%\n", d.area(whole), what, d.area(inside), number(100*inside/whole, 1))
	if over := circle - inside; over > 0.001*circle {
		fmt.Fprintf(w, "%s of %s lies outside the boundary\n", d.area(over), what)
	}
	fmt.Fprintf(w, "%s is left dry beyond %s\n", d.area(whole-inside), what)
	if !f.EndGun.Given {
		return nil
	}
	g := f.EndGun
	added := g.Gun.Added()
	arcs := endgun.Within(endgun.Arcs(b, c, r, added, g.Cover), from, sweep)
	in, out := endgun.Coverage(b, c, r, added, arcs)
	fmt.Fprintf(w, "\nend gun: %s at %s throws %s and adds %s to the radius\n", d.flow(g.Gun.Flow()), d.pressure(g.Gun.Pressure), d.length(g.Gun.Throw()), d.length(added))
	if len(arcs) == 0 {
		fmt.Fprintln(w, "  the field nowhere reaches far enough past the circle for it to run")
		return nil
	}
	if len(arcs) == 1 && arcs[0].Sweep() >= 360 {
		fmt.Fprintln(w, "  runs all the way round: the field reaches past its strip everywhere")
	} else {
		parts := make([]string, len(arcs))
		for i, a := range arcs {
			parts[i] = number(a.From, 1) + " to " + number(math.Mod(a.To, 360), 1)
		}
		fmt.Fprintf(w, "  runs from %s degrees, %s%% of each turn\n", strings.Join(parts, ", "), number(100*endgun.OnShare(arcs), 0))
	}
	fmt.Fprintf(w, "  waters %s more, bringing the field to %s%%; %s is thrown past the boundary\n", d.area(in), number(100*(inside+in)/whole, 1), d.area(out))
	return nil
}
