package must

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Sucrose is what a winery adds to raise a must's sugar: it inverts to glucose and
// fructose in the acid must, gaining the water it splits, and each kilogram dissolved adds
// about 0.63 L to the volume.
const (
	SucroseInversion = 360.31 / 342.30
	SucroseVolume    = 0.63 // L for each kg
)

// Zone is a wine-growing zone of the European Union with how far it may raise a must's
// alcohol by adding sugar.
type Zone struct {
	Name     string
	MaxRaise float64 // percent by volume
	Note     string
}

var zones = map[string]Zone{
	"a":    {"A", 3.0, "the coolest: England, Belgium, northern Germany"},
	"b":    {"B", 2.0, "Alsace, Champagne, the Loire, Austria, Baden"},
	"ca":   {"C I", 1.5, "most of France, northern Spain, Slovenia"},
	"ci":   {"C I", 1.5, "most of France, northern Spain, Slovenia"},
	"cii":  {"C II", 1.5, "the Rhone, Languedoc, northern Italy"},
	"ciii": {"C III", 1.5, "the south: Greece, Portugal, Sicily; sugar mostly barred"},
	"none": {"none", 99, "outside the European rules"},
}

// ZoneNamed finds a zone by its letter.
func ZoneNamed(name string) (Zone, error) {
	key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", ""))
	if z, ok := zones[key]; ok {
		return z, nil
	}
	var names []string
	for k := range zones {
		if k != "ca" {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	return Zone{}, fmt.Errorf("no zone %q; use one of %s", name, strings.Join(names, ", "))
}

// Chaptalisation is the sugar that lifts a batch of must to a target strength.
type Chaptalisation struct {
	Sucrose float64 // kg to add
	Volume  float64 // the batch afterwards, L
	Raise   float64 // percent by volume gained
	Allowed bool    // whether the zone allows that much
}

// Chaptalise works out the sucrose to bring litres of must at the given sugar up to the
// target alcohol, with the volume the sugar itself adds.
func Chaptalise(litres float64, s Sugar, target float64, zone Zone) (Chaptalisation, error) {
	if litres <= 0 {
		return Chaptalisation{}, fmt.Errorf("a batch of %g L has nothing to add to", litres)
	}
	p, err := PotentialOf(s, NonSugarSolids, SugarPerDegree)
	if err != nil {
		return Chaptalisation{}, err
	}
	if target <= p.Alcohol {
		return Chaptalisation{}, fmt.Errorf("the must will already make %.1f%%, above the %.1f%% asked for", p.Alcohol, target)
	}
	if target > 16 {
		return Chaptalisation{}, fmt.Errorf("%.1f%% is past what a wine yeast finishes", target)
	}
	want := target * SugarPerDegree // g/L of sugar to end with
	g := 1000 * SucroseInversion
	kg := litres * (want - p.Sugar) / (g - SucroseVolume*want)
	raise := target - p.Alcohol
	return Chaptalisation{
		Sucrose: kg,
		Volume:  litres + kg*SucroseVolume,
		Raise:   raise,
		Allowed: raise <= zone.MaxRaise+1e-9,
	}, nil
}

// Dilution is the water that brings an overripe must down to a target sugar.
type Dilution struct {
	Water  float64 // L to add
	Volume float64 // the batch afterwards, L
	Acid   float64 // the acid afterwards, as the share of what it was
}

// WaterBack works out the water to bring litres of must down to a target Brix, by the mass
// of dissolved solids, which water does not change.
func WaterBack(litres float64, s, target Sugar) (Dilution, error) {
	if litres <= 0 {
		return Dilution{}, fmt.Errorf("a batch of %g L has nothing to dilute", litres)
	}
	if target.Brix >= s.Brix {
		return Dilution{}, fmt.Errorf("water cannot raise %.1f Brix to %.1f", s.Brix, target.Brix)
	}
	if target.Brix <= 0 {
		return Dilution{}, fmt.Errorf("a target of %.1f Brix is no must", target.Brix)
	}
	mass := litres * GravityOf(s.Brix)
	solids := mass * s.Brix / 100
	after := solids * 100 / target.Brix
	vol := after / GravityOf(target.Brix)
	return Dilution{Water: after - mass, Volume: vol, Acid: litres / vol}, nil
}

// Acid is how a must's titratable acidity is written: as grams of tartaric acid in a litre,
// or of sulfuric acid as the French write it.
const TartaricToSulfuric = 98.079 / 150.087

// AcidAddition is a correction to a must's acid.
type AcidAddition struct {
	Product string
	Grams   float64 // g for each litre
	Total   float64 // kg for the batch
	PH      float64 // the pH it should give, roughly
}

// Correctors are the products that move a must's acid, with the grams of each that move the
// acid by a gram a litre as tartaric, negative for those that take it away. Each is weighed
// by its mass for each acid group it gives or takes.
var Correctors = map[string]float64{
	"tartaric":    1,
	"malic":       134.087 / 150.087,           // two acid groups, lighter than tartaric
	"citric":      192.124 / 3 / (150.087 / 2), // three acid groups
	"bicarbonate": -100.115 / 75.04,
	"carbonate":   -100.087 / 150.087,
}

// BufferCapacity is how many milliequivalents of acid a litre of must takes to move its
// pH by one: a ripe must around 120.
const BufferCapacity = 120.0

// AdjustAcid works out the product to move a batch's acid from one level to another, in g/L
// as tartaric, and the pH that should follow from the must's buffer.
func AdjustAcid(litres, from, to, pH float64, product string) (AcidAddition, error) {
	if litres <= 0 {
		return AcidAddition{}, fmt.Errorf("a batch of %g L has nothing to correct", litres)
	}
	if from <= 0 || to <= 0 || from > 20 || to > 20 {
		return AcidAddition{}, fmt.Errorf("acids of %g and %g g/L are outside the 0 to 20 a must holds", from, to)
	}
	if pH < 2.8 || pH > 4.5 {
		return AcidAddition{}, fmt.Errorf("a pH of %g is outside the 2.8 to 4.5 of a must", pH)
	}
	per, ok := Correctors[product]
	if !ok {
		return AcidAddition{}, fmt.Errorf("no product %q; use tartaric, malic, citric, bicarbonate or carbonate", product)
	}
	delta := to - from
	if math.Signbit(delta) != math.Signbit(per) {
		way := "raise"
		if delta < 0 {
			way = "lower"
		}
		return AcidAddition{}, fmt.Errorf("%s cannot %s the acid", product, way)
	}
	grams := delta * per
	meq := delta / 150.087 * 2 * 1000
	return AcidAddition{
		Product: product,
		Grams:   grams,
		Total:   grams * litres / 1000,
		PH:      pH - meq/BufferCapacity,
	}, nil
}

// Lot is a batch of must, for blending.
type Lot struct {
	Litres float64
	Sugar  Sugar
	Acid   float64 // g/L as tartaric
}

// Blend mixes lots: the sugar by the mass of solids each brings, the acid by volume.
func Blend(lots []Lot) (Lot, error) {
	if len(lots) == 0 {
		return Lot{}, fmt.Errorf("nothing to blend")
	}
	var litres, mass, solids, acid float64
	for i, l := range lots {
		if l.Litres <= 0 {
			return Lot{}, fmt.Errorf("lot %d has %g L", i+1, l.Litres)
		}
		m := l.Litres * GravityOf(l.Sugar.Brix)
		litres += l.Litres
		mass += m
		solids += m * l.Sugar.Brix / 100
		acid += l.Acid * l.Litres
	}
	return Lot{Litres: litres, Sugar: Sugar{solids / mass * 100}, Acid: acid / litres}, nil
}
