package must_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/must"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGravityMatchesPublishedPairs(t *testing.T) {
	// pairs from the refractometer and hydrometer tables winemakers use
	cases := []struct{ brix, sg float64 }{
		{0, 1.000},
		{10, 1.040},
		{20, 1.083},
		{22, 1.092},
		{24, 1.101},
		{26, 1.111},
	}
	for _, c := range cases {
		near(t, must.GravityOf(c.brix), c.sg, 0.0015)
	}
}

func TestBrixOfInvertsGravityOf(t *testing.T) {
	for b := 0.0; b <= 40; b += 0.5 {
		near(t, must.BrixOf(must.GravityOf(b)), b, 1e-9)
	}
}

func TestScalesAgree(t *testing.T) {
	s := must.Sugar{Brix: 22}
	near(t, s.In(must.Oechsle), (s.In(must.SpecificGravity)-1)*1000, 1e-9)
	// about 12.2 Baume and 92 Oechsle at 22 Brix
	near(t, s.In(must.Baume), 12.2, 0.15)
	near(t, s.In(must.Oechsle), 92, 1)
	for _, sc := range []must.Scale{must.Brix, must.SpecificGravity, must.Oechsle, must.Baume} {
		back := must.From(s.In(sc), sc)
		near(t, back.Brix, 22, 1e-9)
	}
}

func TestScaleNamed(t *testing.T) {
	cases := map[string]must.Scale{
		"Brix": must.Brix, "bx": must.Brix, "°Bx": must.Brix, "SG": must.SpecificGravity,
		"gravity": must.SpecificGravity, "Oe": must.Oechsle, "Öchsle": must.Oechsle,
		"baume": must.Baume, "Be": must.Baume, "Baumé": must.Baume,
	}
	for name, want := range cases {
		got, err := must.ScaleNamed(name)
		if err != nil || got != want {
			t.Fatalf("%q: got %v %v", name, got, err)
		}
	}
	if _, err := must.ScaleNamed("plato"); err == nil {
		t.Fatal("plato is a brewer's scale, not offered")
	}
	if must.Baume.String() != "baume" || must.Scale(7).String() != "Scale(7)" {
		t.Fatal("names")
	}
}

func TestParseReadsEveryScale(t *testing.T) {
	cases := []struct {
		text string
		brix float64
	}{
		{"23.5 Brix", 23.5},
		{"23.5brix", 23.5},
		{"23.5 °Bx", 23.5},
		{"1.092 sg", 21.97},
		{"SG 1.092", 21.97},
		{"1.092", 21.97},
		{"92 Oe", 21.97},
		{"92°Oe", 21.97},
		{"12.2 Baume", 22},
		{"0 brix", 0},
		{"0.999", -0.26},
		{"0.992 sg", -2.1},
	}
	for _, c := range cases {
		s, err := must.Parse(c.text)
		if err != nil {
			t.Fatalf("%q: %v", c.text, err)
		}
		near(t, s.Brix, c.brix, 0.12)
	}
}

func TestParseRefusesNonsense(t *testing.T) {
	cases := []struct{ text, want string }{
		{"", "not a sugar reading"},
		{"sweet", "not a sugar reading"},
		{"22", "has no scale"},
		{"22 plato", "no sugar scale"},
		{"60 brix", "outside"},
		{"1.3 sg", "outside"},
		{"-6 brix", "outside"},
	}
	for _, c := range cases {
		_, err := must.Parse(c.text)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v, want %q", c.text, err, c.want)
		}
	}
}

func TestWriteReadsAsAnInstrumentShows(t *testing.T) {
	s := must.Sugar{Brix: 22}
	cases := map[must.Scale]string{
		must.Brix: "22.0 Brix", must.SpecificGravity: "SG 1.092", must.Oechsle: "92 Oe",
		must.Baume: "12.2 Baume",
	}
	for sc, want := range cases {
		if got := s.Write(sc); got != want {
			t.Fatalf("%v: got %q, want %q", sc, got, want)
		}
		back, err := must.Parse(s.Write(sc))
		if err != nil {
			t.Fatalf("%q does not read back: %v", s.Write(sc), err)
		}
		near(t, back.Brix, 22, 0.15)
	}
}
