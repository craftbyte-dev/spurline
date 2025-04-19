// Package disease follows the weather's pressure for the two mildews of the vine, so sprays
// go on when the fungus can spread and not by the calendar.
package disease

import (
	"math"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
)

// Hourly estimates a day's hourly temperatures from its least and greatest: a cosine from
// the least at six in the morning to the greatest at three in the afternoon and back, the
// usual shape of a fair day.
func Hourly(d climate.Day) [24]float64 {
	var out [24]float64
	mean, amp := d.Mean(), (d.Max-d.Min)/2
	for h := 0; h < 24; h++ {
		var phase float64
		switch {
		case h < 6:
			phase = math.Pi * float64(h+9) / 15 // falling from yesterday's peak
		case h <= 15:
			phase = math.Pi + math.Pi*float64(h-6)/9 // rising from the dawn low
		default:
			phase = math.Pi * float64(h-15) / 15 // falling into the night
		}
		out[h] = mean + amp*math.Cos(phase)
	}
	return out
}

// Gubler and Thomas's powdery mildew risk index: each day with six or more hours on end
// between 21 and 30 C adds 20 points; any other day takes 10 off, and a day past 35 C takes
// another 10, for heat kills the spores. The index runs from 0 to 100 and starts only after
// three such days in a row.
const (
	WarmLow, WarmHigh = 21.0, 30.0
	Hot               = 35.0
)

// PowderyDay is one day of the index.
type PowderyDay struct {
	Date  time.Time
	Hours int // the longest run of hours between 21 and 30 C
	Index int
}

// Powdery runs the index over the days.
func Powdery(days []climate.Day) []PowderyDay {
	out := make([]PowderyDay, 0, len(days))
	index, run, started := 0, 0, false
	for _, d := range days {
		hours := longestWarm(Hourly(d))
		good := hours >= 6
		if good {
			run++
		} else {
			run = 0
		}
		if !started && run >= 3 {
			started = true
			index = 60
		} else if started {
			if good {
				index += 20
			} else {
				index -= 10
			}
			if d.Max > Hot {
				index -= 10
			}
			index = max(0, min(100, index))
		}
		out = append(out, PowderyDay{Date: d.Date, Hours: hours, Index: index})
	}
	return out
}

func longestWarm(h [24]float64) int {
	best, run := 0, 0
	for _, t := range h {
		if t >= WarmLow && t <= WarmHigh {
			run++
			best = max(best, run)
		} else {
			run = 0
		}
	}
	return best
}

// Interval is the spray interval the index calls for: stretch the gap when the risk is low,
// close it when high.
func Interval(index int) (days int, risk string) {
	switch {
	case index <= 30:
		return 21, "low"
	case index <= 50:
		return 14, "moderate"
	}
	return 7, "high"
}
