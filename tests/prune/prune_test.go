package prune_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/prune"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFormulaBuds(t *testing.T) {
	h := prune.Formulas["hybrid"]
	// a pound of wood: 20 buds; three pounds: 20 + 2 x 10
	near(t, h.Buds(prune.Pound), 20, 0)
	near(t, h.Buds(3*prune.Pound), 40, 0)
	// half a pound: half the first allowance
	near(t, h.Buds(prune.Pound/2), 10, 0)
	near(t, h.Buds(0), 0, 0)
	// a great deal of wood stops at the cap
	near(t, h.Buds(20), 60, 0)
	v := prune.Formulas["vinifera"]
	near(t, v.Buds(2*prune.Pound), 40, 0)
	for name, f := range prune.Formulas {
		if f.First <= 0 || f.Each <= 0 || f.Cap < f.First {
			t.Fatalf("%s: %+v", name, f)
		}
	}
}

func TestABalancedVine(t *testing.T) {
	a, err := prune.Assess(prune.Vine{Wood: 0.6, Canes: 20, Crop: 4.2}, 1.2, prune.Formulas["vinifera"])
	if err != nil {
		t.Fatal(err)
	}
	near(t, a.Ravaz, 7, 1e-12)
	near(t, a.PerMetre, 0.5, 1e-12)
	near(t, a.Cane, 0.03, 1e-12)
	near(t, a.Buds, 26, 0)
	if len(a.Findings) != 0 {
		t.Fatalf("got %v", a.Findings)
	}
}

func TestFindings(t *testing.T) {
	cases := []struct {
		v       prune.Vine
		spacing float64
		want    string
	}{
		{prune.Vine{Wood: 1.0, Canes: 30, Crop: 3}, 1.5, "vegetative"},
		{prune.Vine{Wood: 0.4, Canes: 14, Crop: 6}, 1.2, "overcropped"},
		{prune.Vine{Wood: 0.2, Canes: 10, Crop: 1.4}, 1.2, "weak"},
		{prune.Vine{Wood: 2.0, Canes: 60, Crop: 15}, 1.2, "too vigorous"},
		{prune.Vine{Wood: 0.6, Canes: 40, Crop: 4}, 1.2, "thin"},
		{prune.Vine{Wood: 0.9, Canes: 9, Crop: 6}, 1.2, "bull canes"},
	}
	for _, c := range cases {
		a, err := prune.Assess(c.v, c.spacing, prune.Formulas["vinifera"])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(a.Findings, "; "), c.want) {
			t.Fatalf("%+v: want %q in %v", c.v, c.want, a.Findings)
		}
	}
	// no crop and no canes counted: only vigour is judged
	a, _ := prune.Assess(prune.Vine{Wood: 0.6}, 1.2, prune.Formulas["vinifera"])
	if len(a.Findings) != 0 || a.Cane != 0 {
		t.Fatalf("got %+v", a)
	}
}

func TestAssessRefuses(t *testing.T) {
	cases := []struct {
		v       prune.Vine
		spacing float64
	}{
		{prune.Vine{Wood: 0}, 1}, {prune.Vine{Wood: 1, Crop: -1}, 1}, {prune.Vine{Wood: 1, Canes: -2}, 1},
		{prune.Vine{Wood: 1}, 0},
	}
	for _, c := range cases {
		if _, err := prune.Assess(c.v, c.spacing, prune.Formulas["hybrid"]); err == nil {
			t.Fatalf("%+v should be refused", c)
		}
	}
}

func TestBudsFor(t *testing.T) {
	// 3.6 kg from 120 g bunches, 1.5 a shoot, nine tenths of buds bursting
	p, err := prune.BudsFor(3.6, 0.12, 1.5, 0.9)
	if err != nil {
		t.Fatal(err)
	}
	near(t, p.Shoots, 20, 1e-9)
	near(t, p.Buds, 23, 0)
	for _, c := range [][4]float64{{0, 0.1, 1.5, 0.9}, {3, 0, 1.5, 0.9}, {3, 0.1, 5, 0.9}, {3, 0.1, 1.5, 1.2}} {
		if _, err := prune.BudsFor(c[0], c[1], c[2], c[3]); err == nil {
			t.Fatalf("%v should be refused", c)
		}
	}
}
