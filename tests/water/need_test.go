package water_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/water"
)

func TestShade(t *testing.T) {
	// north south rows at noon: the shadow falls along the row, so only the width shades
	near(t, water.Shade(45, 172, 0, 1.2, 0.5, 2.5), 0.2, 1e-6)
	// east west rows throw their height's shadow across the row too
	ew := water.Shade(45, 172, 90, 1.2, 0.5, 2.5)
	if ew <= 0.25 {
		t.Fatalf("got %v", ew)
	}
	// in winter the low sun stretches the shadow until it fills the row
	near(t, water.Shade(45, 355, 90, 1.2, 0.5, 2.5), 1, 0)
	near(t, water.Shade(75, 355, 0, 1.2, 0.5, 2.5), 0, 0)
}

func TestCoefficient(t *testing.T) {
	near(t, water.Coefficient(0.5), 0.852, 1e-12)
	near(t, water.Coefficient(0), 0.002, 1e-12)
	near(t, water.Coefficient(1), 1.1, 0)
	near(t, water.Coefficient(-0.2), 0.002, 1e-12)
}

func TestWater(t *testing.T) {
	d := water.Drip{Emitters: 1, Flow: 2, Efficiency: 0.9}
	n, err := water.Water(6, 0.3, 0.6, 2.5, 1.2, d)
	if err != nil {
		t.Fatal(err)
	}
	near(t, n.Kc, 0.512, 1e-12)
	near(t, n.ETc, 3.072, 1e-12)
	near(t, n.Given, 3.072*0.6, 1e-12)
	near(t, n.PerVine, 3.072*0.6*3, 1e-12)
	near(t, n.Hours, 3.072*0.6*3/0.9/2, 1e-12)
}

func TestWaterRefuses(t *testing.T) {
	d := water.Drip{Emitters: 1, Flow: 2, Efficiency: 0.9}
	cases := []struct {
		et0, shade, share, row, vine float64
		d                            water.Drip
		want                         string
	}{
		{-1, 0.3, 1, 2, 1, d, "reference"},
		{5, 2, 1, 2, 1, d, "shade"},
		{5, 0.3, 2, 2, 1, d, "giving"},
		{5, 0.3, 1, 0, 1, d, "spacing"},
		{5, 0.3, 1, 2, 1, water.Drip{Emitters: 1, Flow: 2, Efficiency: 1.2}, "drip system"},
	}
	for _, c := range cases {
		if _, err := water.Water(c.et0, c.shade, c.share, c.row, c.vine, c.d); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}
