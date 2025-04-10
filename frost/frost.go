// Package frost judges a spring night's danger to the buds and when to act against it.
//
// A bud's hardiness falls as it swells and opens: a dormant bud stands many degrees of frost
// and a green shoot hardly any. Each stage has the temperature that kills a tenth of buds
// and the one that kills nine tenths. Sprinklers protect by the heat water gives up as it
// freezes, but water evaporating first cools the bud toward the wet bulb temperature, so
// they must be started while the wet bulb is still safely above the danger point, which in
// dry air is well above the air temperature that alarms anyone.
package frost

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Stage is a bud stage with the temperatures that kill a tenth and nine tenths of buds, C.
type Stage struct {
	Name     string
	Order    int
	Ten      float64
	Ninety   float64
	Describe string
}

// Stages are the bud stages from the Washington State critical temperature tables.
var Stages = []Stage{
	{"dormant", 0, -17.0, -23.0, "winter buds before any swelling"},
	{"first swell", 1, -11.1, -16.1, "scales parting"},
	{"late swell", 2, -6.1, -11.7, "buds swollen, scales open"},
	{"wool", 3, -4.4, -9.4, "brown wool showing"},
	{"budburst", 4, -3.3, -7.2, "green tissue showing"},
	{"first leaf", 5, -3.3, -5.6, "one leaf unfolded"},
	{"second leaf", 6, -2.2, -3.9, "two leaves unfolded"},
	{"third leaf", 7, -2.2, -3.9, "three leaves unfolded"},
	{"fourth leaf", 8, -2.2, -3.9, "four leaves unfolded and on"},
	{"flowering", 9, -0.6, -1.7, "caps falling"},
}

// StageNamed finds a stage.
func StageNamed(name string) (Stage, error) {
	k := strings.ToLower(strings.TrimSpace(name))
	for _, s := range Stages {
		if s.Name == k {
			return s, nil
		}
	}
	var names []string
	for _, s := range Stages {
		names = append(names, s.Name)
	}
	return Stage{}, fmt.Errorf("no bud stage %q; use one of %s", name, strings.Join(names, ", "))
}

// Kill is the share of buds a stage loses at a temperature: none above a little warmer
// than its ten percent point, all below a little colder than its ninety, and on a straight
// line between.
func (s Stage) Kill(celsius float64) float64 {
	span := s.Ten - s.Ninety
	top := s.Ten + span/8
	bottom := s.Ninety - span/8
	switch {
	case celsius >= top:
		return 0
	case celsius <= bottom:
		return 1
	}
	return (top - celsius) / (top - bottom)
}

// DewPoint is the air's dew point from its temperature and relative humidity, by the
// Magnus formula.
func DewPoint(celsius, humidity float64) float64 {
	g := math.Log(humidity/100) + 17.62*celsius/(243.12+celsius)
	return 243.12 * g / (17.62 - g)
}

// Humidity is the relative humidity of air at a temperature with a dew point.
func Humidity(celsius, dew float64) float64 {
	sat := func(t float64) float64 { return math.Exp(17.62 * t / (243.12 + t)) }
	return math.Min(100, 100*sat(dew)/sat(celsius))
}

// WetBulb is the wet bulb temperature of air at a temperature and humidity, by Stull's
// formula, good to about a third of a degree at ordinary pressures.
func WetBulb(celsius, humidity float64) float64 {
	t, rh := celsius, humidity
	return t*math.Atan(0.151977*math.Sqrt(rh+8.313659)) + math.Atan(t+rh) - math.Atan(rh-1.676331) +
		0.00391838*math.Pow(rh, 1.5)*math.Atan(0.023101*rh) - 4.686035
}

// StartSprinklers is the air temperature at which to start sprinklers on a night with the
// given dew point: when the wet bulb has fallen to the stage's ten percent point and a
// margin, since the first water to land cools the buds toward it.
func StartSprinklers(s Stage, dew, margin float64) (float64, error) {
	if margin < 0 || margin > 5 {
		return 0, fmt.Errorf("a margin of %g C is outside 0 to 5", margin)
	}
	if dew < -30 || dew > 25 {
		// Stull's formula holds down to about five percent humidity, which a frost night
		// with a dew point below -30 C would be below
		return 0, fmt.Errorf("a dew point of %g C is outside the -30 to 25 C of a spring night", dew)
	}
	want := s.Ten + margin
	if dew >= want {
		// air this moist reaches the danger point only at the dew point itself
		return want, nil
	}
	lo, hi := want, 30.0
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		if WetBulb(mid, Humidity(mid, dew)) < want {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

// ByOrder lists the stages from the hardiest.
func ByOrder() []Stage {
	out := append([]Stage(nil), Stages...)
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}
