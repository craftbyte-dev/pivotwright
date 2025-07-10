package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/craftbyte-dev/pivotwright/crop"
	"github.com/craftbyte-dev/pivotwright/soil"
	"github.com/craftbyte-dev/pivotwright/units"
)

// topics are the help pages that are not commands.
var topics = map[string]func(w io.Writer){
	"files": func(w io.Writer) { fmt.Fprint(w, filesHelp) },
	"units": func(w io.Writer) {
		fmt.Fprintln(w, "Quantities are written with their unit, a space between optional:")
		for k := units.Length; k <= units.Rate; k++ {
			fmt.Fprintf(w, "  %-9s %s\n", k, strings.Join(units.Names(k), ", "))
		}
	},
	"crops": func(w io.Writer) {
		t := table(w)
		fmt.Fprintln(t, "crop\tKc initial\tmid\tend\tstages, days\troots\tp\t")
		for _, n := range crop.Names() {
			c := crop.Crops[n]
			fmt.Fprintf(t, "%s\t%s\t%s\t%s\t%d %d %d %d\t%s m\t%s\t\n", n, number(c.Ini, 2), number(c.Mid, 2), number(c.End, 2), c.Stages[0], c.Stages[1], c.Stages[2], c.Stages[3], number(c.RootMax, 1), number(c.P, 2))
		}
		_ = t.Flush()
	},
	"soils": func(w io.Writer) {
		t := table(w)
		fmt.Fprintln(t, "texture\tKs\tsuction\tporosity\twater held\t")
		for _, n := range soil.TextureNames() {
			s := soil.Textures[n]
			fmt.Fprintf(t, "%s\t%s\t%s mm\t%s\t%s mm/m\t\n", n, units.Format(s.Ks, units.Rate, "mm/h", 1), number(s.Psi*1000, 0), number(s.Porosity, 3), number(s.Available*1000, 0))
		}
		_ = t.Flush()
	},
}
