// Package capacity checks a pivot's flow against what the crop can use at its peak.
//
// A pivot's gross capacity is its flow spread over its circle, a depth a day if it ran
// all day. What reaches the roots is less by the application efficiency, and less again
// for the hours the machine stands still for repairs, moves or a peak electricity
// tariff. In a hot spell the crop uses more than that, the store in the soil makes up
// the difference, and the question is how long the store lasts.
package capacity

import (
	"errors"
	"fmt"
	"math"
)

// Check is a machine against a peak use.
type Check struct {
	Flow       float64 // m3/s
	Area       float64 // m2
	Efficiency float64 // share reaching the roots
	Hours      float64 // hours a day the machine may run
	Peak       float64 // crop use at the peak, m a day
}

// Validate reports values that leave the check undefined.
func (c Check) Validate() error {
	switch {
	case !(c.Flow > 0) || !(c.Area > 0):
		return errors.New("the flow and the area must be above zero")
	case !(c.Efficiency > 0 && c.Efficiency <= 1):
		return fmt.Errorf("an application efficiency of %g", c.Efficiency)
	case !(c.Hours > 0 && c.Hours <= 24):
		return fmt.Errorf("%g hours a day", c.Hours)
	case !(c.Peak > 0 && c.Peak < 0.02):
		return fmt.Errorf("a peak use of %g mm a day", c.Peak*1000)
	}
	return nil
}

// Gross is the depth a day running round the clock.
func (c Check) Gross() float64 { return c.Flow * 86400 / c.Area }

// Net is what reaches the roots in a day of the allowed hours.
func (c Check) Net() float64 { return c.Gross() * c.Efficiency * c.Hours / 24 }

// Margin is the net capacity less the peak use; below zero the store runs down.
func (c Check) Margin() float64 { return c.Net() - c.Peak }

// FlowNeeded is the flow that just meets the peak in the allowed hours.
func (c Check) FlowNeeded() float64 {
	return c.Peak * c.Area / (86400 * c.Efficiency * c.Hours / 24)
}

// HoursNeeded is the running a day that just meets the peak; above 24 the flow is too
// small whatever the hours.
func (c Check) HoursNeeded() float64 { return 24 * c.Peak / (c.Gross() * c.Efficiency) }

// Lasts is the days a store of water in the soil lasts at the peak; infinite when the
// machine keeps up.
func (c Check) Lasts(store float64) float64 {
	m := c.Margin()
	if m >= 0 {
		return math.Inf(1)
	}
	return store / -m
}

// Spell is the depletion after a spell of days at the peak, starting from none.
func (c Check) Spell(days int) float64 {
	return math.Max(0, -c.Margin()*float64(days))
}
