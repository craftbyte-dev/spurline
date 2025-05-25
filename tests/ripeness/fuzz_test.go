package ripeness_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/ripeness"
)

// FuzzRead holds the ripeness log reader to never panicking, its samples to date order and
// range, and its trends to finite figures.
func FuzzRead(f *testing.F) {
	f.Add(log)
	f.Add("date,sugar,berry\n2024-09-01,1.092,1.2\n2024-09-08,98 Oe,\n")
	f.Add("date,brix\n2024-09-01,20\n2024-09-01,21\n")
	f.Fuzz(func(t *testing.T, text string) {
		lg, err := ripeness.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		for i, s := range lg.Samples {
			if s.Brix < 0 || s.Brix > 40 || i > 0 && !s.Date.After(lg.Samples[i-1].Date) {
				t.Fatalf("sample %d: %+v", i, s)
			}
		}
		if tr, err := lg.Fit(3, func(s ripeness.Sample) float64 { return s.Brix }); err == nil {
			if math.IsNaN(tr.PerDay) || math.IsInf(tr.PerDay, 0) {
				t.Fatalf("trend %+v", tr)
			}
			tr.When(24)
		}
		lg.Plateau(0.02)
	})
}
