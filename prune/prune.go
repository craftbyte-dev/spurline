// Package prune judges a vine's balance from what is cut off it in winter and sets how many
// buds to leave for the coming season.
//
// The wood pruned off is a measure of last season's growth, and the crop set against it
// says whether the vine carried what it grew. The Ravaz index, crop over pruning weight,
// sits between 5 and 10 in a balanced vinifera vine. Pruning weight on each metre of row
// shows vigour: under 0.3 kg is weak, over 1 kg is too strong for the space. Balanced
// pruning leaves buds in proportion to that growth: so many for the first pound of wood and
// so many for each pound after.
package prune

import (
	"fmt"
	"math"
)

// Vine is one vine, or the mean of a sample, as found at pruning.
type Vine struct {
	Wood  float64 // pruning weight, kg
	Canes int     // canes pruned off
	Crop  float64 // last season's crop, kg
}

// Formula is a balanced pruning formula: buds for the first pound of wood and for each pound
// after, as the New York trials set them.
type Formula struct {
	First, Each float64
	Cap         float64 // the most buds a vine is ever left
}

// Formulas are the usual ones by kind of vine.
var Formulas = map[string]Formula{
	"vinifera":     {First: 20, Each: 20, Cap: 60},
	"hybrid":       {First: 20, Each: 10, Cap: 60},
	"concord":      {First: 30, Each: 10, Cap: 70},
	"large hybrid": {First: 10, Each: 10, Cap: 50},
}

// Pound is the formula's unit of wood, kg.
const Pound = 0.45359237

// Buds is the buds to leave on a vine with the given pruning weight, kg.
func (f Formula) Buds(wood float64) float64 {
	if wood <= 0 {
		return 0
	}
	lb := wood / Pound
	b := f.First
	if lb > 1 {
		b += f.Each * (lb - 1)
	} else {
		b *= lb
	}
	return math.Min(f.Cap, math.Round(b))
}

// Targets for a balanced vine.
const (
	MinRavaz, MaxRavaz = 5.0, 10.0
	MinWood, MaxWood   = 0.3, 1.0   // kg a metre of row
	MinCane, MaxCane   = 0.02, 0.04 // kg a cane
)

// Assessment is a vine judged at pruning.
type Assessment struct {
	Ravaz    float64 // crop over pruning weight
	PerMetre float64 // pruning weight on each metre of row, kg
	Cane     float64 // the mean cane, kg
	Buds     float64 // to leave by the formula
	Findings []string
}

// Assess judges a vine planted the given distance from the next, and sets its buds by the
// formula.
func Assess(v Vine, vineSpacing float64, f Formula) (Assessment, error) {
	switch {
	case v.Wood <= 0 || v.Wood > 20:
		return Assessment{}, fmt.Errorf("a pruning weight of %g kg is outside 0 to 20", v.Wood)
	case v.Crop < 0 || v.Crop > 60:
		return Assessment{}, fmt.Errorf("a crop of %g kg is outside 0 to 60", v.Crop)
	case v.Canes < 0 || v.Canes > 300:
		return Assessment{}, fmt.Errorf("%d canes is outside 0 to 300", v.Canes)
	case vineSpacing <= 0 || vineSpacing > 6:
		return Assessment{}, fmt.Errorf("vines %g m apart is outside 0 to 6", vineSpacing)
	}
	a := Assessment{Ravaz: v.Crop / v.Wood, PerMetre: v.Wood / vineSpacing, Buds: f.Buds(v.Wood)}
	if v.Canes > 0 {
		a.Cane = v.Wood / float64(v.Canes)
	}
	if v.Crop > 0 {
		switch {
		case a.Ravaz < MinRavaz:
			a.Findings = append(a.Findings, fmt.Sprintf("a Ravaz index of %.1f: vegetative, more wood than fruit; leave more buds", a.Ravaz))
		case a.Ravaz > MaxRavaz:
			a.Findings = append(a.Findings, fmt.Sprintf("a Ravaz index of %.1f: overcropped for its growth; leave fewer buds or thin", a.Ravaz))
		}
	}
	switch {
	case a.PerMetre < MinWood:
		a.Findings = append(a.Findings, fmt.Sprintf("%.2f kg of wood a metre: weak; check water, nutrition and roots", a.PerMetre))
	case a.PerMetre > MaxWood:
		a.Findings = append(a.Findings, fmt.Sprintf("%.2f kg of wood a metre: too vigorous for its space; a divided canopy or a devigorating cover crop", a.PerMetre))
	}
	if v.Canes > 0 {
		switch {
		case a.Cane < MinCane:
			a.Findings = append(a.Findings, fmt.Sprintf("canes of %.0f g: thin, from shade or crowding", a.Cane*1000))
		case a.Cane > MaxCane*2:
			a.Findings = append(a.Findings, fmt.Sprintf("canes of %.0f g: bull canes, too few shoots for the vigour", a.Cane*1000))
		}
	}
	return a, nil
}

// Plan is the buds to leave for a target crop.
type Plan struct {
	Buds   float64 // nodes to leave on each vine
	Shoots float64 // the shoots they should give
}

// BudsFor works out the buds to leave on a vine for a target crop, kg, from the weight of a
// bunch, the bunches on each shoot and the share of buds that burst.
func BudsFor(crop, bunch, perShoot, burst float64) (Plan, error) {
	switch {
	case crop <= 0 || crop > 60:
		return Plan{}, fmt.Errorf("a target of %g kg a vine is outside 0 to 60", crop)
	case bunch <= 0 || bunch > 1:
		return Plan{}, fmt.Errorf("a bunch of %g kg is outside 0 to 1", bunch)
	case perShoot <= 0 || perShoot > 4:
		return Plan{}, fmt.Errorf("%g bunches a shoot is outside 0 to 4", perShoot)
	case burst <= 0 || burst > 1:
		return Plan{}, fmt.Errorf("a budburst of %g is outside 0 to 1", burst)
	}
	shoots := crop / (bunch * perShoot)
	return Plan{Buds: math.Ceil(shoots / burst), Shoots: shoots}, nil
}
