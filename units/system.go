package units

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// System is the set of units results are written in.
type System struct {
	Name        string
	Length      string // rows, wires and blocks
	Short       string // posts, berries and canopies
	Area        string
	Volume      string
	Mass        string // a vine's crop, a cluster
	Heavy       string // a block's crop
	Temperature string
	Speed       string
	Flow        string // an emitter or a nozzle
	Pressure    string
	Force       string
	Yield       string
}

var (
	// Metric is the system used everywhere but the United States.
	Metric = System{
		Name: "metric", Length: "m", Short: "mm", Area: "ha", Volume: "l", Mass: "kg", Heavy: "t",
		Temperature: "C", Speed: "km/h", Flow: "l/h", Pressure: "bar", Force: "N", Yield: "t/ha",
	}
	// US is the system of American vineyards: feet, acres, gallons and short tons.
	US = System{
		Name: "us", Length: "ft", Short: "in", Area: "acres", Volume: "gal", Mass: "lb",
		Heavy: "short tons", Temperature: "F", Speed: "mph", Flow: "gph", Pressure: "psi",
		Force: "lbf", Yield: "tons/acre",
	}
)

// SystemNamed finds a system by name.
func SystemNamed(name string) (System, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "metric", "si":
		return Metric, nil
	case "us", "imperial":
		return US, nil
	}
	return System{}, fmt.Errorf("no unit system %q; use metric or us", name)
}

// Number writes v to the given decimals, never as -0 and never with a trailing point.
func Number(v float64, decimals int) string {
	if math.IsNaN(v) {
		return "-"
	}
	if math.IsInf(v, 1) {
		return "inf"
	}
	if math.IsInf(v, -1) {
		return "-inf"
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s
}

// Format writes a base value in the named unit, to the given decimals.
func Format(v float64, kind Kind, unit string, decimals int) string {
	x, err := In(v, kind, unit)
	if err != nil {
		return Number(v, decimals) + " ?" + unit
	}
	return Number(x, decimals) + " " + unit
}

// Unit is the unit a system writes a kind in.
func (s System) Unit(kind Kind) string {
	switch kind {
	case Length:
		return s.Length
	case Area:
		return s.Area
	case Volume:
		return s.Volume
	case Mass:
		return s.Mass
	case Temperature:
		return s.Temperature
	case Speed:
		return s.Speed
	case Flow:
		return s.Flow
	case Pressure:
		return s.Pressure
	case Force:
		return s.Force
	case Yield:
		return s.Yield
	}
	return "days"
}

// Write formats a base value in the system's unit for its kind.
func (s System) Write(v float64, kind Kind, decimals int) string {
	return Format(v, kind, s.Unit(kind), decimals)
}

// ShortLength writes a small length, a post or a berry, in mm or inches.
func (s System) ShortLength(v float64, decimals int) string {
	return Format(v, Length, s.Short, decimals)
}

// Tonnage writes a block's crop in tonnes or short tons.
func (s System) Tonnage(kg float64, decimals int) string {
	return Format(kg, Mass, s.Heavy, decimals)
}

// Degrees writes a difference of temperatures, which takes no offset.
func (s System) Degrees(delta float64, decimals int) string {
	if s.Temperature == "F" {
		return Number(delta*9/5, decimals) + " F"
	}
	return Number(delta, decimals) + " C"
}
