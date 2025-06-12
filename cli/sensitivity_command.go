package cli

import (
	"fmt"

	"github.com/craftbyte-dev/pivotwright/config"
)

func init() {
	register("sensitivity", command{
		summary: "how the package moves with the end pressure and the system flow",
		usage:   "pivotwright sensitivity [--by PERCENT] [--units metric|us] <machine.json>",
		run:     runSensitivity,
	})
}

func runSensitivity(e env, args []string) error {
	fs := flags("sensitivity")
	override := unitsFlag(fs)
	by := fs.Float64("by", 10, "percent to move each figure up and down")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !(*by > 0 && *by <= 50) {
		return usagef("--by takes a percentage up to 50, not %g", *by)
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	k := *by / 100
	cases := []struct {
		name   string
		change func(*config.File)
	}{
		{"as designed", func(*config.File) {}},
		{fmt.Sprintf("end pressure %s%% lower", number(*by, 0)), func(g *config.File) { g.Spec.End *= 1 - k }},
		{fmt.Sprintf("end pressure %s%% higher", number(*by, 0)), func(g *config.File) { g.Spec.End *= 1 + k }},
		{fmt.Sprintf("flow %s%% lower", number(*by, 0)), func(g *config.File) { g.Spec.Flow *= 1 - k }},
		{fmt.Sprintf("flow %s%% higher", number(*by, 0)), func(g *config.File) { g.Spec.Flow *= 1 + k }},
	}
	w := table(e.stdout)
	fmt.Fprintln(w, "\tpivot pressure\tflow\tnozzles\tpredicted CU\tpeak at the end\t")
	for _, c := range cases {
		g := f
		c.change(&g)
		s, err := summarise(path, g)
		if err != nil {
			fmt.Fprintf(w, "%s\t\t\tno package fits\t\t\t\n", c.name)
			continue
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s to %s\t%s%%\t%s\t\n", c.name, d.pressure(s.inlet), d.flow(s.flow), s.smallest, s.largest, number(s.cu, 1), d.rate(s.peak))
	}
	return w.Flush()
}
