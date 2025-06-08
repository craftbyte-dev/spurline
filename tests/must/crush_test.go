package must_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/must"
)

func TestCrushAWhite(t *testing.T) {
	s, err := must.StyleNamed("White")
	if err != nil {
		t.Fatal(err)
	}
	c, err := must.Crush(10, s, nil, 0.75)
	if err != nil {
		t.Fatal(err)
	}
	near(t, c.Juice, 7100, 1e-9)
	near(t, c.Wine, 7100*0.94, 1e-9)
	if c.Bottles != 8898 || c.Cases != 741 {
		t.Fatalf("got %d bottles, %d cases", c.Bottles, c.Cases)
	}
	if len(c.Fractions) != 3 || c.Fractions[2].Name != "hard press" || c.Fractions[2].Litres != 600 {
		t.Fatalf("got %+v", c.Fractions)
	}
}

func TestCrushKeepsOnlyTheFractionsNamed(t *testing.T) {
	s, _ := must.StyleNamed("sparkling")
	c, err := must.Crush(4, s, []string{" Cuvee "}, 0.75)
	if err != nil {
		t.Fatal(err)
	}
	near(t, c.Juice, 2000, 1e-9)
	if _, err := must.Crush(4, s, []string{"free run"}, 0.75); err == nil || !strings.Contains(err.Error(), "cuvee, taille") {
		t.Fatalf("got %v", err)
	}
	r, _ := must.StyleNamed("red")
	mag, _ := must.Crush(1, r, nil, 1.5)
	if mag.Bottles != 452 { // 730 L less seven percent in 1.5 L bottles
		t.Fatalf("magnums %d", mag.Bottles)
	}
}

func TestTonnesFor(t *testing.T) {
	s, _ := must.StyleNamed("red")
	tonnes := must.TonnesFor(1000, s, 0.75)
	c, _ := must.Crush(tonnes, s, nil, 0.75)
	if c.Cases < 999 || c.Cases > 1000 {
		t.Fatalf("got %d cases from %v t", c.Cases, tonnes)
	}
}

func TestCrushRefuses(t *testing.T) {
	s, _ := must.StyleNamed("rose")
	if _, err := must.Crush(0, s, nil, 0.75); err == nil {
		t.Fatal("no grapes")
	}
	if _, err := must.Crush(1, s, nil, 0); err == nil {
		t.Fatal("no bottle")
	}
	if _, err := must.StyleNamed("orange"); err == nil || !strings.Contains(err.Error(), "red, rose, sparkling, white") {
		t.Fatalf("got %v", err)
	}
}
