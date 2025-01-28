package variety_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/variety"
)

func TestNamedFindsByNameAndAlias(t *testing.T) {
	cases := map[string]string{
		"Chardonnay":             "Chardonnay",
		"chardonnay":             "Chardonnay",
		"Spätburgunder":          "Pinot noir",
		"spatburgunder":          "Pinot noir",
		"Pinot-Noir":             "Pinot noir",
		"Shiraz":                 "Syrah",
		"Garnacha":               "Grenache",
		"Gewürztraminer":         "Gewurztraminer",
		"Grüner Veltliner":       "Gruner Veltliner",
		"Albariño":               "Albarino",
		"Mourvèdre":              "Mourvedre",
		"Muscat à petits grains": "Muscat blanc",
		"Primitivo":              "Zinfandel",
		"  Tinta Roriz ":         "Tempranillo",
		"Sémillon":               "Semillon",
	}
	for in, want := range cases {
		v, err := variety.Named(in)
		if err != nil || v.Name != want {
			t.Fatalf("%q: got %q %v, want %q", in, v.Name, err, want)
		}
	}
}

func TestNamedSuggestsNearMisses(t *testing.T) {
	_, err := variety.Named("cabernet")
	if err == nil || !strings.Contains(err.Error(), "Cabernet Sauvignon or Cabernet franc") &&
		!strings.Contains(err.Error(), "Cabernet franc or Cabernet Sauvignon") {
		t.Fatalf("got %v", err)
	}
	if _, err := variety.Named("Concord"); err == nil || !strings.Contains(err.Error(), "not") &&
		!strings.Contains(err.Error(), "no variety") {
		t.Fatalf("got %v", err)
	}
	if _, err := variety.Named(" - "); err == nil || !strings.Contains(err.Error(), "name a variety") {
		t.Fatalf("got %v", err)
	}
}

func TestEveryVarietyIsWhole(t *testing.T) {
	all := variety.All()
	if len(all) < 20 {
		t.Fatalf("only %d varieties", len(all))
	}
	seen := map[string]bool{}
	for i, v := range all {
		if i > 0 && all[i-1].Name >= v.Name {
			t.Fatalf("not in order at %s", v.Name)
		}
		if v.Colour != "red" && v.Colour != "white" {
			t.Fatalf("%s: colour %q", v.Name, v.Colour)
		}
		if !(v.Flowering < v.Veraison && v.Veraison < v.Ripe) {
			t.Fatalf("%s: stages out of order", v.Name)
		}
		if v.Flowering < 1000 || v.Ripe > 4500 {
			t.Fatalf("%s: heat sums out of range", v.Name)
		}
		if v.Berry <= 0.5 || v.Berry > 3 || v.Cluster < 50 || v.Cluster > 300 || v.Yield <= 0 {
			t.Fatalf("%s: berry, bunch or yield out of range", v.Name)
		}
		for _, d := range []int{v.Powdery, v.Downy, v.Botrytis} {
			if d < 1 || d > 5 {
				t.Fatalf("%s: disease rating %d", v.Name, d)
			}
		}
		for _, s := range []string{v.Budburst} {
			if s != "early" && s != "mid" && s != "late" {
				t.Fatalf("%s: budburst %q", v.Name, s)
			}
		}
		if v.Vigour != "low" && v.Vigour != "moderate" && v.Vigour != "high" {
			t.Fatalf("%s: vigour %q", v.Name, v.Vigour)
		}
		names := append([]string{v.Name}, v.Aliases...)
		for _, n := range names {
			k := strings.ToLower(n)
			if seen[k] {
				t.Fatalf("%q names two varieties", n)
			}
			seen[k] = true
			got, err := variety.Named(n)
			if err != nil || got.Name != v.Name {
				t.Fatalf("%q does not find %s", n, v.Name)
			}
		}
	}
}

func TestAllIsACopy(t *testing.T) {
	a := variety.All()
	a[0].Name = "changed"
	if variety.All()[0].Name == "changed" {
		t.Fatal("All must not hand out the catalogue itself")
	}
}

func TestLateVarietiesNeedMoreHeat(t *testing.T) {
	cab, _ := variety.Named("Cabernet Sauvignon")
	pinot, _ := variety.Named("Pinot noir")
	if cab.Ripe-pinot.Ripe < 250 {
		t.Fatalf("cabernet should need well over pinot's heat: %v %v", cab.Ripe, pinot.Ripe)
	}
}
