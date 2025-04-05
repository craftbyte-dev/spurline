package water

import (
	"fmt"
	"math"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
)

// Soil is the root zone as a store of water.
type Soil struct {
	Available float64 // water the soil holds between field capacity and wilting, mm a metre
	Roots     float64 // the depth roots draw from, m
	Readily   float64 // the share of the store vines draw on without stress; about 0.45
	Start     float64 // the share of the store already used on the first day
}

// Store is the water the root zone holds between full and wilting, mm.
func (s Soil) Store() float64 { return s.Available * s.Roots }

// Policy is when to irrigate and how much.
type Policy struct {
	Trigger float64 // irrigate when this share of the store has been used
	Refill  float64 // back to this share used; 0 refills to full
	Max     float64 // the most one irrigation gives, mm; 0 for no limit
}

// Day is one day of a balance.
type Day struct {
	Date      time.Time
	ET0, Kc   float64
	Use       float64 // what the vines used, mm, less under stress
	Rain      float64 // rain the roots could use, mm
	Irrigated float64 // mm
	Drained   float64 // past the roots, mm
	Depletion float64 // the store used at the end of the day, mm
	Stress    float64 // 1 unstressed, falling to 0 at wilting
}

// Balance is a run of days.
type Balance struct {
	Days                     []Day
	Irrigated, Drained, Rain float64
	Events, StressDays       int
	Store                    float64
	Readily                  float64 // the readily available water, mm
	Lowest                   float64 // the least stress factor reached
}

// Run steps the root zone through the days: rain and irrigation fill the store, the vines
// draw it down at their coefficient's share of the reference evapotranspiration, and past
// the readily available water they close their stomata and draw less. Water beyond full
// drains away below the roots.
func Run(days []climate.Day, latitude, elevation float64, kc func(climate.Day) float64, soil Soil, p Policy) (Balance, error) {
	switch {
	case len(days) == 0:
		return Balance{}, fmt.Errorf("no days to run")
	case soil.Available <= 0 || soil.Available > 400:
		return Balance{}, fmt.Errorf("a soil holding %g mm a metre is outside 0 to 400", soil.Available)
	case soil.Roots <= 0 || soil.Roots > 6:
		return Balance{}, fmt.Errorf("roots %g m deep is outside 0 to 6", soil.Roots)
	case soil.Readily <= 0 || soil.Readily >= 1:
		return Balance{}, fmt.Errorf("a readily available share of %g is outside 0 to 1", soil.Readily)
	case soil.Start < 0 || soil.Start > 1:
		return Balance{}, fmt.Errorf("a starting depletion of %g is outside 0 to 1", soil.Start)
	case p.Trigger < 0 || p.Trigger > 1 || p.Refill < 0:
		return Balance{}, fmt.Errorf("a trigger of %g and a refill of %g must lie between 0 and 1", p.Trigger, p.Refill)
	case p.Trigger > 0 && p.Refill >= p.Trigger:
		return Balance{}, fmt.Errorf("irrigate at %g of the store used, back to %g: the refill must be below the trigger", p.Trigger, p.Refill)
	case p.Max < 0:
		return Balance{}, fmt.Errorf("a largest irrigation of %g mm", p.Max)
	}
	store := soil.Store()
	raw := soil.Readily * store
	b := Balance{Store: store, Readily: raw, Lowest: 1}
	dep := soil.Start * store
	for _, d := range days {
		et0, _ := ET0(d, latitude, elevation)
		k := kc(d)
		day := Day{Date: d.Date, ET0: et0, Kc: k, Rain: effectiveRain(d.Rain)}
		// irrigate in the morning if the store has fallen to the trigger
		if p.Trigger > 0 && dep >= p.Trigger*store {
			give := dep - p.Refill*store
			if p.Max > 0 {
				give = math.Min(give, p.Max)
			}
			day.Irrigated = give
			dep -= give
			b.Events++
		}
		dep -= day.Rain
		if dep < 0 {
			day.Drained = -dep
			dep = 0
		}
		ks := 1.0
		if dep > raw {
			ks = math.Max(0, (store-dep)/(store-raw))
		}
		day.Stress = ks
		day.Use = ks * k * et0
		dep = math.Min(store, dep+day.Use)
		day.Depletion = dep
		if ks < 1 {
			b.StressDays++
		}
		b.Lowest = math.Min(b.Lowest, ks)
		b.Irrigated += day.Irrigated
		b.Drained += day.Drained
		b.Rain += day.Rain
		b.Days = append(b.Days, day)
	}
	return b, nil
}

// effectiveRain is the rain past the first few millimetres that reaches the roots.
func effectiveRain(mm float64) float64 {
	if math.IsNaN(mm) {
		return 0
	}
	return math.Max(0, mm-2) * 0.8
}

// Effective is the share of a day's rain that reaches the roots, mm.
func Effective(mm float64) float64 { return effectiveRain(mm) }

// Textures are the water each soil texture holds between field capacity and wilting, mm
// for each metre of soil.
var Textures = map[string]float64{
	"sand": 70, "loamy sand": 100, "sandy loam": 130, "loam": 170, "silt loam": 200,
	"clay loam": 180, "silty clay": 170, "clay": 160,
}
