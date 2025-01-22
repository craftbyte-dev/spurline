package units_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/spurline/units"
)

func TestSystemNamed(t *testing.T) {
	for _, n := range []string{"metric", "SI", " us ", "imperial"} {
		if _, err := units.SystemNamed(n); err != nil {
			t.Fatalf("%q: %v", n, err)
		}
	}
	if _, err := units.SystemNamed("cubits"); err == nil {
		t.Fatal("cubits are not a system")
	}
	s, _ := units.SystemNamed("imperial")
	if s.Name != "us" {
		t.Fatalf("imperial reads as the us system here, got %s", s.Name)
	}
}

func TestNumberNeverWritesMinusZero(t *testing.T) {
	cases := []struct {
		v    float64
		d    int
		want string
	}{
		{-0.0001, 2, "0.00"},
		{-0.4, 0, "0"},
		{math.Copysign(0, -1), 1, "0.0"},
		{-0.6, 0, "-1"},
		{2.345, 1, "2.3"},
		{12, 0, "12"},
		{math.NaN(), 1, "-"},
		{math.Inf(1), 1, "inf"},
		{math.Inf(-1), 1, "-inf"},
	}
	for _, c := range cases {
		if got := units.Number(c.v, c.d); got != c.want {
			t.Fatalf("Number(%v, %d) = %q, want %q", c.v, c.d, got, c.want)
		}
	}
}

func TestFormatInEachSystem(t *testing.T) {
	cases := []struct {
		got, want string
	}{
		{units.Metric.Write(2.4384, units.Length, 2), "2.44 m"},
		{units.US.Write(2.4384, units.Length, 1), "8.0 ft"},
		{units.Metric.Write(20000, units.Area, 1), "2.0 ha"},
		{units.US.Write(units.Acre*3, units.Area, 1), "3.0 acres"},
		{units.US.Write(20, units.Temperature, 0), "68 F"},
		{units.Metric.Write(-1.5, units.Temperature, 1), "-1.5 C"},
		{units.US.Write(units.TonsPerAcre*4, units.Yield, 1), "4.0 tons/acre"},
		{units.Metric.Write(1000, units.Pressure, 1), "10.0 bar"},
		{units.US.Write(units.USGallon/60, units.Flow, 2), "1.00 gph"},
		{units.Metric.Write(2, units.Speed, 1), "7.2 km/h"},
		{units.US.Write(units.Pound*units.Gravity, units.Force, 0), "1 lbf"},
		{units.Metric.Write(3, units.Mass, 1), "3.0 kg"},
		{units.US.Write(units.USGallon, units.Volume, 0), "1 gal"},
		{units.Metric.ShortLength(0.075, 0), "75 mm"},
		{units.US.ShortLength(units.Inch*3, 1), "3.0 in"},
		{units.Metric.Tonnage(12500, 1), "12.5 t"},
		{units.US.Tonnage(units.ShortTon*2, 1), "2.0 short tons"},
		{units.Metric.Degrees(5, 1), "5.0 C"},
		{units.US.Degrees(5, 0), "9 F"},
		{units.Metric.Write(3, units.Duration, 0), "3 days"},
		{units.Format(1, units.Length, "rod", 0), "1 ?rod"},
	}
	for i, c := range cases {
		if c.got != c.want {
			t.Fatalf("case %d: got %q, want %q", i, c.got, c.want)
		}
	}
}

func TestEverySystemUnitReadsBack(t *testing.T) {
	for _, s := range []units.System{units.Metric, units.US} {
		for k := units.Length; k <= units.Yield; k++ {
			if k == units.Duration {
				continue
			}
			u := s.Unit(k)
			if _, err := units.Parse("1 "+u, k); err != nil {
				t.Fatalf("%s writes %s in %q, which does not read back: %v", s.Name, k, u, err)
			}
		}
		if _, err := units.Parse("1 "+s.Short, units.Length); err != nil {
			t.Fatal(err)
		}
		if _, err := units.Parse("1 "+s.Heavy, units.Mass); err != nil {
			t.Fatal(err)
		}
	}
}
