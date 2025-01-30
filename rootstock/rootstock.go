// Package rootstock is the catalogue of the rootstocks a vine is grafted on, and a way to
// choose among them for a site.
//
// Almost every vine in the world grows on American roots since phylloxera, the root louse,
// came to Europe in the 1860s. The stocks differ in how hard they push the vine, how they
// stand lime, salt, drought, wet ground and nematodes, and whether they bring ripening on or
// hold it back. Lime is the hard limit: past a stock's tolerance of active lime the vine
// yellows and fails, so the choice starts by striking out stocks the soil rules out.
package rootstock

import (
	"fmt"
	"sort"
	"strings"
)

// Stock is one rootstock. Ratings run 1, poor, to 5, excellent.
type Stock struct {
	Name       string
	Aliases    []string
	Parentage  string
	Vigour     int     // 1 devigorating to 5 very vigorous
	Phylloxera int     // resistance to the root louse
	Nematodes  int     // resistance to root knot nematodes
	Lime       float64 // active lime it stands, percent
	Salt       int     // tolerance of salt
	Drought    int     // tolerance of drought
	Wet        int     // tolerance of wet, heavy ground
	Ripening   string  // advances, neutral or delays
	Notes      string
}

var catalogue = []Stock{
	{Name: "Riparia Gloire", Aliases: []string{"Gloire de Montpellier"}, Parentage: "V. riparia", Vigour: 1, Phylloxera: 5, Nematodes: 2, Lime: 6, Salt: 2, Drought: 1, Wet: 3, Ripening: "advances", Notes: "low vigour, early ripening, for deep fertile soils"},
	{Name: "Rupestris St George", Aliases: []string{"St George", "Du Lot"}, Parentage: "V. rupestris", Vigour: 5, Phylloxera: 4, Nematodes: 2, Lime: 14, Salt: 2, Drought: 4, Wet: 2, Ripening: "delays", Notes: "deep rooted; too vigorous on good soils"},
	{Name: "3309C", Aliases: []string{"3309 Couderc"}, Parentage: "V. riparia x V. rupestris", Vigour: 2, Phylloxera: 5, Nematodes: 2, Lime: 11, Salt: 2, Drought: 2, Wet: 3, Ripening: "advances", Notes: "a moderate stock for cool deep soils"},
	{Name: "101-14 Mgt", Aliases: []string{"101-14", "101-14 Millardet"}, Parentage: "V. riparia x V. rupestris", Vigour: 2, Phylloxera: 5, Nematodes: 3, Lime: 9, Salt: 3, Drought: 2, Wet: 4, Ripening: "advances", Notes: "takes heavy moist soils; brings ripening on"},
	{Name: "Schwarzmann", Parentage: "V. riparia x V. rupestris", Vigour: 3, Phylloxera: 5, Nematodes: 4, Lime: 9, Salt: 3, Drought: 2, Wet: 4, Ripening: "neutral", Notes: "good against dagger nematodes"},
	{Name: "420A", Aliases: []string{"420 A Mgt"}, Parentage: "V. berlandieri x V. riparia", Vigour: 2, Phylloxera: 5, Nematodes: 2, Lime: 20, Salt: 2, Drought: 2, Wet: 2, Ripening: "advances", Notes: "slow to establish; fine wines on lime"},
	{Name: "SO4", Aliases: []string{"Selection Oppenheim 4"}, Parentage: "V. berlandieri x V. riparia", Vigour: 4, Phylloxera: 4, Nematodes: 4, Lime: 17, Salt: 3, Drought: 2, Wet: 4, Ripening: "advances", Notes: "vigorous early; can lack magnesium"},
	{Name: "5BB", Aliases: []string{"Kober 5BB"}, Parentage: "V. berlandieri x V. riparia", Vigour: 4, Phylloxera: 4, Nematodes: 4, Lime: 20, Salt: 3, Drought: 2, Wet: 3, Ripening: "neutral", Notes: "vigorous; heavy crops"},
	{Name: "161-49C", Aliases: []string{"161-49 Couderc"}, Parentage: "V. riparia x V. berlandieri", Vigour: 3, Phylloxera: 4, Nematodes: 2, Lime: 25, Salt: 2, Drought: 2, Wet: 1, Ripening: "advances", Notes: "high lime; dislikes wet spring soils"},
	{Name: "110R", Aliases: []string{"110 Richter"}, Parentage: "V. berlandieri x V. rupestris", Vigour: 4, Phylloxera: 4, Nematodes: 2, Lime: 17, Salt: 3, Drought: 5, Wet: 1, Ripening: "delays", Notes: "the drought stock of the Mediterranean"},
	{Name: "1103P", Aliases: []string{"1103 Paulsen"}, Parentage: "V. berlandieri x V. rupestris", Vigour: 4, Phylloxera: 4, Nematodes: 3, Lime: 17, Salt: 4, Drought: 4, Wet: 3, Ripening: "delays", Notes: "stands drought, salt and some wet"},
	{Name: "140Ru", Aliases: []string{"140 Ruggeri"}, Parentage: "V. berlandieri x V. rupestris", Vigour: 5, Phylloxera: 4, Nematodes: 3, Lime: 20, Salt: 3, Drought: 5, Wet: 1, Ripening: "delays", Notes: "very vigorous on dry calcareous soils"},
	{Name: "41B", Aliases: []string{"41 B Mgt"}, Parentage: "V. vinifera x V. berlandieri", Vigour: 3, Phylloxera: 3, Nematodes: 1, Lime: 40, Salt: 2, Drought: 3, Wet: 2, Ripening: "neutral", Notes: "chalk of Champagne and Cognac"},
	{Name: "Fercal", Parentage: "V. berlandieri x 31 Richter", Vigour: 3, Phylloxera: 4, Nematodes: 2, Lime: 40, Salt: 2, Drought: 3, Wet: 2, Ripening: "neutral", Notes: "the most lime tolerant of the resistant stocks"},
	{Name: "Gravesac", Parentage: "161-49C x 3309C", Vigour: 3, Phylloxera: 5, Nematodes: 2, Lime: 20, Salt: 2, Drought: 2, Wet: 3, Ripening: "advances", Notes: "acid gravels of Bordeaux"},
	{Name: "1616C", Aliases: []string{"1616 Couderc"}, Parentage: "V. solonis x V. riparia", Vigour: 2, Phylloxera: 5, Nematodes: 4, Lime: 11, Salt: 4, Drought: 1, Wet: 5, Ripening: "advances", Notes: "wet saline ground"},
	{Name: "Freedom", Parentage: "1613C x V. champinii", Vigour: 5, Phylloxera: 3, Nematodes: 5, Lime: 10, Salt: 2, Drought: 3, Wet: 2, Ripening: "delays", Notes: "sandy nematode soils of California"},
	{Name: "Ramsey", Aliases: []string{"Salt Creek"}, Parentage: "V. champinii", Vigour: 5, Phylloxera: 3, Nematodes: 5, Lime: 9, Salt: 5, Drought: 4, Wet: 2, Ripening: "delays", Notes: "hot sandy saline sites of Australia"},
	{Name: "own roots", Aliases: []string{"ungrafted", "own rooted"}, Parentage: "V. vinifera", Vigour: 3, Phylloxera: 1, Nematodes: 1, Lime: 40, Salt: 2, Drought: 3, Wet: 2, Ripening: "neutral", Notes: "only where phylloxera has never come or cannot live, as in pure sand"},
}

