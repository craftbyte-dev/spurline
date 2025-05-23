package climate_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/climate"
)

// FuzzRead holds the weather reader to never panicking, and to records in date order with
// sensible figures.
func FuzzRead(f *testing.F) {
	f.Add("date,min,max,rain\n2025-04-01,4.5,17,0\n2025-04-03,6,19.5,2.4\n")
	f.Add("Date, TMin (F), TMax (F), Rain (in), RH (%), Wind (mph)\n2025-07-01, 50, 86, 0.5, 60, 10\n")
	f.Add("# note\ndate,low,high\n2025-01-01,-3,2\n\n2025-01-02,-4,1\n")
	f.Add("date,min,max\n2025-04-01,25,18\n")
	f.Fuzz(func(t *testing.T, text string) {
		r, err := climate.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		for i, d := range r.Days {
			if d.Min > d.Max || d.Min < -45 || d.Max > 55 {
				t.Fatalf("day %d: %v to %v", i, d.Min, d.Max)
			}
			if i > 0 && !d.Date.After(r.Days[i-1].Date) {
				t.Fatalf("day %d out of order", i)
			}
		}
		_ = climate.RainTotal(r.Days)
	})
}
