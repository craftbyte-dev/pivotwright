package cli

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("new", command{
		summary: "a starting machine file, its pipe sized to the flow",
		usage:   "pivotwright new [--towers N] [--span L] [--overhang L] [--flow Q] [--name NAME] [--units metric|us] [--out FILE]",
		run:     runNew,
	})
}

// Velocity is the fastest water should run in span pipe.
const Velocity = 2.4

// pipeFor is the smallest sold size that carries q under Velocity.
func pipeFor(q float64) string {
	names := config.PipeNames()
	for i := len(names) - 1; i >= 0; i-- {
		d, _ := config.Pipe(names[i])
		if q/(math.Pi*d*d/4) <= Velocity {
			return names[i]
		}
	}
	return names[0]
}

type newSpan struct {
	Count   int    `json:"count"`
	Length  string `json:"length"`
	Pipe    string `json:"pipe"`
	Spacing string `json:"spacing"`
}

type newFile struct {
	Name        string    `json:"name"`
	Units       string    `json:"units"`
	Spans       []newSpan `json:"spans"`
	Overhang    *newSpan  `json:"overhang,omitempty"`
	Flow        string    `json:"flow"`
	EndPressure string    `json:"endPressure"`
	Regulator   string    `json:"regulator"`
	Drop        string    `json:"drop"`
	Speed       string    `json:"speed"`
}

func runNew(e env, args []string) error {
	fs := flags("new")
	override := unitsFlag(fs)
	towers := fs.Int("towers", 7, "drive towers")
	spanText := fs.String("span", "", "span length; 180 ft or 55 m")
	overText := fs.String("overhang", "", "overhang past the last tower; 80 ft or 25 m, 0 for none")
	flowText := fs.String("flow", "", "system flow; 6.5 gpm an acre if not given")
	name := fs.String("name", "New machine", "what to call the machine")
	out := fs.String("out", "", "write the file here rather than to the screen")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("new takes no files; name the one to write with --out")
	}
	d, err := plainDisplay(*override)
	if err != nil {
		return err
	}
	if *towers < 1 || *towers > 20 {
		return usagef("--towers: %d is not a number of towers", *towers)
	}
	unit := d.pick("m", "ft")
	if *spanText == "" {
		*spanText = d.pick("55 m", "180 ft")
	}
	if *overText == "" {
		*overText = d.pick("25 m", "80 ft")
	}
	span, err := units.Parse(*spanText, units.Length)
	if err != nil || !(span >= 20 && span <= 80) {
		return usagef("--span: %q is not a pivot span", *spanText)
	}
	over, err := units.Parse(*overText, units.Length)
	if err != nil || over < 0 || over > 40 {
		return usagef("--overhang: %q is not an overhang", *overText)
	}
	length := float64(*towers)*span + over
	area := math.Pi * length * length
	q := 6.5 * units.Gallon / 60 / units.Acre * area
	if *flowText != "" {
		if q, err = units.Parse(*flowText, units.Flow); err != nil || !(q > 0) {
			return usagef("--flow: %q is not a flow", *flowText)
		}
	}
	in := func(v float64) string { return number(units.In(v, units.Length, unit), 0) + " " + unit }
	nf := newFile{Name: *name, Units: d.pick("metric", "us"), EndPressure: d.pick("170 kPa", "25 psi"),
		Regulator: d.pick("100 kPa", "15 psi"), Drop: d.pick("2.5 m", "8 ft"), Speed: d.pick("2.7 m/min", "9 ft/min")}
	if d.us {
		nf.Flow = number(units.In(q, units.Flow, "gpm"), 0) + " gpm"
	} else {
		nf.Flow = number(units.In(q, units.Flow, "L/s"), 1) + " L/s"
	}
	spacing := d.pick("2.9 m", "114 in")
	for i := 0; i < *towers; i++ {
		// the flow still in the pipe at the span's inner end
		r := float64(i) * span
		carried := q * (1 - r*r/(length*length))
		pipe := pipeFor(carried)
		if n := len(nf.Spans); n > 0 && nf.Spans[n-1].Pipe == pipe {
			nf.Spans[n-1].Count++
			continue
		}
		nf.Spans = append(nf.Spans, newSpan{Count: 1, Length: in(span), Pipe: pipe, Spacing: spacing})
	}
	if over > 0 {
		r := float64(*towers) * span
		nf.Overhang = &newSpan{Length: in(over), Pipe: pipeFor(q * (1 - r*r/(length*length))), Spacing: d.pick("1.45 m", "57 in")}
	}
	text, _ := json.MarshalIndent(nf, "", "  ")
	if _, err := config.Parse(text); err != nil {
		return fmt.Errorf("the new file does not read back: %v", err)
	}
	return writeOut(e, *out, string(text)+"\n")
}
