package must

import (
	"fmt"
	"math"
)

// Solids and sugar: Brix counts every dissolved solid, but acids, minerals and pigments
// make up some of it and do not ferment. About 25 g/L of a ripe must is such solids.
const (
	// NonSugarSolids is the default dissolved solids that will not ferment, g/L.
	NonSugarSolids = 25.0
	// SugarPerDegree is the sugar that makes one percent of alcohol by volume, g/L. The
	// European figure; reds fermented warm on their skins often need 17 or more.
	SugarPerDegree = 16.83
	// AlcoholDensity is ethanol's density at 20 C, g/mL.
	AlcoholDensity = 0.78924
)

// Potential is what a must will ferment to.
type Potential struct {
	Solids  float64 // dissolved solids, g/L
	Sugar   float64 // fermentable sugar, g/L
	Alcohol float64 // alcohol when fermented dry, percent by volume
}

// PotentialOf is the alcohol a must will give, with the given unfermentable solids and the
// sugar each degree takes.
func PotentialOf(s Sugar, nonSugar, perDegree float64) (Potential, error) {
	if nonSugar < 0 || nonSugar > 100 {
		return Potential{}, fmt.Errorf("unfermentable solids of %g g/L are outside 0 to 100", nonSugar)
	}
	if perDegree < 14 || perDegree > 20 {
		return Potential{}, fmt.Errorf("%g g/L for each degree is outside the 14 to 20 seen in practice", perDegree)
	}
	solids := 10 * s.Brix * GravityOf(s.Brix)
	sugar := math.Max(0, solids-nonSugar)
	return Potential{Solids: solids, Sugar: sugar, Alcohol: sugar / perDegree}, nil
}

// BrixForAlcohol is the Brix a must needs to ferment to a given strength.
func BrixForAlcohol(abv, nonSugar, perDegree float64) float64 {
	want := abv*perDegree + nonSugar
	lo, hi := 0.0, MaxBrix+10
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		if 10*mid*GravityOf(mid) < want {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// waterDensity is the cubic every hydrometer correction table is built on: how a glass
// instrument and the water it floats in swell with the temperature, in Fahrenheit.
func waterDensity(f float64) float64 {
	return 1.00130346 - 0.000134722124*f + 0.00000204052596*f*f - 0.00000000232820948*f*f*f
}

// CorrectHydrometer corrects a gravity read at one temperature on a hydrometer calibrated
// at another, both in C. A warm must reads light.
func CorrectHydrometer(reading, celsius, calibrated float64) (float64, error) {
	if celsius < 0 || celsius > 45 {
		return 0, fmt.Errorf("a must at %g C is outside the 0 to 45 C a hydrometer is read at", celsius)
	}
	if calibrated < 10 || calibrated > 25 {
		return 0, fmt.Errorf("a hydrometer calibrated at %g C is outside the 10 to 25 C they are made for", calibrated)
	}
	f := celsius*9/5 + 32
	fc := calibrated*9/5 + 32
	return reading * waterDensity(f) / waterDensity(fc), nil
}

// Ferment is a reading taken partway through a ferment with a refractometer, which alcohol
// throws off, set against the must's reading before it began.
type Ferment struct {
	Gravity float64 // the true specific gravity now
	Alcohol float64 // alcohol made so far, percent by volume
	Left    float64 // the share of the sugar still to ferment, 0 to 1
}

// AlcoholBrix is how far each degree of alcohol lifts a refractometer's reading, Brix. A
// dry wine from 24 Brix reads about 8.
const AlcoholBrix = 0.40

// alcoholGravity is how far each degree of alcohol lowers the specific gravity.
const alcoholGravity = 0.0013

// Refractometer works out where a ferment stands from the must's Brix before it began and
// a refractometer's Brix now. The reading is the unfermentable solids, the sugar still to
// ferment and the alcohol made from the rest, each weighed by how it bends light.
func Refractometer(original, now float64) (Ferment, error) {
	if original <= 0 || original > MaxBrix {
		return Ferment{}, fmt.Errorf("an original reading of %g Brix is outside 0 to %g", original, MaxBrix)
	}
	if now < 0 || now > original {
		return Ferment{}, fmt.Errorf("a reading of %g Brix now must lie between 0 and the original %g", now, original)
	}
	p, err := PotentialOf(Sugar{original}, NonSugarSolids, SugarPerDegree)
	if err != nil {
		return Ferment{}, err
	}
	solids := math.Min(original, NonSugarSolids/10/GravityOf(original))
	sugar := original - solids
	left := 1.0
	if span := sugar - AlcoholBrix*p.Alcohol; span > 0 {
		left = (now - solids - AlcoholBrix*p.Alcohol) / span
	}
	left = math.Max(0, math.Min(1, left))
	abv := p.Alcohol * (1 - left)
	return Ferment{
		Gravity: GravityOf(solids+sugar*left) - alcoholGravity*abv,
		Alcohol: abv,
		Left:    left,
	}, nil
}
