package must_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/must"
)

func TestPotentialOfARipeMust(t *testing.T) {
	p, err := must.PotentialOf(must.Sugar{Brix: 24}, must.NonSugarSolids, must.SugarPerDegree)
	if err != nil {
		t.Fatal(err)
	}
	// 24 Brix at SG 1.101 holds 264 g/L of solids, about 239 of sugar, about 14.2 percent
	near(t, p.Solids, 264.3, 0.5)
	near(t, p.Sugar, 239.3, 0.5)
	near(t, p.Alcohol, 14.2, 0.05)
}

func TestPotentialRisesWithSugarAndFallsWithTheFactor(t *testing.T) {
	prev := -1.0
	for b := 0.0; b <= 36; b += 2 {
		p, err := must.PotentialOf(must.Sugar{Brix: b}, must.NonSugarSolids, must.SugarPerDegree)
		if err != nil {
			t.Fatal(err)
		}
		if p.Alcohol < prev {
			t.Fatalf("potential fell at %g Brix", b)
		}
		prev = p.Alcohol
	}
	lo, _ := must.PotentialOf(must.Sugar{Brix: 24}, 25, 18)
	hi, _ := must.PotentialOf(must.Sugar{Brix: 24}, 25, 16)
	if lo.Alcohol >= hi.Alcohol {
		t.Fatal("more sugar for each degree must give less alcohol")
	}
	p, _ := must.PotentialOf(must.Sugar{Brix: 1}, 25, 16.83)
	if p.Sugar != 0 || p.Alcohol != 0 {
		t.Fatalf("a must below its solids has no sugar to ferment, got %+v", p)
	}
}

func TestPotentialRefusesOddFactors(t *testing.T) {
	if _, err := must.PotentialOf(must.Sugar{Brix: 22}, -1, 16.83); err == nil {
		t.Fatal("negative solids")
	}
	if _, err := must.PotentialOf(must.Sugar{Brix: 22}, 25, 25); err == nil ||
		!strings.Contains(err.Error(), "14 to 20") {
		t.Fatalf("got %v", err)
	}
}

func TestBrixForAlcoholInvertsThePotential(t *testing.T) {
	for _, abv := range []float64{9, 11.5, 13, 14.5, 16} {
		b := must.BrixForAlcohol(abv, 25, 16.83)
		p, _ := must.PotentialOf(must.Sugar{Brix: b}, 25, 16.83)
		near(t, p.Alcohol, abv, 1e-6)
	}
}

func TestHydrometerCorrection(t *testing.T) {
	// at its own temperature a hydrometer needs no correction
	got, err := must.CorrectHydrometer(1.090, 20, 20)
	if err != nil {
		t.Fatal(err)
	}
	near(t, got, 1.090, 1e-12)
	// a warm must reads light, so the correction adds; a cold one reads heavy
	warm, _ := must.CorrectHydrometer(1.090, 30, 20)
	cold, _ := must.CorrectHydrometer(1.090, 10, 20)
	if warm <= 1.090 || cold >= 1.090 {
		t.Fatalf("warm %v cold %v", warm, cold)
	}
	// about two and a half thousandths at 30 C on a 20 C instrument
	near(t, warm-1.090, 0.0025, 0.0004)
	for _, c := range [][2]float64{{-1, 20}, {50, 20}, {20, 5}, {20, 30}} {
		if _, err := must.CorrectHydrometer(1.09, c[0], c[1]); err == nil {
			t.Fatalf("%v should be refused", c)
		}
	}
}

func TestRefractometerThroughAFerment(t *testing.T) {
	// at the start the reading is the must's own
	f, err := must.Refractometer(24, 24)
	if err != nil {
		t.Fatal(err)
	}
	near(t, f.Gravity, must.GravityOf(24), 0.003)
	if f.Alcohol > 0.4 || f.Left < 0.95 {
		t.Fatalf("an unstarted ferment: %+v", f)
	}
	// a dry wine from 24 Brix reads about 8 on a refractometer and below water on a
	// hydrometer
	f, _ = must.Refractometer(24, 8)
	if f.Gravity >= 1 || f.Alcohol < 12 || f.Left > 0.05 {
		t.Fatalf("a dry ferment: %+v", f)
	}
	mid, _ := must.Refractometer(24, 15)
	if mid.Left <= f.Left || mid.Alcohol >= f.Alcohol {
		t.Fatalf("halfway should sit between: %+v", mid)
	}
	for _, c := range [][2]float64{{0, 0}, {45, 10}, {20, 21}, {20, -1}} {
		if _, err := must.Refractometer(c[0], c[1]); err == nil {
			t.Fatalf("%v should be refused", c)
		}
	}
}
