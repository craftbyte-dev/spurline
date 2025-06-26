// Package labour works out the work a vineyard takes through its year: the hours a hectare
// for each task, which hang on the training system and on which tasks a machine does, and
// the crew the busiest month calls for.
package labour

import (
	"fmt"
	"sort"
)

// Task is one job of the vineyard year.
type Task struct {
	Name    string
	Hours   float64            // a hectare by hand on a vertically positioned cane pruned trellis
	Machine float64            // a hectare when a machine does it; 0 for jobs no machine does
	Months  []int              // the months it falls in, in the north
	System  map[string]float64 // its hours scaled for other training systems
	Cane    bool               // only cane pruned systems do it
}

// Tasks are the year's work. Hours follow surveys of cool climate vineyards; a grower's own
// records are better where they are kept.
var Tasks = []Task{
	{Name: "pruning", Hours: 110, Machine: 35, Months: []int{1, 2, 3},
		System: map[string]float64{"Cordon": 0.7, "High wire": 0.3, "Bush": 0.6, "GDC": 1.1, "Lyre": 1.3, "Scott Henry": 1.2, "Smart-Dyson": 1.0, "Pergola": 1.6}},
	{Name: "tying down", Hours: 45, Months: []int{3, 4}, Cane: true,
		System: map[string]float64{"Scott Henry": 1.4, "Pergola": 1.5}},
	{Name: "shoot thinning", Hours: 30, Months: []int{5},
		System: map[string]float64{"High wire": 0, "Bush": 0.7, "Lyre": 1.4, "GDC": 1.2}},
	{Name: "shoot positioning", Hours: 35, Machine: 6, Months: []int{6, 7},
		System: map[string]float64{"High wire": 0, "Bush": 0, "GDC": 1.2, "Lyre": 1.4, "Scott Henry": 1.3, "Smart-Dyson": 1.2, "Pergola": 1.5}},
	{Name: "leaf plucking", Hours: 25, Machine: 2, Months: []int{7},
		System: map[string]float64{"High wire": 0.5, "Bush": 0.8, "Lyre": 1.4, "Pergola": 0.5}},
	{Name: "crop thinning", Hours: 20, Months: []int{8}},
	{Name: "harvest", Hours: 150, Machine: 3, Months: []int{9, 10},
		System: map[string]float64{"Bush": 1.3, "Pergola": 0.8, "GDC": 0.9}},
	{Name: "spraying", Hours: 1.5, Months: []int{5, 6, 7, 8}},
	{Name: "mowing", Hours: 1.2, Months: []int{4, 5, 6, 7, 8, 9}},
	{Name: "trellis repairs", Hours: 12, Months: []int{2, 11},
		System: map[string]float64{"Bush": 0, "High wire": 0.6}},
}

// Plan is how the work is done.
type Plan struct {
	System       string          // the training system
	Machine      map[string]bool // tasks a machine does
	Skip         map[string]bool // tasks not done at all
	Sprays       int             // spray passes a year
	Mowings      int             // mowing passes a year
	South        bool            // months run six later south of the equator
	HoursPerDay  float64         // a worker's day
	DaysPerMonth float64         // working days in a month
}

// Line is one task's work.
type Line struct {
	Task      string
	Hours     float64 // a hectare in the year
	ByMachine bool
	Months    []int
}

// Year is a year's work for a hectare and for an area.
type Year struct {
	Lines   []Line
	PerHa   float64
	ByMonth [13]float64 // hours a hectare in each month, from 1
	Peak    int         // the busiest month
}

// Work works out a year's work for a hectare under a plan.
func Work(p Plan) (Year, error) {
	if p.Sprays < 0 || p.Sprays > 30 || p.Mowings < 0 || p.Mowings > 30 {
		return Year{}, fmt.Errorf("%d sprays and %d mowings a year", p.Sprays, p.Mowings)
	}
	cane := p.System == "VSP" || p.System == "Scott Henry" || p.System == "Pergola"
	var y Year
	for _, t := range Tasks {
		if p.Skip[t.Name] || (t.Cane && !cane) {
			continue
		}
		scale := 1.0
		if s, ok := t.System[p.System]; ok {
			scale = s
		}
		h := t.Hours
		machine := p.Machine[t.Name] && t.Machine > 0
		if machine {
			h = t.Machine
		}
		// spraying and mowing are given for each pass
		switch t.Name {
		case "spraying":
			h *= float64(p.Sprays)
		case "mowing":
			h *= float64(p.Mowings)
		}
		h *= scale
		if h == 0 {
			continue
		}
		months := append([]int(nil), t.Months...)
		if p.South {
			for i, m := range months {
				months[i] = (m+5)%12 + 1
			}
		}
		y.Lines = append(y.Lines, Line{Task: t.Name, Hours: h, ByMachine: machine, Months: months})
		y.PerHa += h
		for _, m := range months {
			y.ByMonth[m] += h / float64(len(months))
		}
	}
	for m := 1; m <= 12; m++ {
		if y.ByMonth[m] > y.ByMonth[y.Peak] {
			y.Peak = m
		}
	}
	return y, nil
}

// Crew is the workers the busiest month takes for an area, ha.
func (y Year) Crew(area float64, p Plan) int {
	if y.Peak == 0 || p.HoursPerDay <= 0 || p.DaysPerMonth <= 0 {
		return 0
	}
	hours := y.ByMonth[y.Peak] * area
	n := hours / (p.HoursPerDay * p.DaysPerMonth)
	return int(n + 0.999)
}

// Machinable lists the tasks a machine can do.
func Machinable() []string {
	var out []string
	for _, t := range Tasks {
		if t.Machine > 0 {
			out = append(out, t.Name)
		}
	}
	sort.Strings(out)
	return out
}
