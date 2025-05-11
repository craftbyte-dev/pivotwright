package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/design"
	"github.com/craftbyte-dev/pivotwright/pattern"
	"github.com/craftbyte-dev/pivotwright/uniformity"
)

func init() {
	register("compare", command{
		summary: "two machine files side by side",
		usage:   "pivotwright compare [--units metric|us] <a.json> <b.json>",
		run:     runCompare,
	})
}

// summary is what compare lays side by side for one machine file.
type summary struct {
	name               string
	length, area, flow float64
	inlet, end         float64
	nozzles, plugged   int
	smallest, largest  string
	cu, peak           float64
	regulator          float64
	endGun             float64
}

func summarise(path string, f config.File) (summary, error) {
	p, err := design.Design(f.Machine, f.Spec)
	if err != nil {
		return summary{}, fmt.Errorf("%s: %w", path, err)
	}
	s := summary{name: f.Name, length: f.Machine.Length(), area: f.Watered(), flow: p.Flow, inlet: p.Inlet, end: f.Spec.End, regulator: f.Spec.Regulator}
	if s.name == "" {
		s.name = path
	}
	if f.EndGun.Given {
		s.endGun = f.EndGun.Gun.Flow()
	}
	var src []uniformity.Source
	lo, hi := math.Inf(1), 0.0
	for _, sp := range p.Sprinklers {
		if sp.Plugged {
			s.plugged++
			continue
		}
		s.nozzles++
		if sp.Size.Number < lo {
			lo, s.smallest = sp.Size.Number, sp.Size.String()
		}
		if sp.Size.Number > hi {
			hi, s.largest = sp.Size.Number, sp.Size.String()
		}
		src = append(src, uniformity.Source{Radius: sp.Radius, Flow: sp.Flow})
	}
	l := f.Landing
	end := p.Sprinklers[len(p.Sprinklers)-1].Radius
	if cans, err := uniformity.Predict(src, l.Device.Shape, l.Device.Throw, 86400, s.length/10, end, 1); err == nil {
		if res, err := uniformity.Score(cans, 0); err == nil {
			s.cu = res.CU
		}
	}
	s.peak = pattern.Average(p.Flow/f.Machine.Area(), end, l.Device.Throw) * l.Device.Shape.PeakRatio()
	return s, nil
}

func runCompare(e env, args []string) error {
	fs := flags("compare")
	override := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) != 2 {
		return usagef("give two machine files, not %d", len(files))
	}
	var sums [2]summary
	var d display
	for i, path := range files {
		f, di, err := load(path, *override)
		if err != nil {
			return err
		}
		if i == 0 {
			d = di
		}
		if sums[i], err = summarise(path, f); err != nil {
			return err
		}
	}
	a, b := sums[0], sums[1]
	w := table(e.stdout)
	fmt.Fprintf(w, "\t%s\t%s\t\n", a.name, b.name)
	row := func(name string, x, y string) { fmt.Fprintf(w, "%s\t%s\t%s\t\n", name, x, y) }
	row("length", d.length(a.length), d.length(b.length))
	row("watered", d.area(a.area), d.area(b.area))
	row("flow", d.flow(a.flow), d.flow(b.flow))
	row("capacity", d.capacity(a.flow/a.area), d.capacity(b.flow/b.area))
	row("pivot pressure", d.pressure(a.inlet), d.pressure(b.inlet))
	row("end pressure", d.pressure(a.end), d.pressure(b.end))
	reg := func(s summary) string {
		if s.regulator == 0 {
			return "none"
		}
		return d.pressure(s.regulator)
	}
	row("regulators", reg(a), reg(b))
	row("nozzles", fmt.Sprintf("%d, %s to %s", a.nozzles, a.smallest, a.largest), fmt.Sprintf("%d, %s to %s", b.nozzles, b.smallest, b.largest))
	row("plugged", fmt.Sprint(a.plugged), fmt.Sprint(b.plugged))
	gun := func(s summary) string {
		if s.endGun == 0 {
			return "none"
		}
		return d.flow(s.endGun)
	}
	row("end gun", gun(a), gun(b))
	row("predicted CU", number(a.cu, 1)+"%", number(b.cu, 1)+"%")
	row("peak rate at the end", d.rate(a.peak), d.rate(b.peak))
	return w.Flush()
}
