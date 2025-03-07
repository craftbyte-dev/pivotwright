package config

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/pivotwright/units"
)

// pipeSize is a galvanised pivot span pipe by its outside diameter and wall, inches.
type pipeSize struct{ outside, wall float64 }

// Pipes are the span pipes pivots are commonly built with, named as they are sold. The
// walls are the usual gauges; a maker's own figure belongs in the file as an inside
// diameter instead.
var Pipes = map[string]pipeSize{
	"10":     {10, 0.134},
	"8 5/8":  {8.625, 0.134},
	"8":      {8, 0.134},
	"6 5/8":  {6.625, 0.109},
	"6":      {6, 0.109},
	"5 9/16": {5.5625, 0.109},
	"4 1/2":  {4.5, 0.109},
}

// Pipe reads a span pipe as one of the named sizes, with or without a trailing "in", or
// as an inside diameter with its unit.
func Pipe(text string) (float64, error) {
	name := strings.Join(strings.Fields(strings.TrimSuffix(strings.TrimSpace(text), "in")), " ")
	name = strings.TrimSuffix(name, `"`)
	if p, ok := Pipes[name]; ok {
		return (p.outside - 2*p.wall) * units.Inch, nil
	}
	d, err := units.Parse(text, units.Length)
	if err != nil {
		return 0, fmt.Errorf("%q is neither a pipe size (%s) nor an inside diameter", text, strings.Join(PipeNames(), ", "))
	}
	return d, nil
}

// PipeNames lists the named sizes from the largest.
func PipeNames() []string {
	out := make([]string, 0, len(Pipes))
	for n := range Pipes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return Pipes[out[i]].outside > Pipes[out[j]].outside })
	return out
}
