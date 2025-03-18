package crop_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/crop"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDescribe(t *testing.T) {
	s, err := crop.Describe([]float64{30, 34, 28, 36, 32})
	if err != nil {
		t.Fatal(err)
	}
	near(t, s.Mean, 32, 1e-12)
	near(t, s.SD, math.Sqrt(10), 1e-12)
	near(t, s.CV(), math.Sqrt(10)/32, 1e-12)
	near(t, s.Margin(), 2.776*s.CV()/math.Sqrt(5), 1e-12)
	one, _ := crop.Describe([]float64{30})
	if one.SD != 0 || !math.IsInf(one.Margin(), 1) {
		t.Fatal("one vine gives no spread")
	}
	if (crop.Stats{}).CV() != 0 || !math.IsInf((crop.Stats{N: 5}).Margin(), 1) {
		t.Fatal("a zero mean")
	}
	for _, bad := range [][]float64{nil, {1, -1}, {math.NaN()}, {math.Inf(1)}} {
		if _, err := crop.Describe(bad); err == nil {
			t.Fatalf("%v should be refused", bad)
		}
	}
}

func TestT95(t *testing.T) {
	near(t, crop.T95(1), 12.706, 0)
	near(t, crop.T95(10), 2.228, 0)
	near(t, crop.T95(30), 2.042, 0)
	// past the table the series runs on smoothly: 2.021 at 40, 2.000 at 60, 1.980 at 120
	near(t, crop.T95(40), 2.021, 0.002)
	near(t, crop.T95(60), 2.000, 0.002)
	near(t, crop.T95(120), 1.980, 0.002)
	if !math.IsInf(crop.T95(0), 1) {
		t.Fatal("no degrees of freedom")
	}
	for df := 2; df < 200; df++ {
		if crop.T95(df) > crop.T95(df-1) {
			t.Fatalf("t rises at %d", df)
		}
	}
}

func TestMake(t *testing.T) {
	bunches, _ := crop.Describe([]float64{30, 34, 28, 36, 32, 31, 33, 29, 35, 32})
	e, err := crop.Make(crop.Inputs{Vines: 8000, Missing: 0.03, Bunches: bunches, Bunch: crop.FromLag(0.055),
		Correction: 1, Area: 20000})
	if err != nil {
		t.Fatal(err)
	}
	near(t, e.Bearing, 7760, 1e-9)
	near(t, e.PerVine, 32*0.11, 1e-12)
	near(t, e.Crop, 7760*3.52, 1e-6)
	near(t, e.Yield, 7760*3.52/1000/2, 1e-9)
	if !(e.Low < e.Crop && e.Crop < e.High) || e.Margin <= 0 || e.Margin > 0.1 || e.Adjusted {
		t.Fatalf("got %+v", e)
	}
	c, _ := crop.Make(crop.Inputs{Vines: 8000, Bunches: bunches, Bunch: 0.11, Correction: 0.9})
	if !c.Adjusted || c.Yield != 0 {
		t.Fatalf("got %+v", c)
	}
	near(t, c.Crop, 8000*3.52*0.9, 1e-6)
	one, _ := crop.Describe([]float64{30})
	o, _ := crop.Make(crop.Inputs{Vines: 10, Bunches: one, Bunch: 0.1, Correction: 1})
	if o.Low != 0 || !math.IsInf(o.High, 1) {
		t.Fatal("one vine gives no range")
	}
}

func TestMakeRefuses(t *testing.T) {
	b, _ := crop.Describe([]float64{30, 32})
	cases := []crop.Inputs{
		{Vines: 0, Bunches: b, Bunch: 0.1, Correction: 1},
		{Vines: 10, Missing: 1, Bunches: b, Bunch: 0.1, Correction: 1},
		{Vines: 10, Bunch: 0.1, Correction: 1},
		{Vines: 10, Bunches: b, Bunch: 3, Correction: 1},
		{Vines: 10, Bunches: b, Bunch: 0.1, Correction: 5},
	}
	for _, in := range cases {
		if _, err := crop.Make(in); err == nil {
			t.Fatalf("%+v should be refused", in)
		}
	}
}

func TestCorrection(t *testing.T) {
	c, err := crop.Correction([]float64{20, 25, 22}, []float64{18, 25, 19.8})
	if err != nil {
		t.Fatal(err)
	}
	near(t, c, (0.9+1+0.9)/3, 1e-12)
	if _, err := crop.Correction(nil, nil); err == nil {
		t.Fatal("no seasons")
	}
	if _, err := crop.Correction([]float64{1}, []float64{1, 2}); err == nil {
		t.Fatal("unmatched")
	}
	if _, err := crop.Correction([]float64{0}, []float64{1}); err == nil || !strings.Contains(err.Error(), "season 1") {
		t.Fatalf("got %v", err)
	}
}