// All lists every stock in the catalogue, by name.
func All() []Stock {
	out := append([]Stock(nil), catalogue...)
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func key(s string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "", ".", "").Replace(s))
}

// Named finds a stock by its name or an alias.
func Named(name string) (Stock, error) {
	k := key(name)
	for _, s := range catalogue {
		if key(s.Name) == k {
			return s, nil
		}
		for _, a := range s.Aliases {
			if key(a) == k {
				return s, nil
			}
		}
	}
	return Stock{}, fmt.Errorf("no rootstock %q in the catalogue", name)
}

// Site is what a site asks of a rootstock.
type Site struct {
	Phylloxera bool    // the louse is present, or may come
	Nematodes  bool    // root knot nematodes are in the soil
	Lime       float64 // active lime, percent
	Salinity   float64 // soil salinity, dS/m
	Dry        bool    // dry farmed, or water short
	Wet        bool    // heavy ground that lies wet in spring
	Vigour     string  // the vigour the soil wants from a stock: low, moderate or high
}

// Choice is a stock judged against a site.
type Choice struct {
	Stock   Stock
	Score   float64
	Reasons []string
}

// Ruled is a stock the site rules out, and why.
type Ruled struct {
	Stock  Stock
	Reason string
}

// Recommend judges every stock against a site and returns those the site allows, best
// first, and those it rules out.
func Recommend(site Site) ([]Choice, []Ruled, error) {
	want, ok := map[string]int{"low": 2, "moderate": 3, "high": 4, "": 3}[site.Vigour]
	if !ok {
		return nil, nil, fmt.Errorf("vigour %q is not low, moderate or high", site.Vigour)
	}
	if site.Lime < 0 || site.Lime > 60 {
		return nil, nil, fmt.Errorf("active lime of %g%% is outside 0 to 60", site.Lime)
	}
	if site.Salinity < 0 || site.Salinity > 20 {
		return nil, nil, fmt.Errorf("salinity of %g dS/m is outside 0 to 20", site.Salinity)
	}
	var choices []Choice
	var out []Ruled
	for _, s := range All() {
		switch {
		case site.Lime > s.Lime:
			out = append(out, Ruled{s, fmt.Sprintf("stands %g%% active lime, the soil has %g%%", s.Lime, site.Lime)})
			continue
		case site.Phylloxera && s.Phylloxera < 3:
			out = append(out, Ruled{s, "no defence against phylloxera"})
			continue
		case site.Nematodes && s.Nematodes < 2:
			out = append(out, Ruled{s, "no defence against nematodes"})
			continue
		case site.Salinity > 4 && s.Salt < 3:
			out = append(out, Ruled{s, fmt.Sprintf("will not take %g dS/m of salt", site.Salinity)})
			continue
		}
		c := Choice{Stock: s}
		gap := s.Vigour - want
		if gap < 0 {
			gap = -gap
		}
		c.Score = 10 - 2*float64(gap)
		if gap == 0 {
			c.Reasons = append(c.Reasons, "the vigour wanted")
		}
		if site.Phylloxera {
			c.Score += float64(s.Phylloxera)
		}
		if site.Nematodes {
			c.Score += 1.5 * float64(s.Nematodes)
			if s.Nematodes >= 4 {
				c.Reasons = append(c.Reasons, "resists nematodes")
			}
		}
		if site.Dry {
			c.Score += 1.5 * float64(s.Drought)
			if s.Drought >= 4 {
				c.Reasons = append(c.Reasons, "stands drought")
			}
		}
		if site.Wet {
			c.Score += 1.5 * float64(s.Wet)
			if s.Wet >= 4 {
				c.Reasons = append(c.Reasons, "takes wet ground")
			}
		}
		if site.Salinity > 2 {
			c.Score += float64(s.Salt)
			if s.Salt >= 4 {
				c.Reasons = append(c.Reasons, "tolerates salt")
			}
		}
		// lime close to the limit is a risk worth a point
		if s.Lime-site.Lime < 3 {
			c.Score--
			c.Reasons = append(c.Reasons, "near its lime limit")
		}
		choices = append(choices, c)
	}
	sort.SliceStable(choices, func(i, j int) bool { return choices[i].Score > choices[j].Score })
	return choices, out, nil
}
