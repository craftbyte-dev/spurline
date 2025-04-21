package disease

import (
	"math"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
)

// Downy mildew's primary infection follows the 10-10-24 rule: shoots at least 10 cm long,
// at least 10 mm of rain over a day or two, and air at 10 C or more through it. The
// infection then incubates in the leaf for days that shorten with warmth, as Goidanich
// tabled them, and shows as oil spots when it is done; that is the day to look, and the
// day by which a spray should have gone on.

// IncubationDays is the days an infection takes to show at a steady mean temperature: a
// fit to Goidanich's table, from 18 days at 10 C to four or five in summer heat. Below 8 C
// it makes no progress.
func IncubationDays(mean float64) float64 {
	if mean < 8 {
		return math.Inf(1)
	}
	return 4 + 14*math.Exp(-(mean-10)/4.5)
}

// Infection is one primary infection.
type Infection struct {
	Date    time.Time // the wet day
	Rain    float64   // mm over the day and the one before
	Mean    float64   // C on the day
	Spots   time.Time // when oil spots should show; zero if the record ends first
	Showing bool      // the incubation finished within the record
}

// Downy finds the primary infections in the days from the date the shoots reached 10 cm.
func Downy(days []climate.Day, shoots time.Time) []Infection {
	var out []Infection
	var lastWet time.Time
	for i, d := range days {
		if d.Date.Before(shoots) {
			continue
		}
		rain := rainOf(d)
		if i > 0 && d.Date.Sub(days[i-1].Date) <= 24*time.Hour {
			rain += rainOf(days[i-1])
		}
		if rain < 10 || d.Mean() < 10 || rainOf(d) == 0 {
			continue
		}
		// a run of wet days is one infection, dated by its first
		wetRun := !lastWet.IsZero() && d.Date.Sub(lastWet) <= 24*time.Hour
		lastWet = d.Date
		if wetRun {
			continue
		}
		inf := Infection{Date: d.Date, Rain: rain, Mean: d.Mean()}
		progress := 0.0
		for _, later := range days[i:] {
			progress += 1 / IncubationDays(later.Mean())
			if progress >= 1 {
				inf.Spots, inf.Showing = later.Date, true
				break
			}
		}
		out = append(out, inf)
	}
	return out
}

func rainOf(d climate.Day) float64 {
	if math.IsNaN(d.Rain) {
		return 0
	}
	return d.Rain
}
