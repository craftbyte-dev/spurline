// Package spray calibrates a vineyard sprayer, doses its products to the canopy it must
// cover, and follows the disease pressure that decides when to go out.
package spray

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Nozzle is an ISO nozzle size, by its colour, with its flow at 3 bar, L/min.
type Nozzle struct {
	Code   string
	Colour string
	Flow   float64
}

// Nozzles are the ISO sizes from the smallest.
var Nozzles = []Nozzle{
	{"01", "orange", 0.39}, {"015", "green", 0.59}, {"02", "yellow", 0.79}, {"025", "lilac", 0.98},
	{"03", "blue", 1.18}, {"04", "red", 1.58}, {"05", "brown", 1.97}, {"06", "grey", 2.37}, {"08", "white", 3.16},
}

// NozzleNamed finds a nozzle by its code or its colour.
func NozzleNamed(name string) (Nozzle, error) {
	k := strings.ToLower(strings.TrimSpace(name))
	for _, n := range Nozzles {
		if n.Code == k || n.Colour == k {
			return n, nil
		}
	}
	var names []string
	for _, n := range Nozzles {
		names = append(names, n.Colour)
	}
	return Nozzle{}, fmt.Errorf("no nozzle %q; use an ISO code or one of %s", name, strings.Join(names, ", "))
}

// FlowAt is the nozzle's flow at a pressure, bar: flow goes with the root of pressure.
func (n Nozzle) FlowAt(bar float64) float64 { return n.Flow * math.Sqrt(bar/3) }

// Sprayer is a sprayer's set up.
type Sprayer struct {
	Nozzles  int     // open nozzles
	Flow     float64 // each nozzle's flow, L/min
	Speed    float64 // km/h
	Swath    float64 // the width sprayed each pass, m: the row spacing times rows covered
	Pressure float64 // bar, for reference
}

// Check refuses a set up no sprayer has.
func (s Sprayer) Check() error {
	switch {
	case s.Nozzles < 1 || s.Nozzles > 60:
		return fmt.Errorf("%d nozzles is outside 1 to 60", s.Nozzles)
	case s.Flow <= 0 || s.Flow > 10:
		return fmt.Errorf("a nozzle flow of %g L/min is outside 0 to 10", s.Flow)
	case s.Speed <= 0 || s.Speed > 15:
		return fmt.Errorf("a speed of %g km/h is outside 0 to 15", s.Speed)
	case s.Swath <= 0 || s.Swath > 20:
		return fmt.Errorf("a swath of %g m is outside 0 to 20", s.Swath)
	}
	return nil
}

// Rate is the volume the sprayer puts on each hectare, L/ha: its output a minute over the
// area it passes over in that minute.
func (s Sprayer) Rate() float64 {
	return float64(s.Nozzles) * s.Flow * 600 / (s.Speed * s.Swath)
}

// SpeedFor is the speed that gives a target rate, km/h.
func (s Sprayer) SpeedFor(rate float64) float64 {
	return float64(s.Nozzles) * s.Flow * 600 / (rate * s.Swath)
}

// FlowFor is each nozzle's flow that gives a target rate at the sprayer's speed, L/min.
func (s Sprayer) FlowFor(rate float64) float64 {
	return rate * s.Speed * s.Swath / (600 * float64(s.Nozzles))
}

// PressureFor is the pressure a nozzle must run at to give a flow, bar.
func PressureFor(n Nozzle, flow float64) float64 { return 3 * math.Pow(flow/n.Flow, 2) }

// Choose picks the nozzle that gives a flow within the pressures a sprayer is meant to
// run, nearest to 5 bar, the middle of the usual orchard range.
func Choose(flow, minBar, maxBar float64) (Nozzle, float64, error) {
	type fit struct {
		n   Nozzle
		bar float64
	}
	var fits []fit
	for _, n := range Nozzles {
		p := PressureFor(n, flow)
		if p >= minBar && p <= maxBar {
			fits = append(fits, fit{n, p})
		}
	}
	if len(fits) == 0 {
		return Nozzle{}, 0, fmt.Errorf("no ISO nozzle gives %.2f L/min between %g and %g bar", flow, minBar, maxBar)
	}
	sort.Slice(fits, func(i, j int) bool { return math.Abs(fits[i].bar-5) < math.Abs(fits[j].bar-5) })
	return fits[0].n, fits[0].bar, nil
}

// TimedSpeed is the speed from the seconds taken over a measured distance, km/h.
func TimedSpeed(metres, seconds float64) (float64, error) {
	if metres <= 0 || seconds <= 0 {
		return 0, fmt.Errorf("a run of %g m in %g s", metres, seconds)
	}
	return metres / seconds * 3.6, nil
}

// Tank is what one tankful does.
type Tank struct {
	Area    float64 // m2 a tankful covers
	Product float64 // of the product in each tankful, in the label's unit
	Tanks   float64 // tankfuls for the block
}

// Fill works out a tankful for a block at a rate of water and a product's dose a hectare.
func Fill(tankLitres, rate, dosePerHa, blockArea float64) (Tank, error) {
	if tankLitres <= 0 || rate <= 0 || dosePerHa < 0 || blockArea <= 0 {
		return Tank{}, fmt.Errorf("a tank of %g L at %g L/ha", tankLitres, rate)
	}
	area := tankLitres / rate * 1e4
	return Tank{Area: area, Product: dosePerHa * area / 1e4, Tanks: blockArea / area}, nil
}
