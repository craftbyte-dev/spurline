// Package must works with grape juice before and during fermentation: the scales its
// sugar is read in, the alcohol that sugar will make, and the additions that correct it.
//
// The four sugar scales all measure the same thing, the density the dissolved sugar gives
// the juice, so they convert by way of specific gravity. Brix is the percentage of sugar
// by mass; specific gravity is the density against water at 20 C; Oechsle is the
// thousandths above water's; Baume is the old hydrometer scale of Europe, near one degree
// for each point of potential alcohol.
package must

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Scale names a way of writing a must's sugar.
type Scale int

const (
	Brix Scale = iota
	SpecificGravity
	Oechsle
	Baume
)

var scaleNames = [...]string{"brix", "sg", "oechsle", "baume"}

func (s Scale) String() string {
	if s < 0 || int(s) >= len(scaleNames) {
		return fmt.Sprintf("Scale(%d)", int(s))
	}
	return scaleNames[s]
}

// ScaleNamed finds a scale by any of the names it is written with.
func ScaleNamed(name string) (Scale, error) {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(name), "°")) {
	case "brix", "bx", "b":
		return Brix, nil
	case "sg", "gravity", "specific gravity":
		return SpecificGravity, nil
	case "oe", "oechsle", "öchsle":
		return Oechsle, nil
	case "baume", "be", "baumé":
		return Baume, nil
	}
	return 0, fmt.Errorf("no sugar scale %q; use brix, sg, oechsle or baume", name)
}

// The span the conversions are good for: from a ferment gone dry, which a hydrometer
// reads below water because alcohol is lighter, to the sweetest late harvest.
const (
	MinBrix = -5.0
	MaxBrix = 40.0
)

// GravityOf is the specific gravity of a must of the given Brix.
func GravityOf(brix float64) float64 {
	return 1 + brix/(258.6-brix/258.2*227.1)
}

// BrixOf is the Brix of a must of the given specific gravity, the inverse of GravityOf
// found by bisection so the two agree exactly.
func BrixOf(sg float64) float64 {
	lo, hi := -5.0, 50.0
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		if GravityOf(mid) < sg {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// Sugar is a must's sugar, held as Brix.
type Sugar struct{ Brix float64 }

// From reads a value on a scale as Sugar.
func From(v float64, s Scale) Sugar {
	switch s {
	case SpecificGravity:
		return Sugar{BrixOf(v)}
	case Oechsle:
		return Sugar{BrixOf(1 + v/1000)}
	case Baume:
		return Sugar{BrixOf(145 / (145 - v))}
	}
	return Sugar{v}
}

// In writes the sugar on a scale.
func (s Sugar) In(scale Scale) float64 {
	sg := GravityOf(s.Brix)
	switch scale {
	case SpecificGravity:
		return sg
	case Oechsle:
		return (sg - 1) * 1000
	case Baume:
		return 145 * (1 - 1/sg)
	}
	return s.Brix
}

// Decimals is how finely each scale is read on a refractometer or hydrometer.
func (s Scale) Decimals() int {
	switch s {
	case SpecificGravity:
		return 3
	case Oechsle:
		return 0
	}
	return 1
}

// Write writes the sugar on a scale as it is read, with the scale's name.
func (s Sugar) Write(scale Scale) string {
	v := s.In(scale)
	n := strconv.FormatFloat(v, 'f', scale.Decimals(), 64)
	switch scale {
	case SpecificGravity:
		return "SG " + n
	case Oechsle:
		return n + " Oe"
	case Baume:
		return n + " Baume"
	}
	return n + " Brix"
}

var reading = regexp.MustCompile(`^\s*([-+]?(?:\d+\.?\d*|\.\d+))\s*°?\s*([a-zA-Zé ]*?)\s*$`)

// Parse reads a sugar reading such as "23.5 Brix", "1.098 sg", "95 Oe" or "13 Baume". A
// bare number between 0.95 and 1.2 can only be a gravity, so "1.098" alone is read so.
func Parse(text string) (Sugar, error) {
	t := strings.TrimSpace(text)
	if strings.HasPrefix(strings.ToLower(t), "sg") {
		t = strings.TrimSpace(t[2:]) + " sg"
	}
	m := reading.FindStringSubmatch(t)
	if m == nil {
		return Sugar{}, fmt.Errorf("%q is not a sugar reading: write a number and brix, sg, oe or baume", text)
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return Sugar{}, fmt.Errorf("%q is not a number", m[1])
	}
	var scale Scale
	if m[2] == "" {
		if v < 0.95 || v > 1.2 {
			return Sugar{}, fmt.Errorf("%q has no scale; write brix, sg, oe or baume after it", text)
		}
		scale = SpecificGravity
	} else if scale, err = ScaleNamed(m[2]); err != nil {
		return Sugar{}, fmt.Errorf("%q: %v", text, err)
	}
	s := From(v, scale)
	if s.Brix < MinBrix || s.Brix > MaxBrix || math.IsNaN(s.Brix) {
		return Sugar{}, fmt.Errorf("%q is %.1f Brix, outside the %g to %g a must can read", text, s.Brix, MinBrix, MaxBrix)
	}
	return s, nil
}
