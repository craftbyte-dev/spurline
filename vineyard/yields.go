package vineyard

import (
	"math"
	"sort"
)

// Season is a block's crop in one year.
type Season struct {
	Year     int
	Picked   float64 // tonnes
	Yield    float64 // t/ha
	Estimate float64 // the last estimate before the first pick, tonnes; 0 if none
	Brix     float64 // the picks' Brix, weighed by their tonnes; NaN if none was read
	Picks    int
}

// Accuracy is the crop picked over the crop estimated, or NaN with no estimate.
func (s Season) Accuracy() float64 {
	if s.Estimate == 0 {
		return math.NaN()
	}
	return s.Picked / s.Estimate
}

// Seasons gathers a block's harvests and estimates by year, earliest first.
func (b Block) Seasons() []Season {
	by := map[int]*Season{}
	first := map[int]Date{}
	brixWeight := map[int]float64{}
	for _, h := range b.Harvests {
		y := h.Date.Year()
		s, ok := by[y]
		if !ok {
			s = &Season{Year: y}
			by[y] = s
		}
		s.Picked += h.Tonnes
		s.Picks++
		if h.Brix > 0 {
			s.Brix += h.Brix * h.Tonnes
			brixWeight[y] += h.Tonnes
		}
		if f, ok := first[y]; !ok || h.Date.Before(f.Time) {
			first[y] = h.Date
		}
	}
	for _, e := range b.Estimates {
		s, ok := by[e.Date.Year()]
		if !ok || e.Date.After(first[e.Date.Year()].Time) {
			continue
		}
		// the latest estimate made before picking began
		s.Estimate = e.Tonnes
	}
	out := make([]Season, 0, len(by))
	for y, s := range by {
		s.Yield = s.Picked / b.Area
		if w := brixWeight[y]; w > 0 {
			s.Brix /= w
		} else {
			s.Brix = math.NaN()
		}
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Year < out[j].Year })
	return out
}

// Correction is the mean of a block's past seasons' accuracy, the factor to apply to the
// next estimate; 1 when no season had an estimate.
func (b Block) Correction() float64 {
	sum, n := 0.0, 0
	for _, s := range b.Seasons() {
		if a := s.Accuracy(); !math.IsNaN(a) {
			sum += a
			n++
		}
	}
	if n == 0 {
		return 1
	}
	return sum / float64(n)
}
