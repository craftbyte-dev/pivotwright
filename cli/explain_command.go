package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/pivotwright/crop"
	"github.com/craftbyte-dev/pivotwright/soil"
	"github.com/craftbyte-dev/pivotwright/units"
)

func init() {
	register("explain", command{
		summary: "what a printed term means, or a crop's or a soil's figures",
		usage:   "pivotwright explain [term]",
		run:     runExplain,
	})
}

// terms are short explanations of what the commands print.
var terms = map[string]string{
	"CU":             "Heermann and Hein uniformity coefficient: how close each can's catch is to the mean, each can weighted by its radius. 85% or more is usual for a pivot.",
	"DU":             "Low quarter distribution uniformity: the mean of the driest quarter of the ground over the mean of all of it.",
	"ET0":            "Reference evapotranspiration: what a short green grass would use, from the day's weather by FAO 56 Penman-Monteith.",
	"ETc":            "Crop evapotranspiration: ET0 times the crop coefficient Kc for the stage the crop is at.",
	"Kc":             "Crop coefficient: the crop's use against the reference grass's, low while the crop is small and highest at full canopy.",
	"TAW":            "Total available water: what the root zone holds between field capacity and wilting point.",
	"RAW":            "Readily available water: the part of TAW the crop can use before it goes short, p times TAW.",
	"TDH":            "Total dynamic head: everything the pump lifts against, the pivot's pressure, the riser, the rise and lift, and the main line's friction.",
	"capacity":       "System capacity: the flow over the area watered, in gpm an acre or L/s a hectare; 5 to 8 gpm an acre is usual for a pivot.",
	"timer":          "Percent timer: the last tower moves for that share of each minute. A lower setting turns slower and puts on more water.",
	"end pressure":   "Pipe pressure at the last outlet, the figure a package is designed to.",
	"regulator":      "Pressure regulator: holds the nozzle at its setting while it has about 5 psi more than that coming in.",
	"drop":           "How far the nozzles hang below the pipe; the water gains that much head on the way down.",
	"plug":           "An outlet too near the pivot for the smallest nozzle; its share goes to the next one out.",
	"end gun":        "A large sprinkler at the end of the overhang that throws water into the corners, switched on and off by bearing.",
	"peak rate":      "The fastest water lands as the sprinklers pass over a point. It rises with radius, so the end of the lateral is where runoff starts.",
	"ponding":        "When water first stands on the surface because it lands faster than the soil takes it in.",
	"storage":        "Surface storage: water the hollows of the ground hold while it soaks in; tillage that leaves basins adds to it.",
	"Green-Ampt":     "The infiltration model used: a wetting front pulled down by the suction ahead of it, so the soil takes water fast at first and slows to its conductivity.",
	"wiper":          "A machine on part of a circle that runs to the end of its arc, reverses and runs back.",
	"Hazen-Williams": "A pipe friction formula with a roughness coefficient C: about 130 for galvanised pivot pipe.",
	"drift":          "Water lost to wind drift and evaporation between the nozzle and the ground, by Trimmer's fit to the Frost and Schwalen nomograph, scaled down for drops hung low under the pivot.",
	"ppm":            "Parts per million by mass: how strong the mix is in the water when a product is injected.",
	"sector":         "A slice of the field the season is worked out in, each with its own water balance, since a turn takes hours or days.",
}

// distance is the Levenshtein distance between two words.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

func runExplain(e env, args []string) error {
	fs := flags("explain")
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	w := e.stdout
	if len(words) == 0 {
		names := make([]string, 0, len(terms))
		for k := range terms {
			names = append(names, k)
		}
		sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
		for _, k := range names {
			fmt.Fprintf(w, "%s: %s\n", k, terms[k])
		}
		fmt.Fprintf(w, "\ncrops: %s\nsoils: %s\n", strings.Join(crop.Names(), ", "), strings.Join(soil.TextureNames(), ", "))
		return nil
	}
	term := strings.Join(words, " ")
	for k, v := range terms {
		if strings.EqualFold(k, term) {
			fmt.Fprintf(w, "%s: %s\n", k, v)
			return nil
		}
	}
	if c, err := crop.Find(term); err == nil {
		fmt.Fprintf(w, "%s: Kc %s, %s and %s; stages of %d, %d, %d and %d days; roots to %s m; p %s\n",
			c.Name, number(c.Ini, 2), number(c.Mid, 2), number(c.End, 2), c.Stages[0], c.Stages[1], c.Stages[2], c.Stages[3], number(c.RootMax, 1), number(c.P, 2))
		return nil
	}
	if s, err := soil.Find(term); err == nil {
		fmt.Fprintf(w, "%s: Ks %s, wetting front suction %s mm, effective porosity %s, holds %s mm of water a metre\n",
			s.Name, units.Format(s.Ks, units.Rate, "mm/h", 1), number(s.Psi*1000, 0), number(s.Porosity, 3), number(s.Available*1000, 0))
		return nil
	}
	candidates := make([]string, 0, len(terms))
	for k := range terms {
		candidates = append(candidates, k)
	}
	sort.Strings(candidates)
	candidates = append(append(candidates, crop.Names()...), soil.TextureNames()...)
	best, bestD := "", 1<<30
	for _, k := range candidates {
		if d := distance(strings.ToLower(term), strings.ToLower(k)); d < bestD {
			best, bestD = k, d
		}
	}
	if bestD <= max(2, len(term)/3) {
		return usagef("nothing called %q; did you mean %q?", term, best)
	}
	return usagef("nothing called %q; pivotwright explain lists every term", term)
}
