// Package units reads and writes the quantities a vineyard is planned and run in.
//
// Values are held in base units: metres, square metres, litres, kilograms, degrees
// Celsius, days, metres a second, litres a minute, kilopascals, newtons and tonnes a
// hectare. A figure may be written in metric or US units, and every reader goes through
// Parse so a missing or wrong unit is reported the same way everywhere. A bare "ton" is
// refused: a short ton is about nine tenths of a tonne, and a crop estimated in the wrong
// one is out by a tenth.
package units

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Kind is what a quantity measures.
type Kind int

const (
	Length Kind = iota
	Area
	Volume
	Mass
	Temperature
	Duration
	Speed
	Flow
	Pressure
	Force
	Yield
)

var kindNames = [...]string{"length", "area", "volume", "mass", "temperature", "duration",
	"speed", "flow", "pressure", "force", "yield"}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("Kind(%d)", int(k))
	}
	return kindNames[k]
}

// Conversion factors to the base units.
const (
	Inch     = 0.0254
	Foot     = 0.3048
	Acre     = 4046.8564224
	Hectare  = 10000.0
	Pound    = 0.45359237
	ShortTon = 2000 * Pound
	USGallon = 3.785411784
	Gravity  = 9.80665
	// TonsPerAcre is a short ton an acre in tonnes a hectare.
	TonsPerAcre = ShortTon / 1000 / (Acre / Hectare)
)

var factors = map[Kind]map[string]float64{
	Length: {
		"m": 1, "metre": 1, "metres": 1, "meter": 1, "meters": 1, "mm": 0.001, "cm": 0.01, "km": 1000,
		"in": Inch, "inch": Inch, "inches": Inch, "ft": Foot, "foot": Foot, "feet": Foot,
	},
	Area: {
		"m2": 1, "m^2": 1, "ha": Hectare, "hectare": Hectare, "hectares": Hectare,
		"ac": Acre, "acre": Acre, "acres": Acre, "ft2": Foot * Foot, "sq ft": Foot * Foot,
		"cm2": 1e-4,
	},
	Volume: {
		"l": 1, "litre": 1, "litres": 1, "liter": 1, "liters": 1, "ml": 0.001, "hl": 100,
		"m3": 1000, "gal": USGallon, "gallon": USGallon, "gallons": USGallon,
	},
	Mass: {
		"kg": 1, "g": 0.001, "t": 1000, "tonne": 1000, "tonnes": 1000,
		"lb": Pound, "lbs": Pound, "pound": Pound, "pounds": Pound,
		"short ton": ShortTon, "short tons": ShortTon, "us ton": ShortTon, "us tons": ShortTon,
	},
	Duration: {
		"d": 1, "day": 1, "days": 1, "h": 1.0 / 24, "hr": 1.0 / 24, "hour": 1.0 / 24,
		"hours": 1.0 / 24, "wk": 7, "week": 7, "weeks": 7,
	},
	Speed: {
		"m/s": 1, "km/h": 1 / 3.6, "kph": 1 / 3.6, "mph": 0.44704,
	},
	Flow: {
		"l/min": 1, "l/h": 1.0 / 60, "gal/min": USGallon, "gpm": USGallon, "gal/h": USGallon / 60,
		"gph": USGallon / 60,
	},
	Pressure: {
		"kpa": 1, "bar": 100, "psi": 6.894757293168,
	},
	Force: {
		"n": 1, "kn": 1000, "kgf": Gravity, "lbf": Pound * Gravity,
	},
	Yield: {
		"t/ha": 1, "kg/ha": 0.001, "tons/acre": TonsPerAcre, "ton/acre": TonsPerAcre,
		"tons/ac": TonsPerAcre, "kg/vine": math.NaN(),
	},
}

// MaxMagnitude is the largest number a quantity may be written with.
const MaxMagnitude = 1e15

// tonWords are the bare words for a ton, which could mean either of two masses.
var tonWords = map[string]bool{"ton": true, "tons": true}

var quantity = regexp.MustCompile(`^\s*([-+]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?)\s*(.*?)\s*$`)

// Parse reads a number and its unit, such as "2.4 m", "8 ft" or "14 C", and returns the
// value in the base unit of the kind.
func Parse(text string, kind Kind) (float64, error) {
	m := quantity.FindStringSubmatch(text)
	if m == nil {
		return 0, fmt.Errorf("%q is not a %s: write a number and a unit", text, kind)
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("%q is not a number", m[1])
	}
	if math.Abs(v) > MaxMagnitude {
		// past this no vineyard quantity lies, and a conversion could run to infinity
		return 0, fmt.Errorf("%q is too large to be a %s", text, kind)
	}
	unit := strings.ToLower(strings.Join(strings.Fields(m[2]), " "))
	if unit == "" {
		return 0, fmt.Errorf("%q has no unit; a %s takes one of %s", text, kind, strings.Join(Names(kind), ", "))
	}
	if kind == Temperature {
		return temperature(v, unit, text)
	}
	if kind == Mass && tonWords[unit] {
		return 0, fmt.Errorf("%q: say tonnes or short tons, since a ton is either", text)
	}
	f, ok := factors[kind][unit]
	if !ok || math.IsNaN(f) {
		return 0, fmt.Errorf("%q: %q is not a unit of %s; use one of %s", text, m[2], kind, strings.Join(Names(kind), ", "))
	}
	return v * f, nil
}

func temperature(v float64, unit, text string) (float64, error) {
	switch unit {
	case "c", "°c", "degc":
		return v, nil
	case "f", "°f", "degf":
		return (v - 32) * 5 / 9, nil
	case "k":
		return v - 273.15, nil
	}
	return 0, fmt.Errorf("%q: a temperature is in C, F or K", text)
}

// Names lists the units a kind may be written in, in order.
func Names(kind Kind) []string {
	if kind == Temperature {
		return []string{"C", "F", "K"}
	}
	var out []string
	for n, f := range factors[kind] {
		if !math.IsNaN(f) {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// In converts a base value to the named unit.
func In(v float64, kind Kind, unit string) (float64, error) {
	u := strings.ToLower(unit)
	if kind == Temperature {
		switch u {
		case "c":
			return v, nil
		case "f":
			return v*9/5 + 32, nil
		case "k":
			return v + 273.15, nil
		}
		return 0, fmt.Errorf("%q is not a unit of temperature", unit)
	}
	f, ok := factors[kind][u]
	if !ok || math.IsNaN(f) {
		return 0, fmt.Errorf("%q is not a unit of %s", unit, kind)
	}
	return v / f, nil
}

// Positive reads a quantity that must be above zero.
func Positive(text string, kind Kind) (float64, error) {
	v, err := Parse(text, kind)
	if err != nil {
		return 0, err
	}
	if v <= 0 {
		return 0, fmt.Errorf("%q must be more than zero", text)
	}
	return v, nil
}
