package nutrition_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/nutrition"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func need(ns []nutrition.Need, n string) nutrition.Need {
	for _, x := range ns {
		if x.Nutrient == n {
			return x
		}
	}
	return nutrition.Need{}
}

func TestPlanWithoutPetioles(t *testing.T) {
	ns, err := nutrition.Plan(8, false, nutrition.Judgement{})
	if err != nil {
		t.Fatal(err)
	}
	if len(ns) != 4 {
		t.Fatalf("got %d", len(ns))
	}
	n := need(ns, "N")
	near(t, n.Removed, 13.6, 1e-12)
	near(t, n.Apply, 27.2, 1e-12)
	k := need(ns, "K")
	near(t, k.Apply, 8*2.6/0.6, 1e-12)
	with, _ := nutrition.Plan(8, true, nutrition.Judgement{})
	near(t, need(with, "N").Removed, 21.6, 1e-12)
}

func TestPlanFollowsThePetioles(t *testing.T) {
	j, _ := nutrition.Judge("bloom", map[string]float64{"N": 1.0, "K": 1.3, "Mg": 0.6})
	ns, _ := nutrition.Plan(10, false, j)
	near(t, need(ns, "N").Factor, 1.5, 0)
	near(t, need(ns, "K").Factor, 1.2, 0)
	near(t, need(ns, "Mg").Factor, 0, 0)
	near(t, need(ns, "Mg").Apply, 0, 0)
	near(t, need(ns, "P").Factor, 1, 0)
	if _, err := nutrition.Plan(-1, false, j); err == nil {
		t.Fatal("a negative crop")
	}
}

func TestProductsAndDoses(t *testing.T) {
	u, err := nutrition.ProductNamed(" Urea ")
	if err != nil || u.Label != "46-0-0" {
		t.Fatalf("got %+v %v", u, err)
	}
	d, err := nutrition.Dose(u, "N", 23)
	if err != nil {
		t.Fatal(err)
	}
	near(t, d, 50, 1e-9)
	sop, _ := nutrition.ProductNamed("potassium sulfate")
	d, _ = nutrition.Dose(sop, "K", 41.5)
	// 0-0-50 holds 41.5 percent potassium as the element
	near(t, d, 100, 0.02)
	if _, err := nutrition.Dose(u, "K", 1); err == nil || !strings.Contains(err.Error(), "supplies no K") {
		t.Fatalf("got %v", err)
	}
	if _, err := nutrition.ProductNamed("compost"); err == nil || !strings.Contains(err.Error(), "ammonium sulfate") {
		t.Fatalf("got %v", err)
	}
	for k, p := range nutrition.Products {
		for n, c := range p.Content {
			if c <= 0 || c >= 1 {
				t.Fatalf("%s: %s %v", k, n, c)
			}
		}
	}
}
