package water_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/water"
)

// summer builds dry hot days with no humidity or wind, so the reference comes from the
// temperatures alone, and rain on the days listed.
func summer(t *testing.T, n int, rain map[int]float64) []climate.Day {
	t.Helper()
	var b strings.Builder
	b.WriteString("date,min,max,rain\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "2024-07-%02d,15,31,%g\n", i+1, rain[i])
	}
	r, err := climate.Read(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return r.Days
}

func flat(k float64) func(climate.Day) float64 { return func(climate.Day) float64 { return k } }

var loam = water.Soil{Available: 150, Roots: 1, Readily: 0.45}

func TestDryingWithoutIrrigation(t *testing.T) {
	b, err := water.Run(summer(t, 30, nil), 45, 0, flat(0.6), loam, water.Policy{})
	if err != nil {
		t.Fatal(err)
	}
	if b.Store != 150 || b.Readily != 67.5 || b.Events != 0 || b.Irrigated != 0 {
		t.Fatalf("got %+v", b)
	}
	// unstressed at first, then stressed as the store passes the readily available water
	if b.Days[0].Stress != 1 || b.Days[29].Stress >= 1 || b.StressDays == 0 {
		t.Fatalf("first %v last %v", b.Days[0].Stress, b.Days[29].Stress)
	}
	// stressed vines use less than the full rate
	last := b.Days[29]
	if last.Use >= last.Kc*last.ET0 {
		t.Fatal("stress cuts use")
	}
	for i := 1; i < len(b.Days); i++ {
		if b.Days[i].Depletion < b.Days[i-1].Depletion {
			t.Fatal("without water the store only falls")
		}
	}
	near(t, b.Lowest, last.Stress, 1e-12)
}

func TestIrrigationKeepsThemOutOfStress(t *testing.T) {
	b, err := water.Run(summer(t, 30, nil), 45, 0, flat(0.6), loam, water.Policy{Trigger: 0.4, Refill: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	if b.Events == 0 || b.StressDays != 0 || b.Lowest != 1 {
		t.Fatalf("events %d stress days %d", b.Events, b.StressDays)
	}
	// what was given and used balance the change in the store
	used := 0.0
	for _, d := range b.Days {
		used += d.Use
	}
	near(t, used-b.Irrigated-b.Rain+b.Drained, b.Days[29].Depletion, 1e-9)
	capped, _ := water.Run(summer(t, 30, nil), 45, 0, flat(0.6), loam, water.Policy{Trigger: 0.4, Refill: 0, Max: 10})
	for _, d := range capped.Days {
		if d.Irrigated > 10+1e-12 {
			t.Fatal("no irrigation past the cap")
		}
	}
}

func TestHeavyRainDrains(t *testing.T) {
	b, err := water.Run(summer(t, 5, map[int]float64{2: 80}), 45, 0, flat(0.6), water.Soil{Available: 150, Roots: 1, Readily: 0.45, Start: 0.2}, water.Policy{})
	if err != nil {
		t.Fatal(err)
	}
	if b.Drained <= 0 || b.Days[2].Drained <= 0 {
		t.Fatalf("got %+v", b.Days[2])
	}
	near(t, b.Rain, water.Effective(80), 1e-12)
	if water.Effective(math.NaN()) != 0 || water.Effective(1.5) != 0 {
		t.Fatal("a shower wets the leaves and is gone")
	}
}

func TestRunRefuses(t *testing.T) {
	days := summer(t, 3, nil)
	cases := []struct {
		days []climate.Day
		soil water.Soil
		p    water.Policy
		want string
	}{
		{nil, loam, water.Policy{}, "no days"},
		{days, water.Soil{Available: 0, Roots: 1, Readily: 0.4}, water.Policy{}, "soil holding"},
		{days, water.Soil{Available: 150, Roots: 9, Readily: 0.4}, water.Policy{}, "roots"},
		{days, water.Soil{Available: 150, Roots: 1, Readily: 1}, water.Policy{}, "readily"},
		{days, water.Soil{Available: 150, Roots: 1, Readily: 0.4, Start: 2}, water.Policy{}, "starting"},
		{days, loam, water.Policy{Trigger: 0.3, Refill: 0.5}, "below the trigger"},
		{days, loam, water.Policy{Trigger: 0.3, Max: -1}, "largest"},
		{days, loam, water.Policy{Trigger: 2}, "between 0 and 1"},
	}
	for _, c := range cases {
		if _, err := water.Run(c.days, 45, 0, flat(0.5), c.soil, c.p); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.soil, err)
		}
	}
}
