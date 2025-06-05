// Package harvest plans a pick: the crew or machine it takes, the days, the bins and the
// truckloads to the winery, within what the winery can take in a day.
package harvest

import (
	"fmt"
	"math"
)

// Crew is a picking crew by hand.
type Crew struct {
	Pickers int
	Rate    float64 // kg each picker cuts an hour
	Hours   float64 // picking hours a day
}

// Machine is a harvester.
type Machine struct {
	Rate  float64 // tonnes an hour in the rows
	Hours float64 // hours a day, the cool of the night for whites
}

// Bins are the bins the fruit goes into and the trucks that carry them.
type Bins struct {
	Size       float64 // kg a bin holds
	Turnaround float64 // days a bin is gone, filled to tipped and back
	PerTruck   int     // bins on a truck
}

// Plan is a pick worked out.
type Plan struct {
	Tonnes    float64
	PerDay    float64 // tonnes picked a day
	Days      float64
	Limited   bool // the winery's intake held the pace down
	Bins      int  // bins in use at once
	Loads     int  // truckloads to the winery in all
	LoadsADay float64
}

// PickBy works out a pick of a crop, tonnes, at a pace in tonnes a day, held to the winery's
// intake if that is less; zero intake means no limit.
func PickBy(tonnes, pace, intake float64, b Bins) (Plan, error) {
	switch {
	case tonnes <= 0 || tonnes > 1e5:
		return Plan{}, fmt.Errorf("a crop of %g t is outside 0 to 100000", tonnes)
	case pace <= 0:
		return Plan{}, fmt.Errorf("a pace of %g t a day picks nothing", pace)
	case intake < 0:
		return Plan{}, fmt.Errorf("an intake of %g t a day", intake)
	case b.Size <= 0 || b.Size > 2000 || b.PerTruck < 1 || b.Turnaround <= 0:
		return Plan{}, fmt.Errorf("bins of %g kg, %d to a truck, back in %g days", b.Size, b.PerTruck, b.Turnaround)
	}
	p := Plan{Tonnes: tonnes, PerDay: pace}
	if intake > 0 && intake < pace {
		p.PerDay, p.Limited = intake, true
	}
	p.Days = tonnes / p.PerDay
	daily := p.PerDay * 1000 / b.Size
	p.Bins = int(math.Ceil(daily * math.Min(b.Turnaround, math.Ceil(p.Days))))
	total := int(math.Ceil(tonnes * 1000 / b.Size))
	p.Loads = int(math.Ceil(float64(total) / float64(b.PerTruck)))
	p.LoadsADay = daily / float64(b.PerTruck)
	return p, nil
}

// Pace is the tonnes a crew picks in a day.
func (c Crew) Pace() (float64, error) {
	if c.Pickers < 1 || c.Rate <= 0 || c.Rate > 400 || c.Hours <= 0 || c.Hours > 14 {
		return 0, fmt.Errorf("%d pickers at %g kg an hour for %g hours", c.Pickers, c.Rate, c.Hours)
	}
	return float64(c.Pickers) * c.Rate * c.Hours / 1000, nil
}

// Pace is the tonnes a machine picks in a day.
func (m Machine) Pace() (float64, error) {
	if m.Rate <= 0 || m.Rate > 40 || m.Hours <= 0 || m.Hours > 20 {
		return 0, fmt.Errorf("a harvester at %g t an hour for %g hours", m.Rate, m.Hours)
	}
	return m.Rate * m.Hours, nil
}

// PickersFor is the pickers it takes to pick a crop in so many days.
func PickersFor(tonnes, days, rate, hours float64) (int, error) {
	if tonnes <= 0 || days <= 0 || rate <= 0 || hours <= 0 {
		return 0, fmt.Errorf("a crop of %g t in %g days at %g kg an hour for %g hours", tonnes, days, rate, hours)
	}
	return int(math.Ceil(tonnes * 1000 / (days * rate * hours))), nil
}
