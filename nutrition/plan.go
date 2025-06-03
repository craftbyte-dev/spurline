package nutrition

import (
	"fmt"
	"sort"
	"strings"
)

// Removal is what each tonne of fruit takes out of the vineyard, kg of each nutrient.
var Removal = map[string]float64{"N": 1.7, "P": 0.3, "K": 2.6, "Mg": 0.15}

// PruningsRemoval is what a hectare's prunings take out when they are carried off rather
// than mulched back, kg.
var PruningsRemoval = map[string]float64{"N": 8, "P": 1.2, "K": 7, "Mg": 1.2}

// Uptake is the share of a fertiliser's nutrient the vine takes up; the rest is lost to
// leaching, the air or the soil.
var Uptake = map[string]float64{"N": 0.5, "P": 0.3, "K": 0.6, "Mg": 0.5}

// Product is a fertiliser and what a kilogram of it holds of each nutrient as the element.
type Product struct {
	Name    string
	Content map[string]float64
	Label   string
}

// Phosphate and potash on labels are written as oxides; these turn them to the element.
const (
	P2O5ToP = 0.4364
	K2OToK  = 0.8301
)

// Products are the fertilisers used in vineyards.
var Products = map[string]Product{
	"urea":               {"urea", map[string]float64{"N": 0.46}, "46-0-0"},
	"calcium nitrate":    {"calcium nitrate", map[string]float64{"N": 0.155}, "15.5-0-0"},
	"ammonium sulfate":   {"ammonium sulfate", map[string]float64{"N": 0.21}, "21-0-0"},
	"map":                {"monoammonium phosphate", map[string]float64{"N": 0.11, "P": 0.52 * P2O5ToP}, "11-52-0"},
	"potassium sulfate":  {"potassium sulfate", map[string]float64{"K": 0.50 * K2OToK}, "0-0-50"},
	"potassium chloride": {"potassium chloride", map[string]float64{"K": 0.60 * K2OToK}, "0-0-60"},
	"magnesium sulfate":  {"magnesium sulfate", map[string]float64{"Mg": 0.099}, "Mg 9.9%"},
}

// ProductNamed finds a product.
func ProductNamed(name string) (Product, error) {
	if p, ok := Products[strings.ToLower(strings.TrimSpace(name))]; ok {
		return p, nil
	}
	var keys []string
	for k := range Products {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return Product{}, fmt.Errorf("no fertiliser %q; use one of %s", name, strings.Join(keys, ", "))
}

// Need is one nutrient's need for a season.
type Need struct {
	Nutrient string
	Removed  float64 // kg/ha taken off with the crop and prunings
	Factor   float64 // the petiole's call: more for a short vine, none for one in excess
	Apply    float64 // kg/ha of the element to apply, uptake allowed for
}

// levelFactor is how a petiole level scales a nutrient's dose.
var levelFactor = map[Level]float64{Deficient: 1.5, Low: 1.2, Adequate: 1, High: 0}

// Plan works out each nutrient's need for a crop, t/ha, from what it removes and what the
// petioles showed; prunings carried off add theirs.
func Plan(crop float64, prunings bool, petioles Judgement) ([]Need, error) {
	if crop < 0 || crop > 40 {
		return nil, fmt.Errorf("a crop of %g t/ha is outside 0 to 40", crop)
	}
	levels := map[string]Level{}
	for _, n := range petioles.Nutrients {
		levels[n.Range.Nutrient] = n.Level
	}
	var out []Need
	for _, nut := range []string{"N", "P", "K", "Mg"} {
		n := Need{Nutrient: nut, Removed: crop * Removal[nut], Factor: 1}
		if prunings {
			n.Removed += PruningsRemoval[nut]
		}
		if l, ok := levels[nut]; ok {
			n.Factor = levelFactor[l]
		}
		n.Apply = n.Removed * n.Factor / Uptake[nut]
		out = append(out, n)
	}
	return out, nil
}

// Dose is the product needed to supply a nutrient's element, kg/ha.
func Dose(p Product, nutrient string, element float64) (float64, error) {
	c, ok := p.Content[nutrient]
	if !ok || c <= 0 {
		return 0, fmt.Errorf("%s supplies no %s", p.Name, nutrient)
	}
	return element / c, nil
}
