// Package crop holds the single crop coefficients of FAO 56 and the curve they make
// through a season.
//
// A crop's water use is the reference ET times its coefficient Kc. Kc sits at its initial
// value while the crop is small, climbs through development to the mid season value,
// holds there while the canopy is full and falls through the late season to its value at
// harvest. Roots grow from the planting depth to their full depth by mid season.
package crop

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Crop is one crop's coefficients, stage lengths and roots.
type Crop struct {
	Name          string
	Ini, Mid, End float64 // Kc at each stage
	Stages        [4]int  // days of the initial, development, mid and late stages
	RootMin       float64 // rooting depth at planting, m
	RootMax       float64 // full rooting depth, m
	P             float64 // share of the available water that may go before stress, at 5 mm a day
	Height        float64 // full height, m, for the climate correction
}

// Crops are the crops of FAO 56 tables 11, 12 and 22 that pivots commonly water, with
// one typical set of stage lengths each. Stage lengths vary with variety, place and
// planting date; a file can give its own.
var Crops = map[string]Crop{
	"maize":      {"maize", 0.30, 1.20, 0.35, [4]int{30, 40, 50, 30}, 0.15, 1.2, 0.55, 2.0},
	"soybean":    {"soybean", 0.40, 1.15, 0.50, [4]int{20, 30, 60, 25}, 0.15, 1.0, 0.50, 0.75},
	"wheat":      {"wheat", 0.30, 1.15, 0.25, [4]int{20, 25, 60, 30}, 0.15, 1.2, 0.55, 1.0},
	"potato":     {"potato", 0.50, 1.15, 0.75, [4]int{25, 30, 45, 30}, 0.15, 0.5, 0.35, 0.6},
	"sugar beet": {"sugar beet", 0.35, 1.20, 0.70, [4]int{30, 45, 90, 15}, 0.15, 1.0, 0.55, 0.5},
	"cotton":     {"cotton", 0.35, 1.18, 0.60, [4]int{30, 50, 60, 55}, 0.15, 1.3, 0.65, 1.3},
	"dry bean":   {"dry bean", 0.40, 1.15, 0.35, [4]int{20, 30, 40, 20}, 0.15, 0.7, 0.45, 0.4},
	"peanut":     {"peanut", 0.40, 1.15, 0.60, [4]int{25, 35, 45, 25}, 0.15, 0.8, 0.50, 0.4},
	"sunflower":  {"sunflower", 0.35, 1.08, 0.35, [4]int{25, 35, 45, 25}, 0.15, 1.2, 0.45, 2.0},
	"sorghum":    {"sorghum", 0.30, 1.05, 0.55, [4]int{20, 35, 40, 30}, 0.15, 1.5, 0.55, 1.5},
}

// Names lists the crops in order.
func Names() []string {
	out := make([]string, 0, len(Crops))
	for n := range Crops {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Find looks a crop up by name.
func Find(name string) (Crop, error) {
	key := strings.Join(strings.Fields(strings.ToLower(name)), " ")
	if c, ok := Crops[key]; ok {
		return c, nil
	}
	return Crop{}, fmt.Errorf("no crop %q (%s)", name, strings.Join(Names(), ", "))
}

// Validate reports coefficients or stages that cannot be.
func (c Crop) Validate() error {
	for _, k := range []float64{c.Ini, c.Mid, c.End} {
		if !(k >= 0 && k <= 1.5) {
			return fmt.Errorf("%s: a crop coefficient of %g", c.Name, k)
		}
	}
	for i, n := range c.Stages {
		if n < 1 || n > 250 {
			return fmt.Errorf("%s: stage %d lasts %d days", c.Name, i+1, n)
		}
	}
	if !(c.RootMin > 0 && c.RootMax >= c.RootMin && c.RootMax <= 4) {
		return fmt.Errorf("%s: roots from %g to %g m", c.Name, c.RootMin, c.RootMax)
	}
	if !(c.P > 0 && c.P < 1) {
		return fmt.Errorf("%s: a depletion fraction of %g", c.Name, c.P)
	}
	return nil
}

// Season is the length of the season in days.
func (c Crop) Season() int { return c.Stages[0] + c.Stages[1] + c.Stages[2] + c.Stages[3] }

// stageAt is the stage a day after planting falls in and how far through it the day is.
func (c Crop) stageAt(day int) (int, float64) {
	start := 0
	for i, n := range c.Stages {
		if day < start+n {
			return i, (float64(day-start) + 0.5) / float64(n)
		}
		start += n
	}
	return 4, 0
}

// StageNames name the stages.
var StageNames = [5]string{"initial", "development", "mid season", "late season", "harvested"}

// Stage names the stage of a day after planting, counting planting day as 0.
func (c Crop) Stage(day int) string {
	if day < 0 {
		return "not planted"
	}
	s, _ := c.stageAt(day)
	return StageNames[s]
}

// Kc is the crop coefficient on a day after planting; 0 before planting and after
// harvest.
func (c Crop) Kc(day int) float64 {
	if day < 0 {
		return 0
	}
	s, f := c.stageAt(day)
	switch s {
	case 0:
		return c.Ini
	case 1:
		return c.Ini + f*(c.Mid-c.Ini)
	case 2:
		return c.Mid
	case 3:
		return c.Mid + f*(c.End-c.Mid)
	}
	return 0
}

// Root is the rooting depth on a day after planting.
func (c Crop) Root(day int) float64 {
	grow := c.Stages[0] + c.Stages[1]
	switch {
	case day <= 0:
		return c.RootMin
	case day >= grow:
		return c.RootMax
	}
	return c.RootMin + (c.RootMax-c.RootMin)*float64(day)/float64(grow)
}

// Depletion is the share of the available water the crop may use before stress on a day
// it uses etc mm, FAO 56 equation 85's adjustment of p.
func (c Crop) Depletion(etc float64) float64 {
	return math.Max(0.1, math.Min(0.8, c.P+0.04*(5-etc)))
}

// Adjusted corrects the mid and end coefficients for a climate other than the subhumid
// calm one the tables are for, by FAO 56 equation 62, from the mean wind at 2 m and the
// mean minimum humidity over those stages.
func (c Crop) Adjusted(u2, rhmin float64) Crop {
	u2 = math.Max(1, math.Min(6, u2))
	rhmin = math.Max(20, math.Min(80, rhmin))
	shift := (0.04*(u2-2) - 0.004*(rhmin-45)) * math.Pow(c.Height/3, 0.3)
	out := c
	out.Mid = c.Mid + shift
	if c.End >= 0.45 {
		out.End = c.End + shift
	}
	return out
}
