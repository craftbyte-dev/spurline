package frost

import (
	"fmt"
	"math"
)

// Overhead sprinklers must lay down water fast enough that the ice on the buds keeps a film
// of liquid water freezing, which holds them at 0 C. The colder the night and the stronger
// the wind, the faster it must go, from Gerber and Martsolf's tables.
var rateTemps = []float64{-2.2, -3.3, -4.4, -5.6, -6.7}

// rateWinds are the wind speeds the rate table is given at, m/s.
var rateWinds = []float64{0.5, 1.5, 3.0}

// rates is mm an hour for each temperature (rows) and wind (columns).
var rates = [][]float64{
	{2.5, 2.5, 3.0},
	{2.5, 3.0, 3.8},
	{3.0, 3.8, 5.1},
	{3.8, 5.1, 6.4},
	{4.6, 6.4, 7.6},
}

// interp is the place of a value along an ascending or descending axis, as an index and a
// share toward the next, clamped to the ends.
func interp(axis []float64, v float64) (int, float64) {
	asc := axis[len(axis)-1] > axis[0]
	for i := 0; i+1 < len(axis); i++ {
		a, b := axis[i], axis[i+1]
		if (asc && v <= b) || (!asc && v >= b) {
			s := (v - a) / (b - a)
			return i, math.Max(0, math.Min(1, s))
		}
	}
	return len(axis) - 2, 1
}

// SprinklerRate is the water to lay down, mm an hour, on a night falling to the given low
// in a wind of the given speed. Past the colder end of the table sprinklers cannot keep up.
func SprinklerRate(low, wind float64) (float64, error) {
	if wind < 0 || wind > 4.5 {
		return 0, fmt.Errorf("sprinklers cannot protect in a wind of %g m/s; above about 4 the ice cools faster than water can freeze", wind)
	}
	if low < -6.7 {
		return 0, fmt.Errorf("a low of %.1f C is past what sprinklers can hold", low)
	}
	if low > 0 {
		return 0, nil
	}
	i, s := interp(rateTemps, math.Min(low, rateTemps[0]))
	j, u := interp(rateWinds, wind)
	at := func(r, c int) float64 { return rates[r][c] }
	top := at(i, j)*(1-u) + at(i, j+1)*u
	bottom := at(i+1, j)*(1-u) + at(i+1, j+1)*u
	return top*(1-s) + bottom*s, nil
}

// Sprinkling is what a night of sprinkling takes.
type Sprinkling struct {
	Rate  float64 // mm an hour
	Flow  float64 // L a minute over the block
	Water float64 // m3 over the night
}

// Sprinkle works out the flow and water to sprinkle an area, m2, at a rate for some hours.
func Sprinkle(area, rate, hours float64) (Sprinkling, error) {
	if area <= 0 || hours <= 0 || hours > 16 {
		return Sprinkling{}, fmt.Errorf("sprinkling %g m2 for %g hours", area, hours)
	}
	// a millimetre over a square metre is a litre
	return Sprinkling{Rate: rate, Flow: rate * area / 60, Water: rate * area * hours / 1000}, nil
}

// A wind machine draws down the warmer air an inversion holds above the vines on a still,
// clear night. It gains about half the inversion's strength, the warmth at ten metres over
// that at the buds, over the four or five hectares it reaches, and nothing on a windy or
// cloudy night, when there is no inversion to draw on.
const (
	MachineReach   = 45000.0 // m2 one machine protects
	MachineFuel    = 11.0    // L of diesel a machine burns an hour
	MachineMaxWind = 2.5     // m/s past which the inversion breaks up
	MinInversion   = 1.0     // C of inversion worth running for
	InversionShare = 0.5     // the share of the inversion a machine wins back
)

// Machines is what wind machines do for a block on a night.
type Machines struct {
	Count int
	Gain  float64 // C won at the buds
	Fuel  float64 // L over the night
	Works bool
	Why   string
}

// WindMachines works out the machines a block of the given area needs and what they gain on
// a night with an inversion of the given strength, C, and wind, m/s, run for some hours.
func WindMachines(area, inversion, wind, hours float64) (Machines, error) {
	if area <= 0 || hours <= 0 || hours > 16 || inversion < -10 || inversion > 15 || wind < 0 {
		return Machines{}, fmt.Errorf("machines over %g m2 for %g hours, an inversion of %g C and a wind of %g m/s", area, hours, inversion, wind)
	}
	m := Machines{Count: int(math.Ceil(area / MachineReach))}
	m.Fuel = float64(m.Count) * MachineFuel * hours
	switch {
	case wind > MachineMaxWind:
		m.Why = fmt.Sprintf("a wind of %.1f m/s already mixes the air; there is no inversion to draw down", wind)
	case inversion < MinInversion:
		m.Why = fmt.Sprintf("an inversion of %.1f C holds too little warmth overhead", inversion)
	default:
		m.Gain, m.Works = inversion*InversionShare, true
	}
	return m, nil
}

// Advice says which means of protection hold buds at a stage above their ten percent point
// on a night with the given low, inversion and wind.
func Advice(s Stage, low, inversion, wind float64) []string {
	var out []string
	if low >= s.Ten {
		return []string{fmt.Sprintf("no protection needed: %.1f C is above the %.1f C that harms buds at %s", low, s.Ten, s.Name)}
	}
	if wind <= MachineMaxWind && inversion >= MinInversion {
		if low+inversion*InversionShare >= s.Ten {
			out = append(out, fmt.Sprintf("wind machines: they win %.1f C, enough", inversion*InversionShare))
		} else {
			out = append(out, fmt.Sprintf("wind machines alone fall short: %.1f C won of the %.1f C needed", inversion*InversionShare, s.Ten-low))
		}
	}
	if r, err := SprinklerRate(low, wind); err == nil {
		out = append(out, fmt.Sprintf("overhead sprinklers at %.1f mm an hour, started before the wet bulb reaches the danger point", r))
	} else {
		out = append(out, "not sprinklers: "+err.Error())
	}
	return out
}
