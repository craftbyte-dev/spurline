// Package crop estimates a block's crop before harvest from counts on a sample of vines,
// and says how far the estimate can be trusted.
//
// The estimate is vines times bunches on a vine times a bunch's weight at harvest. Bunches
// are counted after fruit set; the bunch weight is either taken at the lag phase, when the
// berries pause between their two spurts of growth at about half their final weight, and
// doubled, or taken from the block's history. A block's own record of estimates against
// what was picked corrects for the habits of whoever counts.
package crop

import (
	"fmt"
	"math"
)

// Stats are a sample's mean and spread.
type Stats struct {
	N    int
	Mean float64
	SD   float64
}

// CV is the sample's coefficient of variation, its spread over its mean.
func (s Stats) CV() float64 {
	if s.Mean == 0 {
		return 0
	}
	return s.SD / s.Mean
}

// Margin is the half width of the 95 percent interval about the mean, as a share of it.
func (s Stats) Margin() float64 {
	if s.N < 2 || s.Mean == 0 {
		return math.Inf(1)
	}
	return T95(s.N-1) * s.CV() / math.Sqrt(float64(s.N))
}

// Describe works out a sample's mean and standard deviation.
func Describe(xs []float64) (Stats, error) {
	if len(xs) == 0 {
		return Stats{}, fmt.Errorf("no counts")
	}
	var sum float64
	for _, x := range xs {
		if x < 0 || math.IsNaN(x) || math.IsInf(x, 0) {
			return Stats{}, fmt.Errorf("a count of %g", x)
		}
		sum += x
	}
	s := Stats{N: len(xs), Mean: sum / float64(len(xs))}
	if len(xs) > 1 {
		var ss float64
		for _, x := range xs {
			ss += (x - s.Mean) * (x - s.Mean)
		}
		s.SD = math.Sqrt(ss / float64(len(xs)-1))
	}
	return s, nil
}

// t95 holds Student's two sided 95 percent points for 1 to 30 degrees of freedom.
var t95 = []float64{12.706, 4.303, 3.182, 2.776, 2.571, 2.447, 2.365, 2.306, 2.262, 2.228,
	2.201, 2.179, 2.160, 2.145, 2.131, 2.120, 2.110, 2.101, 2.093, 2.086,
	2.080, 2.074, 2.069, 2.064, 2.060, 2.056, 2.052, 2.048, 2.045, 2.042}

// T95 is Student's two sided 95 percent point for the degrees of freedom: from the table to
// 30, then by the series in one over the degrees that tends to the normal's 1.96.
func T95(df int) float64 {
	switch {
	case df < 1:
		return math.Inf(1)
	case df <= len(t95):
		return t95[df-1]
	}
	v := float64(df)
	z := 1.959964
	return z + (z*z*z+z)/(4*v) + (5*math.Pow(z, 5)+16*z*z*z+3*z)/(96*v*v)
}

// LagShare is the share of its harvest weight a bunch has at the lag phase.
const LagShare = 0.5

// Inputs are what an estimate is built from.
type Inputs struct {
	Vines      int     // vines in the block
	Missing    float64 // the share of vine positions empty or dead
	Bunches    Stats   // bunches counted on each sample vine
	Bunch      float64 // a bunch's weight at harvest, kg
	Correction float64 // the block's past ratio of picked to estimated; 1 if none
	Area       float64 // the block's planted area, m2, for a yield per hectare
}

// Estimate is a crop estimate with its range.
type Estimate struct {
	Crop     float64 // kg
	PerVine  float64 // kg
	Yield    float64 // t/ha, where the area is known
	Low      float64 // the 95 percent range from the bunch count alone, kg
	High     float64
	Bearing  float64 // vines carrying crop
	Margin   float64 // the range's half width as a share
	Adjusted bool    // a correction from the record was applied
}

// Make builds a crop estimate.
func Make(in Inputs) (Estimate, error) {
	switch {
	case in.Vines <= 0:
		return Estimate{}, fmt.Errorf("a block of %d vines", in.Vines)
	case in.Missing < 0 || in.Missing >= 1:
		return Estimate{}, fmt.Errorf("a missing share of %g is outside 0 to 1", in.Missing)
	case in.Bunches.N == 0:
		return Estimate{}, fmt.Errorf("no bunch counts")
	case in.Bunch <= 0 || in.Bunch > 2:
		return Estimate{}, fmt.Errorf("a bunch of %g kg is outside 0 to 2", in.Bunch)
	case in.Correction < 0.3 || in.Correction > 3:
		return Estimate{}, fmt.Errorf("a correction of %g is outside 0.3 to 3", in.Correction)
	}
	e := Estimate{Bearing: float64(in.Vines) * (1 - in.Missing), Adjusted: in.Correction != 1}
	e.PerVine = in.Bunches.Mean * in.Bunch * in.Correction
	e.Crop = e.Bearing * e.PerVine
	e.Margin = in.Bunches.Margin()
	if math.IsInf(e.Margin, 1) {
		e.Low, e.High = 0, math.Inf(1)
	} else {
		e.Low, e.High = e.Crop*math.Max(0, 1-e.Margin), e.Crop*(1+e.Margin)
	}
	if in.Area > 0 {
		e.Yield = e.Crop / 1000 / (in.Area / 1e4)
	}
	return e, nil
}

// FromLag is the harvest weight of a bunch weighed at the lag phase.
func FromLag(lagWeight float64) float64 { return lagWeight / LagShare }

// Correction is the ratio of picked to estimated over a block's past seasons, the mean of
// each season's ratio.
func Correction(estimated, picked []float64) (float64, error) {
	if len(estimated) == 0 || len(estimated) != len(picked) {
		return 0, fmt.Errorf("give as many picked crops as estimates, and at least one")
	}
	sum := 0.0
	for i := range estimated {
		if estimated[i] <= 0 || picked[i] < 0 {
			return 0, fmt.Errorf("season %d: an estimate of %g and a crop of %g", i+1, estimated[i], picked[i])
		}
		sum += picked[i] / estimated[i]
	}
	return sum / float64(len(estimated)), nil
}
