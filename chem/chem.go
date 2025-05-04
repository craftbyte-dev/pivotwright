// Package chem works out chemigation: a liquid fertiliser or chemical fed into the
// pivot's water by an injection pump, so a turn spreads it over the field.
//
// The product must go in at the rate the machine covers ground: the rate per area times
// the area a turn covers, over the time the turn takes.
package chem

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Product is a liquid product by the share of it that is the nutrient being applied.
type Product struct {
	Name    string
	Share   float64 // of the product's mass
	Density float64 // kg/m3
}

// Products are common liquid nitrogen sources.
var Products = map[string]Product{
	"uan32":   {"UAN 32", 0.32, 1320},
	"uan28":   {"UAN 28", 0.28, 1280},
	"10-34-0": {"10-34-0", 0.10, 1390},
	"ats":     {"ammonium thiosulphate", 0.12, 1330},
}

// ProductNames lists the products in order.
func ProductNames() []string {
	out := make([]string, 0, len(Products))
	for n := range Products {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// FindProduct looks a product up by name.
func FindProduct(name string) (Product, error) {
	if p, ok := Products[strings.ToLower(strings.TrimSpace(name))]; ok {
		return p, nil
	}
	return Product{}, fmt.Errorf("no product %q (%s)", name, strings.Join(ProductNames(), ", "))
}

// ParseRate reads a rate of nutrient such as "30 lb/ac" or "35 kg/ha" and returns kg/m2.
func ParseRate(text string) (float64, error) {
	s := strings.ToLower(strings.TrimSpace(text))
	units := map[string]float64{"kg/ha": 1e-4, "lb/ac": 0.45359237 / 4046.8564224, "g/m2": 1e-3}
	for u, f := range units {
		if strings.HasSuffix(s, u) {
			v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, u)), 64)
			if err != nil || !(v > 0) || math.IsInf(v, 0) {
				break
			}
			return v * f, nil
		}
	}
	return 0, fmt.Errorf("%q is not a rate such as 30 lb/ac or 35 kg/ha", text)
}

// Plan is an injection worked out.
type Plan struct {
	Product       Product
	PerArea       float64 // m3 of product a m2
	Rate          float64 // injection rate, m3/s
	Concentration float64 // nutrient in the water, parts per million by mass
	Total         float64 // product for the whole area, m3
	Turn          float64 // seconds
}

// Inject works out the injection of `rate` kg/m2 of nutrient from a product, over an
// area covered in a turn of `turn` seconds by a machine passing `flow` m3/s of water.
func Inject(rate float64, p Product, area, turn, flow float64) (Plan, error) {
	switch {
	case !(rate > 0 && rate < 0.05):
		return Plan{}, fmt.Errorf("%g kg/ha is not a rate to put through a pivot", rate*1e4)
	case !(p.Share > 0 && p.Share <= 1) || !(p.Density > 500):
		return Plan{}, fmt.Errorf("product %q has no nutrient or no density", p.Name)
	case !(area > 0) || !(turn > 0) || !(flow > 0):
		return Plan{}, fmt.Errorf("an injection needs an area, a turn and a flow")
	}
	pl := Plan{Product: p, Turn: turn}
	pl.PerArea = rate / p.Share / p.Density
	pl.Total = pl.PerArea * area
	pl.Rate = pl.Total / turn
	nutrient := rate * area / turn // kg/s
	pl.Concentration = nutrient / (flow * 998.2) * 1e6
	return pl, nil
}
