// Package uniformity scores a catch can test of a pivot: a line of cans out from the
// pivot point, each catching the water of one pass.
//
// Each can stands for a ring of ground whose area grows with its radius, so every
// statistic weights a can by its radius. The Heermann and Hein coefficient is
//
//	CU = 100 (1 - sum r |d - m| / sum r d),  m = sum r d / sum r
//
// and the low quarter distribution uniformity is the weighted mean of the driest quarter
// of the ground over the weighted mean of all of it.
package uniformity

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Can is one catch can: where it stood and the depth it caught.
type Can struct {
	Radius float64
	Depth  float64
}

// Result is the score of a test.
type Result struct {
	Cans     int
	Mean     float64 // weighted mean depth
	CU       float64 // Heermann and Hein, percent
	DU       float64 // low quarter, percent
	LowMean  float64 // weighted mean of the driest quarter
	Wettest  Can
	Driest   Can
	Stretch  Stretch // the longest run of cans below Dry of the mean
	Excluded int     // cans inside the first radius scored
}

// Stretch is a run of neighbouring cans that all caught too little.
type Stretch struct {
	From, To float64 // radii of its first and last cans
	Cans     int
	Mean     float64 // plain mean of their depths
}

// Dry is the share of the mean below which a can counts toward a dry stretch.
const Dry = 0.8

// Score works out a test from the cans at or beyond radius `from`. The cans may come in
// any order.
func Score(cans []Can, from float64) (Result, error) {
	var use []Can
	res := Result{}
	for _, c := range cans {
		if math.IsNaN(c.Radius) || math.IsNaN(c.Depth) || c.Depth < 0 || c.Radius < 0 {
			return res, fmt.Errorf("a can at %v caught %v", c.Radius, c.Depth)
		}
		// no pivot reaches 5 km; past that, and past depths no catch could hold, the
		// weighted sums only overflow
		if c.Radius > 5000 || c.Depth > 1000 {
			return res, fmt.Errorf("a can at %.0f m catching %.3f m is not on a pivot", c.Radius, c.Depth)
		}
		if c.Radius < from {
			res.Excluded++
			continue
		}
		use = append(use, c)
	}
	if len(use) < 4 {
		return res, fmt.Errorf("%d cans to score; a test needs at least 4", len(use))
	}
	sort.Slice(use, func(i, j int) bool { return use[i].Radius < use[j].Radius })
	var sw, swd float64
	for _, c := range use {
		sw += c.Radius
		swd += c.Radius * c.Depth
	}
	if sw == 0 {
		return res, errors.New("every can stood at the pivot point")
	}
	if swd == 0 {
		return res, errors.New("no can caught any water")
	}
	m := swd / sw
	dev := 0.0
	for _, c := range use {
		dev += c.Radius * math.Abs(c.Depth-m)
	}
	res.Cans = len(use)
	res.Mean = m
	res.CU = 100 * (1 - dev/swd)
	res.LowMean = lowQuarter(use, sw)
	res.DU = 100 * res.LowMean / m
	res.Wettest, res.Driest = use[0], use[0]
	for _, c := range use {
		if c.Depth > res.Wettest.Depth {
			res.Wettest = c
		}
		if c.Depth < res.Driest.Depth {
			res.Driest = c
		}
	}
	res.Stretch = longestDry(use, Dry*m)
	return res, nil
}

// lowQuarter is the weighted mean of the driest quarter of the ground, taking part of the
// can that straddles the quarter.
func lowQuarter(cans []Can, sw float64) float64 {
	byDepth := append([]Can(nil), cans...)
	sort.SliceStable(byDepth, func(i, j int) bool { return byDepth[i].Depth < byDepth[j].Depth })
	need := sw / 4
	took, sum := 0.0, 0.0
	for _, c := range byDepth {
		if took >= need {
			break
		}
		// a can at the pivot point stands for no ground at all
		w := math.Min(c.Radius, need-took)
		if w <= 0 {
			continue
		}
		took += w
		sum += w * c.Depth
	}
	return sum / took
}

func longestDry(cans []Can, below float64) Stretch {
	var best, cur Stretch
	total := 0.0
	for _, c := range cans {
		if c.Depth < below {
			if cur.Cans == 0 {
				cur.From = c.Radius
				total = 0
			}
			cur.Cans++
			cur.To = c.Radius
			total += c.Depth
			cur.Mean = total / float64(cur.Cans)
			if cur.Cans > best.Cans {
				best = cur
			}
		} else {
			cur = Stretch{}
		}
	}
	return best
}
