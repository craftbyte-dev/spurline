// Package phenology foretells when a variety will reach each stage of its year from the
// heat a season has given it.
//
// Flowering, veraison and ripeness follow the Grapevine Flowering Veraison model: daily
// mean temperatures above 0 C summed from the first of March, or of September in the
// south, until the variety's sum for the stage is reached. Budburst comes earlier and
// answers to warmth above 5 C from the turn of the year. A stage the record has not yet
// reached is projected at the pace of its last fortnight, and marked as projected.
package phenology

import (
	"fmt"
	"math"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/variety"
)

// BudburstSums are the heat above 5 C from the first of January, or of July in the south,
// that brings each budburst class out.
var BudburstSums = map[string]float64{"early": 110, "mid": 140, "late": 170}

// Stage is one stage of the vine's year and when it falls.
type Stage struct {
	Name      string
	Sum       float64 // the heat it takes
	Date      time.Time
	Projected bool // not yet reached in the record, so projected
	Reached   bool // a date was found or projected
}

// Forecast is a variety's year in one season.
type Forecast struct {
	Variety variety.Variety
	Year    int
	Stages  []Stage
	Heat    float64   // heat above 0 C summed to the record's last day
	Last    time.Time // the record's last day
	Pace    float64   // heat a day over the last fortnight, for projections
}

// Starts are the days each sum is counted from in a season ending in the given year.
func Starts(h climate.Hemisphere, year int) (budburst, gfv time.Time) {
	if h == climate.South {
		return time.Date(year-1, 7, 1, 0, 0, 0, 0, time.UTC), time.Date(year-1, 9, 1, 0, 0, 0, 0, time.UTC)
	}
	return time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(year, 3, 1, 0, 0, 0, 0, time.UTC)
}

// Predict works out when a variety reaches each stage in the season ending in the given year.
func Predict(r climate.Record, v variety.Variety, year int, latitude float64) (Forecast, error) {
	h := climate.HemisphereOf(latitude)
	bStart, gStart := Starts(h, year)
	f := Forecast{Variety: v, Year: year}
	bb, ok := BudburstSums[v.Budburst]
	if !ok {
		return Forecast{}, fmt.Errorf("%s has no budburst class", v.Name)
	}
	f.Stages = []Stage{
		{Name: "budburst", Sum: bb},
		{Name: "flowering", Sum: v.Flowering},
		{Name: "veraison", Sum: v.Veraison},
		{Name: "ripe", Sum: v.Ripe},
	}
	var days []climate.Day
	for _, d := range r.Days {
		if !d.Date.Before(bStart) && d.Date.Before(bStart.AddDate(1, 0, 0)) {
			days = append(days, d)
		}
	}
	if len(days) == 0 || !days[0].Date.Before(gStart) && !days[0].Date.Equal(gStart) {
		return Forecast{}, fmt.Errorf("the record must start by %s to follow the %d season", gStart.Format("2006-01-02"), year)
	}
	var b5, g0 float64
	for _, d := range days {
		b5 += math.Max(0, d.Mean()-5)
		if !d.Date.Before(gStart) {
			g0 += math.Max(0, d.Mean())
		}
		for i := range f.Stages {
			s := &f.Stages[i]
			if s.Reached {
				continue
			}
			if (i == 0 && b5 >= s.Sum) || (i > 0 && g0 >= s.Sum) {
				s.Date, s.Reached = d.Date, true
			}
		}
	}
	f.Heat = g0
	f.Last = days[len(days)-1].Date
	n := len(days)
	if n > 14 {
		n = 14
	}
	for _, d := range days[len(days)-n:] {
		f.Pace += math.Max(0, d.Mean())
	}
	f.Pace /= float64(n)
	for i := range f.Stages {
		s := &f.Stages[i]
		if s.Reached || i == 0 || f.Pace < 1 {
			continue
		}
		need := s.Sum - g0
		s.Date = f.Last.AddDate(0, 0, int(math.Ceil(need/f.Pace)))
		s.Reached, s.Projected = true, true
	}
	return f, nil
}

// Stage finds a stage of the forecast by name.
func (f Forecast) Stage(name string) (Stage, bool) {
	for _, s := range f.Stages {
		if s.Name == name {
			return s, true
		}
	}
	return Stage{}, false
}

// Interval is the days between two stages, when both have dates.
func (f Forecast) Interval(from, to string) (int, bool) {
	a, ok1 := f.Stage(from)
	b, ok2 := f.Stage(to)
	if !ok1 || !ok2 || !a.Reached || !b.Reached {
		return 0, false
	}
	return int(b.Date.Sub(a.Date).Hours() / 24), true
}
