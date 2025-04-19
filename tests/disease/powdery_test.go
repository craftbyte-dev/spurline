package disease_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/disease"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// run builds a record from a list of least and greatest pairs from the first of June.
func run(t *testing.T, pairs ...[2]float64) []climate.Day {
	t.Helper()
	var b strings.Builder
	b.WriteString("date,min,max,rain\n")
	for i, p := range pairs {
		fmt.Fprintf(&b, "2024-06-%02d,%g,%g,0\n", i+1, p[0], p[1])
	}
	r, err := climate.Read(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return r.Days
}

func TestHourlyRunsFromLeastToGreatest(t *testing.T) {
	h := disease.Hourly(climate.Day{Min: 10, Max: 30})
	near(t, h[6], 10, 1e-9)
	near(t, h[15], 30, 1e-9)
	for i := 7; i <= 15; i++ {
		if h[i] < h[i-1] {
			t.Fatal("rising through the morning")
		}
	}
	for i := 16; i < 24; i++ {
		if h[i] > h[i-1] {
			t.Fatal("falling through the evening")
		}
	}
	if h[0] <= h[6] || h[0] >= h[23] {
		t.Fatalf("the small hours keep falling: %v %v %v", h[23], h[0], h[6])
	}
}

func repeat(p [2]float64, n int) [][2]float64 {
	out := make([][2]float64, n)
	for i := range out {
		out[i] = p
	}
	return out
}

func TestPowderyStartsAfterThreeWarmDays(t *testing.T) {
	warm := [2]float64{16, 29}
	days := disease.Powdery(run(t, repeat(warm, 6)...))
	if days[0].Index != 0 || days[1].Index != 0 {
		t.Fatal("no index before three warm days")
	}
	if days[2].Index != 60 || days[3].Index != 80 || days[5].Index != 100 {
		t.Fatalf("got %v %v %v", days[2].Index, days[3].Index, days[5].Index)
	}
	if days[0].Hours < 6 {
		t.Fatalf("a day of 16 to 29 spends %d hours in the band", days[0].Hours)
	}
}

func TestPowderyFallsInCoolAndHotWeather(t *testing.T) {
	pairs := append(repeat([2]float64{16, 29}, 5), [2]float64{8, 17}, [2]float64{8, 17}, [2]float64{24, 38})
	days := disease.Powdery(run(t, pairs...))
	if days[4].Index != 100 || days[5].Index != 90 || days[6].Index != 80 {
		t.Fatalf("got %v", days)
	}
	// a 24 to 38 C day still spends its warm night in the band, twenty on, but its heat
	// kills spores, ten off
	if days[7].Hours < 6 || days[7].Index != 90 {
		t.Fatalf("got %d", days[7].Index)
	}
	cold := disease.Powdery(run(t, repeat([2]float64{2, 12}, 10)...))
	for _, d := range cold {
		if d.Index != 0 {
			t.Fatal("never starts in the cold")
		}
	}
}

func TestPowderyFloorsAtZero(t *testing.T) {
	pairs := append(repeat([2]float64{16, 29}, 3), repeat([2]float64{5, 14}, 10)...)
	days := disease.Powdery(run(t, pairs...))
	if days[len(days)-1].Index != 0 {
		t.Fatalf("got %d", days[len(days)-1].Index)
	}
}

func TestInterval(t *testing.T) {
	cases := map[int]struct {
		days int
		risk string
	}{0: {21, "low"}, 30: {21, "low"}, 40: {14, "moderate"}, 60: {7, "high"}, 100: {7, "high"}}
	for idx, want := range cases {
		d, r := disease.Interval(idx)
		if d != want.days || r != want.risk {
			t.Fatalf("%d: got %d %s", idx, d, r)
		}
	}
}
