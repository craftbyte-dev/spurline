package trellis_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/trellis"
)

func TestNamed(t *testing.T) {
	cases := map[string]string{
		"vsp": "VSP", "Vertical Shoot Positioned": "VSP", "scott-henry": "Scott Henry", "Smart Dyson": "Smart-Dyson",
		"Geneva double curtain": "GDC", "u system": "Lyre", "sprawl": "High wire", "tendone": "Pergola",
		"gobelet": "Bush", "spur pruned cordon": "Cordon",
	}
	for in, want := range cases {
		s, err := trellis.Named(in)
		if err != nil || s.Name != want {
			t.Fatalf("%q: got %q %v", in, s.Name, err)
		}
	}
	_, err := trellis.Named("espalier")
	if err == nil || !strings.Contains(err.Error(), "Bush, Cordon, GDC") {
		t.Fatalf("got %v", err)
	}
}

func TestEverySystemIsWhole(t *testing.T) {
	all := trellis.All()
	if len(all) < 8 {
		t.Fatalf("only %d systems", len(all))
	}
	for _, s := range all {
		if s.Canopy <= 0 || s.Width <= 0 || s.MinRow < 1 || s.Curtains < 1 || s.Notes == "" {
			t.Fatalf("%s: incomplete %+v", s.Name, s)
		}
		if s.Name == "Bush" {
			if len(s.Wires) != 0 || s.Post != 0 || s.Strands() != 0 {
				t.Fatal("a bush vine has no trellis")
			}
			continue
		}
		carries := false
		for _, w := range s.Wires {
			if w.Height <= 0 || w.Height > s.Post+0.01 || w.Count < 1 {
				t.Fatalf("%s: wire %+v above a %v m post", s.Name, w, s.Post)
			}
			switch w.Role {
			case "cordon", "cane":
				carries = true
			case "catch", "foliage", "drip":
			default:
				t.Fatalf("%s: role %q", s.Name, w.Role)
			}
		}
		if !carries {
			t.Fatalf("%s carries no fruit", s.Name)
		}
	}
}

func TestStrands(t *testing.T) {
	vsp, _ := trellis.Named("VSP")
	if vsp.Strands() != 8 {
		t.Fatalf("VSP has a drip wire, a fruiting wire and three pairs: %d", vsp.Strands())
	}
	gdc, _ := trellis.Named("GDC")
	if gdc.Strands() != 3 {
		t.Fatalf("got %d", gdc.Strands())
	}
}

func TestMaterials(t *testing.T) {
	m, err := trellis.MaterialNamed(" High Tensile ")
	if err != nil || m.Strength != 1200 {
		t.Fatalf("got %+v %v", m, err)
	}
	_, err = trellis.MaterialNamed("copper")
	if err == nil || !strings.Contains(err.Error(), "high tensile, mild, stainless, zinc-al") {
		t.Fatalf("got %v", err)
	}
	for k, m := range trellis.Materials {
		if m.Strength <= 0 || m.Modulus <= 0 || m.Expansion <= 0 || m.Density <= 0 {
			t.Fatalf("%s incomplete", k)
		}
	}
	prev := 0.0
	for _, g := range trellis.Gauges {
		if g.Diameter <= prev {
			t.Fatal("gauges in order of size")
		}
		prev = g.Diameter
	}
}

func TestAllIsACopy(t *testing.T) {
	a := trellis.All()
	a[0].Name = "x"
	if trellis.All()[0].Name == "x" {
		t.Fatal("All hands out a copy")
	}
}
