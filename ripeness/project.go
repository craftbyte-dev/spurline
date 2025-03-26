package ripeness

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Trend is a straight line fitted through a run of samples: where a figure stood at the
// last sample and how fast it moved each day.
type Trend struct {
	Last    time.Time
	At      float64 // the fitted value at the last sample
	PerDay  float64
	Samples int
}

// Fit fits a line by least squares through the last n samples of a figure, skipping samples
// that lack it.
func (lg Log) Fit(n int, figure func(Sample) float64) (Trend, error) {
	var xs, ys []float64
	var last time.Time
	for i := len(lg.Samples) - 1; i >= 0 && len(xs) < n; i-- {
		s := lg.Samples[i]
		v := figure(s)
		if math.IsNaN(v) {
			continue
		}
		if last.IsZero() {
			last = s.Date
		}
		xs = append(xs, s.Date.Sub(last).Hours()/24)
		ys = append(ys, v)
	}
	if len(xs) < 2 {
		return Trend{}, fmt.Errorf("a trend needs two samples, and the log has %d with that figure", len(xs))
	}
	var mx, my float64
	for i := range xs {
		mx += xs[i]
		my += ys[i]
	}
	mx /= float64(len(xs))
	my /= float64(len(xs))
	var sxy, sxx float64
	for i := range xs {
		sxy += (xs[i] - mx) * (ys[i] - my)
		sxx += (xs[i] - mx) * (xs[i] - mx)
	}
	slope := sxy / sxx
	return Trend{Last: last, At: my - slope*mx, PerDay: slope, Samples: len(xs)}, nil
}

// When is the date the trend reaches a target, and whether it will. A flat trend, or one
// moving away from the target or already past it, never reaches it ahead; the last
// sample's date comes back with false.
func (t Trend) When(target float64) (time.Time, bool) {
	gap := target - t.At
	switch {
	case gap == 0:
		return t.Last, true
	case t.PerDay == 0 || (gap > 0) != (t.PerDay > 0):
		return t.Last, false
	}
	days := gap / t.PerDay
	return t.Last.Add(time.Duration(math.Ceil(days)) * 24 * time.Hour), true
}

// Style is a wine style with the days from the end of sugar loading to picking.
type Style struct {
	Name     string
	From, To int
	Note     string
}

// Styles are the windows after the plateau for each style, after Deloire's work on berry
// sugar loading.
var Styles = map[string]Style{
	"sparkling": {"sparkling", -10, 0, "before the plateau, for acid and freshness"},
	"fresh":     {"fresh", 0, 10, "whites and rose with bright fruit"},
	"neutral":   {"neutral", 10, 20, "balanced reds, the fruit neither fresh nor jammy"},
	"mature":    {"mature", 20, 30, "ripe dark fruit for full bodied reds"},
	"late":      {"late", 30, 50, "dried and late harvest fruit"},
}

// StyleNamed finds a style.
func StyleNamed(name string) (Style, error) {
	if s, ok := Styles[strings.ToLower(strings.TrimSpace(name))]; ok {
		return s, nil
	}
	var keys []string
	for k := range Styles {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return Style{}, fmt.Errorf("no style %q; use one of %s", name, strings.Join(keys, ", "))
}

// Window is the dates to pick for a style, from the plateau.
func (s Style) Window(plateau time.Time) (time.Time, time.Time) {
	return plateau.AddDate(0, 0, s.From), plateau.AddDate(0, 0, s.To)
}
