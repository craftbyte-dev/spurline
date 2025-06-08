package must

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Grapes give their juice in fractions: what runs free from the crusher or the fermenter,
// then what each pressing adds. White grapes are pressed before they ferment, reds after,
// and a sparkling base keeps only the gentle first pressing, the cuvee.

// Fraction is one part of the yield from a tonne of grapes.
type Fraction struct {
	Name   string
	Litres float64 // a tonne
}

// Style is a way of making wine with the yield its fractions give.
type Style struct {
	Name      string
	Fractions []Fraction
	Losses    float64 // the share lost to lees, filtering and topping before bottling
}

// Styles are the usual yields.
var Styles = map[string]Style{
	"white":     {"white", []Fraction{{"free run", 500}, {"light press", 150}, {"hard press", 60}}, 0.06},
	"red":       {"red", []Fraction{{"free run", 580}, {"press", 150}}, 0.07},
	"rose":      {"rose", []Fraction{{"free run", 520}, {"light press", 130}}, 0.06},
	"sparkling": {"sparkling", []Fraction{{"cuvee", 500}, {"taille", 125}}, 0.05},
}

// StyleNamed finds a style.
func StyleNamed(name string) (Style, error) {
	if s, ok := Styles[strings.ToLower(strings.TrimSpace(name))]; ok {
		return s, nil
	}
	var keys []string
	for k := range Styles {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return Style{}, fmt.Errorf("no style %q; use one of %s", name, strings.Join(keys, ", "))
}

// Crushed is what a pick of grapes makes.
type Crushed struct {
	Fractions []Fraction // litres from the whole pick
	Juice     float64    // L kept
	Wine      float64    // L after losses
	Bottles   int        // of the bottle size
	Cases     int        // of twelve
}

// Crush works out what tonnes of grapes make in a style, keeping only the fractions named
// in keep, or all of them if keep is empty, bottled in bottles of the size given, L.
func Crush(tonnes float64, s Style, keep []string, bottle float64) (Crushed, error) {
	if tonnes <= 0 || tonnes > 1e5 {
		return Crushed{}, fmt.Errorf("a pick of %g t is outside 0 to 100000", tonnes)
	}
	if bottle <= 0 || bottle > 30 {
		return Crushed{}, fmt.Errorf("a bottle of %g L", bottle)
	}
	kept := map[string]bool{}
	for _, k := range keep {
		kept[strings.ToLower(strings.TrimSpace(k))] = true
	}
	var c Crushed
	found := 0
	for _, f := range s.Fractions {
		l := f.Litres * tonnes
		c.Fractions = append(c.Fractions, Fraction{f.Name, l})
		if len(kept) == 0 || kept[f.Name] {
			c.Juice += l
			found++
		}
	}
	if len(kept) > 0 && found != len(kept) {
		var names []string
		for _, f := range s.Fractions {
			names = append(names, f.Name)
		}
		return Crushed{}, fmt.Errorf("a %s wine has the fractions %s", s.Name, strings.Join(names, ", "))
	}
	c.Wine = c.Juice * (1 - s.Losses)
	c.Bottles = int(math.Floor(c.Wine / bottle))
	c.Cases = c.Bottles / 12
	return c, nil
}

// TonnesFor is the grapes it takes to make a number of cases of twelve bottles in a style,
// keeping every fraction.
func TonnesFor(cases int, s Style, bottle float64) float64 {
	litres := 0.0
	for _, f := range s.Fractions {
		litres += f.Litres
	}
	return float64(cases) * 12 * bottle / (1 - s.Losses) / litres
}
