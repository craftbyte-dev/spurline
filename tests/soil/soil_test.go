package soil_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/soil"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestTextureClasses(t *testing.T) {
	cases := []struct {
		sand, silt, clay float64
		want             string
	}{
		{92, 5, 3, "sand"},
		{82, 12, 6, "loamy sand"},
		{65, 25, 10, "sandy loam"},
		{40, 40, 20, "loam"},
		{20, 65, 15, "silt loam"},
		{5, 88, 7, "silt"},
		{60, 13, 27, "sandy clay loam"},
		{32, 34, 34, "clay loam"},
		{10, 56, 34, "silty clay loam"},
		{50, 5, 45, "sandy clay"},
		{8, 46, 46, "silty clay"},
		{20, 20, 60, "clay"},
	}
	for _, c := range cases {
		a := soil.Analysis{Sand: c.sand, Silt: c.silt, Clay: c.clay}
		if got := a.Texture(); got != c.want {
			t.Fatalf("%v/%v/%v: got %s, want %s", c.sand, c.silt, c.clay, got, c.want)
		}
	}
}

func TestEveryPointOnTheTriangleHasAClass(t *testing.T) {
	seen := map[string]bool{}
	for sand := 0.0; sand <= 100; sand += 2 {
		for clay := 0.0; sand+clay <= 100; clay += 2 {
			seen[soil.Analysis{Sand: sand, Clay: clay, Silt: 100 - sand - clay}.Texture()] = true
		}
	}
	if len(seen) != 12 {
		t.Fatalf("the triangle has twelve classes, got %d: %v", len(seen), seen)
	}
}

func TestHoldMatchesSaxtonAndRawls(t *testing.T) {
	// a loam of 40 sand, 20 clay and 2.5 organic: field capacity near 0.28, wilting near 0.13
	w, err := soil.Analysis{Sand: 40, Silt: 40, Clay: 20, Organic: 2.5}.Hold()
	if err != nil {
		t.Fatal(err)
	}
	near(t, w.FieldCapacity, 0.28, 0.02)
	near(t, w.Wilting, 0.13, 0.02)
	near(t, w.Available, (w.FieldCapacity-w.Wilting)*1000, 1e-9)
	sand, _ := soil.Analysis{Sand: 90, Silt: 5, Clay: 5, Organic: 1}.Hold()
	silt, _ := soil.Analysis{Sand: 15, Silt: 70, Clay: 15, Organic: 2.5}.Hold()
	if !(sand.Available < w.Available && w.Available < silt.Available) {
		t.Fatalf("sand %v loam %v silt loam %v", sand.Available, w.Available, silt.Available)
	}
	stony, _ := soil.Analysis{Sand: 40, Silt: 40, Clay: 20, Organic: 2.5, Gravel: 40}.Hold()
	near(t, stony.Available, w.Available*0.6, 1e-9)
}

func TestCheckRefuses(t *testing.T) {
	cases := []struct {
		a    soil.Analysis
		want string
	}{
		{soil.Analysis{Sand: 50, Silt: 30, Clay: 30}, "make 110.0%"},
		{soil.Analysis{Sand: -5, Silt: 70, Clay: 35}, "each be 0 to 100"},
		{soil.Analysis{Sand: 40, Silt: 40, Clay: 20, Organic: 12}, "organic"},
		{soil.Analysis{Sand: 40, Silt: 40, Clay: 20, Gravel: 95}, "gravel"},
	}
	for _, c := range cases {
		if _, err := c.a.Hold(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.a, err)
		}
	}
}
