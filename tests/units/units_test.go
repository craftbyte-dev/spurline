package units_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/units"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseReadsEachKind(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want float64
	}{
		{"2.4 m", units.Length, 2.4},
		{"8 ft", units.Length, 2.4384},
		{"1200mm", units.Length, 1.2},
		{"3 in", units.Length, 0.0762},
		{"1 ha", units.Area, 10000},
		{"1 acre", units.Area, 4046.8564224},
		{"2 hl", units.Volume, 200},
		{"1 gal", units.Volume, 3.785411784},
		{"500 g", units.Mass, 0.5},
		{"2 t", units.Mass, 2000},
		{"1 short ton", units.Mass, 907.18474},
		{"10 lb", units.Mass, 4.5359237},
		{"68 F", units.Temperature, 20},
		{"-2.5 C", units.Temperature, -2.5},
		{"273.15 K", units.Temperature, 0},
		{"12 h", units.Duration, 0.5},
		{"2 weeks", units.Duration, 14},
		{"7.2 km/h", units.Speed, 2},
		{"10 mph", units.Speed, 4.4704},
		{"2 l/h", units.Flow, 2.0 / 60},
		{"1 gpm", units.Flow, 3.785411784},
		{"10 bar", units.Pressure, 1000},
		{"100 psi", units.Pressure, 689.4757293168},
		{"2 kN", units.Force, 2000},
		{"100 kgf", units.Force, 980.665},
		{"12 t/ha", units.Yield, 12},
		{"5 tons/acre", units.Yield, 11.208511},
	}
	for _, c := range cases {
		got, err := units.Parse(c.text, c.kind)
		if err != nil {
			t.Fatalf("%s: %v", c.text, err)
		}
		near(t, got, c.want, 1e-5)
	}
}

func TestParseToleratesSpacingAndCase(t *testing.T) {
	for _, text := range []string{"2.5m", " 2.5  M ", "+2.5 metres", "2.5E0 m", ".25e1 m"} {
		got, err := units.Parse(text, units.Length)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		near(t, got, 2.5, 1e-12)
	}
	got, err := units.Parse("3  short   tons", units.Mass)
	if err != nil {
		t.Fatal(err)
	}
	near(t, got, 3*907.18474, 1e-6)
}

func TestParseRefusesWhatItCannotRead(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want string
	}{
		{"", units.Length, "write a number and a unit"},
		{"m", units.Length, "write a number and a unit"},
		{"2.4", units.Length, "has no unit"},
		{"2.4 furlongs", units.Length, "not a unit of length"},
		{"2 tons", units.Mass, "say tonnes or short tons"},
		{"2 ton", units.Mass, "say tonnes or short tons"},
		{"20 R", units.Temperature, "in C, F or K"},
		{"3 kg/vine", units.Yield, "not a unit of yield"},
		{"1e999 m", units.Length, "not a number"},
		{"1e308 km", units.Length, "too large"},
		{"-2e15 kN", units.Force, "too large"},
	}
	for _, c := range cases {
		_, err := units.Parse(c.text, c.kind)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v, want %q", c.text, err, c.want)
		}
	}
}

func TestInConvertsBack(t *testing.T) {
	v, err := units.In(2.4384, units.Length, "ft")
	if err != nil {
		t.Fatal(err)
	}
	near(t, v, 8, 1e-9)
	v, _ = units.In(20, units.Temperature, "F")
	near(t, v, 68, 1e-9)
	v, _ = units.In(0, units.Temperature, "k")
	near(t, v, 273.15, 1e-9)
	v, _ = units.In(5, units.Temperature, "C")
	near(t, v, 5, 1e-12)
	v, _ = units.In(units.TonsPerAcre, units.Yield, "tons/acre")
	near(t, v, 1, 1e-12)
	if _, err := units.In(1, units.Length, "rod"); err == nil {
		t.Fatal("a rod is not a unit here")
	}
	if _, err := units.In(1, units.Temperature, "R"); err == nil {
		t.Fatal("rankine is not offered")
	}
	if _, err := units.In(1, units.Yield, "kg/vine"); err == nil {
		t.Fatal("kg a vine is not a yield an area")
	}
}

func TestRoundTripsEveryUnit(t *testing.T) {
	for k := units.Length; k <= units.Yield; k++ {
		names := units.Names(k)
		if len(names) == 0 {
			t.Fatalf("%s has no units", k)
		}
		for _, n := range names {
			base, err := units.Parse("3.5 "+n, k)
			if err != nil {
				t.Fatalf("%s %s: %v", k, n, err)
			}
			back, err := units.In(base, k, n)
			if err != nil {
				t.Fatalf("%s %s: %v", k, n, err)
			}
			near(t, back, 3.5, 1e-9)
		}
	}
}

func TestKindNames(t *testing.T) {
	if units.Yield.String() != "yield" || units.Length.String() != "length" {
		t.Fatal("names")
	}
	if units.Kind(99).String() != "Kind(99)" || units.Kind(-1).String() != "Kind(-1)" {
		t.Fatal("out of range kinds are named by number")
	}
}

func TestPositive(t *testing.T) {
	if v, err := units.Positive("2 m", units.Length); err != nil || v != 2 {
		t.Fatal(v, err)
	}
	for _, text := range []string{"0 m", "-1 m", "x"} {
		if _, err := units.Positive(text, units.Length); err == nil {
			t.Fatalf("%q should be refused", text)
		}
	}
}
