package canopy_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/canopy"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func good() canopy.Canopy {
	return canopy.Canopy{Shoots: 18, Leaves: 14, LeafArea: 130, Laterals: 0.3, Height: 1.1, Width: 0.45, Gaps: 0.3}
}

func TestLeafAndSurface(t *testing.T) {
	c := good()
	// 18 shoots, 14 leaves of 130 cm2, three tenths more in laterals
	near(t, c.Leaf(), 18*14*130*1.3/1e4, 1e-12)
	near(t, c.ShootsPerMetre(1.2), 15, 1e-12)
	// both faces and the top over 4167 m of row a hectare
	near(t, c.Surface(2.4), 2.65*1e4/2.4, 1e-9)
}

func TestABalancedCanopyHasNoFindings(t *testing.T) {
	b, err := good().Weigh(3.5, 2.4, 1.2)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Findings) != 0 {
		t.Fatalf("got %v", b.Findings)
	}
	near(t, b.LeafPerKg, good().Leaf()/3.5, 1e-12)
	if b.SurfacePerKg < canopy.MinSurfKg || b.SurfacePerKg > canopy.MaxSurfKg {
		t.Fatalf("surface a kg %v", b.SurfacePerKg)
	}
	near(t, b.Shade, 1.1/1.95, 1e-12)
}

func TestFindings(t *testing.T) {
	cases := []struct {
		change func(*canopy.Canopy)
		crop   float64
		row    float64
		want   string
	}{
		{func(c *canopy.Canopy) { c.Shoots = 30 }, 3.5, 2.4, "crowded: 25 shoots"},
		{func(c *canopy.Canopy) { c.Shoots = 10 }, 2, 2.4, "sparse"},
		{func(c *canopy.Canopy) {}, 8, 2.4, "overcropped"},
		{func(c *canopy.Canopy) {}, 1, 2.4, "undercropped"},
		{func(c *canopy.Canopy) { c.Height = 2 }, 3.5, 2.4, "tall for the alley"},
		{func(c *canopy.Canopy) {}, 3.5, 1.6, "tight for machinery"},
		{func(c *canopy.Canopy) { c.Gaps = 0.05 }, 3.5, 2.4, "dense: 5% gaps"},
		{func(c *canopy.Canopy) { c.Gaps = 0.6 }, 3.5, 2.4, "sunburn"},
	}
	for _, k := range cases {
		c := good()
		k.change(&c)
		b, err := c.Weigh(k.crop, k.row, 1.2)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(b.Findings, "; "), k.want) {
			t.Fatalf("want %q in %v", k.want, b.Findings)
		}
	}
}

func TestWeighRefuses(t *testing.T) {
	cases := []struct {
		change func(*canopy.Canopy)
		crop   float64
		row    float64
		want   string
	}{
		{func(c *canopy.Canopy) { c.Shoots = 0 }, 3, 2.4, "shoots"},
		{func(c *canopy.Canopy) { c.Leaves = 50 }, 3, 2.4, "leaves"},
		{func(c *canopy.Canopy) { c.LeafArea = 5 }, 3, 2.4, "leaf of"},
		{func(c *canopy.Canopy) { c.Laterals = 3 }, 3, 2.4, "laterals"},
		{func(c *canopy.Canopy) { c.Height = 0 }, 3, 2.4, "canopy"},
		{func(c *canopy.Canopy) { c.Gaps = 1 }, 3, 2.4, "gaps"},
		{func(c *canopy.Canopy) {}, 0, 2.4, "crop"},
		{func(c *canopy.Canopy) {}, 3, 0.4, "no alley"},
	}
	for _, k := range cases {
		c := good()
		k.change(&c)
		if _, err := c.Weigh(k.crop, k.row, 1.2); err == nil || !strings.Contains(err.Error(), k.want) {
			t.Fatalf("got %v, want %q", err, k.want)
		}
	}
}

func TestLeafAreaFromLength(t *testing.T) {
	// a 10 cm vein, a mid sized leaf of about 160 cm2
	near(t, canopy.LeafAreaFromLength(10), 162, 1e-9)
	if canopy.LeafAreaFromLength(0) != 0 || canopy.LeafAreaFromLength(0.5) != 0 {
		t.Fatal("no leaf has no area")
	}
	if canopy.LeafAreaFromLength(14) <= canopy.LeafAreaFromLength(12) {
		t.Fatal("longer veins, bigger leaves")
	}
}
