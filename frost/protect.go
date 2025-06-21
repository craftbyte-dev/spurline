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
