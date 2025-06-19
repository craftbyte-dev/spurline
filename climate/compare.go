package climate

import (
	"fmt"
	"math"
	"time"
)

// Change is one figure in two seasons.
type Change struct {
	Name     string
	Before   float64
	After    float64
	Decimals int
}

// Delta is the change from the earlier season to the later.
func (c Change) Delta() float64 { return c.After - c.Before }

// Comparison is two seasons set side by side.
type Comparison struct {
	Before, After Indices
	Changes       []Change
	Months        []MonthChange
	Lag           int // days the later season ran behind the earlier to the same heat, ahead if negative
}

// MonthChange is a month's degree days in two seasons.
type MonthChange struct {
	Month         time.Month
	Before, After float64
}

// Compare sets two seasons' indices side by side, each from its own record, with the month
// by month heat and how far the later season ran behind or ahead.
func Compare(a, b Record, yearA, yearB int, latitude float64, m Method) (Comparison, error) {
	ia, err := a.SeasonIndices(yearA, latitude, m)
	if err != nil {
		return Comparison{}, fmt.Errorf("the earlier season: %w", err)
	}
	ib, err := b.SeasonIndices(yearB, latitude, m)
	if err != nil {
		return Comparison{}, fmt.Errorf("the later season: %w", err)
	}
	c := Comparison{Before: ia, After: ib}
	c.Changes = []Change{
		{"degree days", ia.GDD, ib.GDD, 0},
		{"Huglin index", ia.Huglin, ib.Huglin, 0},
		{"BEDD", ia.BEDD, ib.BEDD, 0},
		{"cool night index", ia.CoolNight, ib.CoolNight, 1},
		{"season mean", ia.GST, ib.GST, 1},
		{"frost days", float64(ia.Frosts), float64(ib.Frosts), 0},
		{"days above 35 C", float64(ia.Hot), float64(ib.Hot), 0},
		{"rain", ia.Rain, ib.Rain, 0},
	}
	h := HemisphereOf(latitude)
	fa, _ := Season(h, yearA)
	fb, _ := Season(h, yearB)
	for i := 0; i < 7; i++ {
		ma, mb := fa.AddDate(0, i, 0), fb.AddDate(0, i, 0)
		sa := a.SumBetween(ma, ma.AddDate(0, 1, -1), 10, 0, m)
		sb := b.SumBetween(mb, mb.AddDate(0, 1, -1), 10, 0, m)
		c.Months = append(c.Months, MonthChange{ma.Month(), sa.Total, sb.Total})
	}
	// the lag: the days into each season at which it had gathered half the earlier one's heat
	half := ia.GDD / 2
	da, okA := dayReaching(a, fa, half, m)
	db, okB := dayReaching(b, fb, half, m)
	if okA && okB {
		c.Lag = db - da
	}
	return c, nil
}

// dayReaching is how many days after the start a record's degree days reach a sum.
func dayReaching(r Record, start time.Time, sum float64, m Method) (int, bool) {
	total := 0.0
	for _, d := range r.Days {
		if d.Date.Before(start) {
			continue
		}
		total += DegreeDays(d, 10, 0, m)
		if total >= sum {
			return int(math.Round(d.Date.Sub(start).Hours() / 24)), true
		}
	}
	return 0, false
}
