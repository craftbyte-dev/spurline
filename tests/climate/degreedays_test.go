package climate_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/climate"
)

func d(lo, hi float64) climate.Day { return climate.Day{Min: lo, Max: hi} }

func TestAverageDegreeDays(t *testing.T) {
	near(t, climate.DegreeDays(d(12, 28), 10, 0, climate.Average), 10, 1e-12)
	near(t, climate.DegreeDays(d(2, 14), 10, 0, climate.Average), 0, 0)
	// a cutoff caps the greatest before averaging: 12 and 30 make 11 above 10
	near(t, climate.DegreeDays(d(12, 38), 10, 30, climate.Average), 11, 1e-12)
}

func TestSineCreditsWarmAfternoons(t *testing.T) {
	// a day of 4 to 16 has a mean of 10 but spends its afternoon above 10
	got := climate.DegreeDays(d(4, 16), 10, 0, climate.Sine)
	near(t, got, 6/math.Pi, 1e-9)
	if climate.DegreeDays(d(4, 16), 10, 0, climate.Average) != 0 {
		t.Fatal("the average method gives that day nothing")
	}
	// wholly above the base, the sine and the average agree
	near(t, climate.DegreeDays(d(12, 28), 10, 0, climate.Sine), 10, 1e-9)
	// wholly below, both give nothing
	near(t, climate.DegreeDays(d(0, 9), 10, 0, climate.Sine), 0, 0)
	near(t, climate.DegreeDays(d(10, 10), 10, 0, climate.Sine), 0, 0)
	near(t, climate.DegreeDays(d(15, 15), 10, 0, climate.Sine), 5, 1e-12)
}

func TestSineCutoffTakesOffTheHottestHours(t *testing.T) {
	full := climate.DegreeDays(d(15, 39), 10, 0, climate.Sine)
	cut := climate.DegreeDays(d(15, 39), 10, 30, climate.Sine)
	near(t, full, 17, 1e-9)
	near(t, cut, 17-2.4398, 0.001)
	if !(cut < full) {
		t.Fatalf("cut %v full %v", cut, full)
	}
	// a cutoff above the day's greatest changes nothing
	near(t, climate.DegreeDays(d(15, 29), 10, 30, climate.Sine), 12, 1e-9)
}

func TestSineIsNeverBelowTheAverage(t *testing.T) {
	for lo := -5.0; lo <= 25; lo += 2.5 {
		for hi := lo; hi <= 40; hi += 2.5 {
			s := climate.DegreeDays(d(lo, hi), 10, 0, climate.Sine)
			a := climate.DegreeDays(d(lo, hi), 10, 0, climate.Average)
			if s < a-1e-9 {
				t.Fatalf("%g to %g: sine %v below average %v", lo, hi, s, a)
			}
		}
	}
}

func TestMethodNamed(t *testing.T) {
	for _, n := range []string{"average", "Mean", "simple"} {
		if m, err := climate.MethodNamed(n); err != nil || m != climate.Average {
			t.Fatalf("%q", n)
		}
	}
	if m, err := climate.MethodNamed("single sine"); err != nil || m.String() != "sine" {
		t.Fatal("sine")
	}
	if climate.Average.String() != "average" {
		t.Fatal("name")
	}
	if _, err := climate.MethodNamed("triangle"); err == nil {
		t.Fatal("triangle is not offered")
	}
}

func TestSeasons(t *testing.T) {
	f, to := climate.Season(climate.North, 2024)
	if f.Format("2006-01-02") != "2024-04-01" || to.Format("2006-01-02") != "2024-10-31" {
		t.Fatal(f, to)
	}
	f, to = climate.Season(climate.South, 2024)
	if f.Format("2006-01-02") != "2023-10-01" || to.Format("2006-01-02") != "2024-04-30" {
		t.Fatal(f, to)
	}
	if climate.HemisphereOf(-34.5) != climate.South || climate.HemisphereOf(45) != climate.North {
		t.Fatal("hemispheres")
	}
}

func TestSumBetweenCountsMissingDays(t *testing.T) {
	var b strings.Builder
	b.WriteString("date,min,max\n")
	for i := 1; i <= 30; i++ {
		if i == 10 || i == 11 {
			continue
		}
		fmt.Fprintf(&b, "2025-06-%02d,12,28\n", i)
	}
	r, err := climate.Read(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	s := r.SumBetween(day("2025-06-01"), day("2025-06-30"), 10, 0, climate.Average)
	if s.Days != 28 || s.Missing != 2 {
		t.Fatalf("got %+v", s)
	}
	near(t, s.Total, 280, 1e-9)
	near(t, s.Estimated(), 300, 1e-9)
	near(t, s.Complete(), 28.0/30, 1e-12)
	empty := r.SumBetween(day("2025-08-01"), day("2025-08-03"), 10, 0, climate.Average)
	if empty.Days != 0 || empty.Missing != 3 || empty.Estimated() != 0 || empty.Complete() != 0 {
		t.Fatalf("got %+v", empty)
	}
	if (climate.Sum{}).Complete() != 0 {
		t.Fatal("an empty span is not complete")
	}
}

func TestWinklerRegions(t *testing.T) {
	cases := map[float64]string{
		600: "too cool", 900: "Ia", 1200: "Ib", 1389: "II", 1500: "II", 1800: "III",
		2000: "IV", 2500: "V",
	}
	for gdd, want := range cases {
		if got := climate.RegionOf(gdd).Name; got != want {
			t.Fatalf("%g: got %s, want %s", gdd, got, want)
		}
	}
	for i := 1; i < len(climate.Regions); i++ {
		if climate.Regions[i].From != climate.Regions[i-1].To {
			t.Fatal("regions must meet")
		}
	}
	if climate.RegionOf(math.Inf(1)).Name != "V" {
		t.Fatal("past the last bound is region V")
	}
}
