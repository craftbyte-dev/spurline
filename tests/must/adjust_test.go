package must_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/must"
)

func TestChaptaliseReachesTheTarget(t *testing.T) {
	z, _ := must.ZoneNamed("B")
	c, err := must.Chaptalise(1000, must.Sugar{Brix: 19}, 12.5, z)
	if err != nil {
		t.Fatal(err)
	}
	// the batch made up should hold the sugar for 12.5 percent
	start, _ := must.PotentialOf(must.Sugar{Brix: 19}, must.NonSugarSolids, must.SugarPerDegree)
	sugar := (start.Sugar*1000 + c.Sucrose*1000*must.SucroseInversion) / c.Volume
	near(t, sugar/must.SugarPerDegree, 12.5, 1e-9)
	near(t, c.Volume, 1000+c.Sucrose*must.SucroseVolume, 1e-9)
	// about 17 kg a thousand litres for each degree
	near(t, c.Sucrose/c.Raise, 17.5, 1)
	if !c.Allowed {
		t.Fatalf("a raise of %.2f is within zone B's two degrees", c.Raise)
	}
	c, _ = must.Chaptalise(1000, must.Sugar{Brix: 16}, 12.5, z)
	if c.Allowed {
		t.Fatalf("a raise of %.2f is past zone B's two degrees", c.Raise)
	}
	none, _ := must.ZoneNamed("none")
	if c, _ = must.Chaptalise(1000, must.Sugar{Brix: 16}, 12.5, none); !c.Allowed {
		t.Fatal("outside the rules any raise is allowed")
	}
}

func TestChaptaliseRefuses(t *testing.T) {
	z, _ := must.ZoneNamed("A")
	cases := []struct {
		litres, brix, target float64
		want                 string
	}{
		{0, 18, 12, "nothing to add"},
		{100, 24, 12, "already make"},
		{100, 18, 17, "past what a wine yeast"},
	}
	for _, c := range cases {
		_, err := must.Chaptalise(c.litres, must.Sugar{Brix: c.brix}, c.target, z)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}

func TestZoneNamed(t *testing.T) {
	for _, n := range []string{"a", "B", "C I", "ci", "CII", "c iii", "none"} {
		if _, err := must.ZoneNamed(n); err != nil {
			t.Fatalf("%q: %v", n, err)
		}
	}
	_, err := must.ZoneNamed("D")
	if err == nil || !strings.Contains(err.Error(), "a, b, ci, cii, ciii, none") {
		t.Fatalf("got %v", err)
	}
}

func TestWaterBackKeepsTheSolids(t *testing.T) {
	d, err := must.WaterBack(1000, must.Sugar{Brix: 28}, must.Sugar{Brix: 25})
	if err != nil {
		t.Fatal(err)
	}
	before := 1000 * must.GravityOf(28) * 0.28
	after := d.Volume * must.GravityOf(25) * 0.25
	near(t, after, before, 1e-6)
	// about 120 L of water a thousand to take three Brix off
	near(t, d.Water, 136, 8)
	near(t, d.Acid, 1000/d.Volume, 1e-12)
	if d.Acid >= 1 {
		t.Fatal("water thins the acid")
	}
	for _, c := range [][3]float64{{0, 28, 25}, {1000, 24, 25}, {1000, 24, 0}} {
		if _, err := must.WaterBack(c[0], must.Sugar{Brix: c[1]}, must.Sugar{Brix: c[2]}); err == nil {
			t.Fatalf("%v should be refused", c)
		}
	}
}

func TestAdjustAcid(t *testing.T) {
	a, err := must.AdjustAcid(2000, 5, 6.5, 3.7, "tartaric")
	if err != nil {
		t.Fatal(err)
	}
	near(t, a.Grams, 1.5, 1e-12)
	near(t, a.Total, 3, 1e-12)
	// about a tenth of a pH unit for each gram
	near(t, a.PH, 3.7-0.167, 0.01)
	m, _ := must.AdjustAcid(1000, 5, 6, 3.6, "malic")
	near(t, m.Grams, 0.893, 0.001) // lighter for each acid group, so less is needed
	c, _ := must.AdjustAcid(1000, 5, 6, 3.6, "citric")
	near(t, c.Grams, 0.853, 0.001)
	b, err := must.AdjustAcid(1000, 9, 8, 3.0, "bicarbonate")
	if err != nil {
		t.Fatal(err)
	}
	near(t, b.Grams, 1.334, 0.01)
	if b.PH <= 3.0 {
		t.Fatal("taking acid out raises the pH")
	}
	near(t, must.TartaricToSulfuric, 0.6535, 0.0002)
}

func TestAdjustAcidRefuses(t *testing.T) {
	cases := []struct {
		litres, from, to, pH float64
		product, want        string
	}{
		{0, 5, 6, 3.5, "tartaric", "nothing to correct"},
		{100, 0, 6, 3.5, "tartaric", "outside the 0 to 20"},
		{100, 5, 6, 5, "tartaric", "pH"},
		{100, 5, 6, 3.5, "vinegar", "no product"},
		{100, 5, 6, 3.5, "carbonate", "cannot raise"},
		{100, 6, 5, 3.5, "tartaric", "cannot lower"},
	}
	for _, c := range cases {
		_, err := must.AdjustAcid(c.litres, c.from, c.to, c.pH, c.product)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}

func TestBlend(t *testing.T) {
	got, err := must.Blend([]must.Lot{
		{Litres: 600, Sugar: must.Sugar{Brix: 26}, Acid: 5},
		{Litres: 400, Sugar: must.Sugar{Brix: 20}, Acid: 8},
	})
	if err != nil {
		t.Fatal(err)
	}
	near(t, got.Litres, 1000, 1e-12)
	near(t, got.Acid, 6.2, 1e-12)
	// near the volume weighted 23.6, a touch above for the heavier sweet lot
	if got.Sugar.Brix <= 23.6 || got.Sugar.Brix > 23.7 {
		t.Fatalf("got %v", got.Sugar.Brix)
	}
	same, _ := must.Blend([]must.Lot{{Litres: 10, Sugar: must.Sugar{Brix: 22}, Acid: 6}})
	near(t, same.Sugar.Brix, 22, 1e-12)
	if _, err := must.Blend(nil); err == nil {
		t.Fatal("an empty blend")
	}
	if _, err := must.Blend([]must.Lot{{Litres: -1}}); err == nil {
		t.Fatal("a lot with no volume")
	}
}
