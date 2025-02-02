package climate

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Method is how a day's heat above a base is counted.
type Method int

const (
	// Average takes the day's mean less the base, the way Winkler counted.
	Average Method = iota
	// Sine fits a sine wave through the day's least and greatest and counts the area above
	// the base and below the cutoff, which credits cool days whose afternoons pass the base.
	Sine
)

// MethodNamed finds a method by name.
func MethodNamed(name string) (Method, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "average", "mean", "simple":
		return Average, nil
	case "sine", "single sine":
		return Sine, nil
	}
	return 0, fmt.Errorf("no degree day method %q; use average or sine", name)
}

func (m Method) String() string {
	if m == Sine {
		return "sine"
	}
	return "average"
}

// DegreeDays is the heat a day gives above base, with the day's temperatures cut off at
// cutoff; a cutoff of zero or less means none.
func DegreeDays(d Day, base, cutoff float64, m Method) float64 {
	lo, hi := d.Min, d.Max
	if cutoff > base {
		hi = math.Min(hi, cutoff)
		lo = math.Min(lo, cutoff)
	}
	if m == Average {
		return math.Max(0, (lo+hi)/2-base)
	}
	return sine(d.Min, d.Max, base, cutoff)
}

// sine is the single sine degree days with a horizontal cutoff: the area under a sine from
// min to max over one day, above base and clipped at cutoff.
func sine(lo, hi, base, cutoff float64) float64 {
	if hi <= base {
		return 0
	}
	area := above(lo, hi, base)
	if cutoff > base && hi > cutoff {
		area -= above(lo, hi, cutoff)
	}
	return math.Max(0, area)
}

// above is the area of the day's sine above a threshold, in degree days.
func above(lo, hi, t float64) float64 {
	mean := (lo + hi) / 2
	amp := (hi - lo) / 2
	if t <= lo {
		return mean - t
	}
	if t >= hi || amp == 0 {
		return 0
	}
	theta := math.Asin((t - mean) / amp)
	return ((mean-t)*(math.Pi/2-theta) + amp*math.Cos(theta)) / math.Pi
}

// Hemisphere is which side of the equator a vineyard is on, which sets its seasons.
type Hemisphere int

const (
	North Hemisphere = iota
	South
)

// HemisphereOf is the hemisphere of a latitude in degrees, south negative.
func HemisphereOf(latitude float64) Hemisphere {
	if latitude < 0 {
		return South
	}
	return North
}

// Season is the growing season for degree days that ends in the given year: April to
// October in the north, October to April in the south, which starts the year before.
func Season(h Hemisphere, year int) (time.Time, time.Time) {
	if h == South {
		return time.Date(year-1, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(year, 4, 30, 0, 0, 0, 0, time.UTC)
	}
	return time.Date(year, 4, 1, 0, 0, 0, 0, time.UTC), time.Date(year, 10, 31, 0, 0, 0, 0, time.UTC)
}

// Sum is degree days summed over a span.
type Sum struct {
	From, To time.Time
	Total    float64
	Days     int // days counted
	Missing  int // days of the span the record lacks
}

// Complete is the share of the span the record covered.
func (s Sum) Complete() float64 {
	n := s.Days + s.Missing
	if n == 0 {
		return 0
	}
	return float64(s.Days) / float64(n)
}

// Estimated is the total scaled up for missing days, which is fair when only a few are
// missing and spread through the season.
func (s Sum) Estimated() float64 {
	if s.Days == 0 {
		return 0
	}
	return s.Total * float64(s.Days+s.Missing) / float64(s.Days)
}

// SumBetween sums a record's degree days from one date to another.
func (r Record) SumBetween(from, to time.Time, base, cutoff float64, m Method) Sum {
	s := Sum{From: from, To: to}
	have := map[time.Time]bool{}
	for _, d := range r.Between(from, to) {
		s.Total += DegreeDays(d, base, cutoff, m)
		s.Days++
		have[d.Date] = true
	}
	for t := from; !t.After(to); t = t.AddDate(0, 0, 1) {
		if !have[t] {
			s.Missing++
		}
	}
	return s
}

// Region is one of the Winkler regions, by heat over the season above 10 C.
type Region struct {
	Name     string
	From, To float64 // C days
	Suits    string
}

// Regions are Winkler's five, with the coolest split as Jones and others did.
var Regions = []Region{
	{"too cool", 0, 850, "only the earliest hybrids, and not every year"},
	{"Ia", 850, 1111, "early whites: Muller-Thurgau, pinot gris, sparkling base"},
	{"Ib", 1111, 1389, "pinot noir, chardonnay, riesling, gewurztraminer"},
	{"II", 1389, 1667, "merlot, cabernet franc, syrah in good years"},
	{"III", 1667, 1944, "cabernet sauvignon, syrah, sangiovese, zinfandel"},
	{"IV", 1944, 2222, "grenache, mourvedre, tempranillo; table wines in quantity"},
	{"V", 2222, math.Inf(1), "fortified and bulk wines, table and drying grapes"},
}

// RegionOf is the Winkler region of a season's degree days above 10 C.
func RegionOf(gdd float64) Region {
	for _, r := range Regions {
		if gdd < r.To {
			return r
		}
	}
	return Regions[len(Regions)-1]
}
