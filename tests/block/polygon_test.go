package block_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/block"
)

func TestParsePolygon(t *testing.T) {
	p, err := block.ParsePolygon("0,0  100,0 100,50\n0,50")
	if err != nil {
		t.Fatal(err)
	}
	near(t, p.Area(), 5000, 1e-9)
	near(t, p.Perimeter(), 300, 1e-9)
	cases := []struct{ text, want string }{
		{"0,0 1,1", "at least three corners"},
		{"0,0 10,0 20,0", "no area"},
		{"0,0 x,1 2,2", "not two numbers"},
		{"0,0 1 2,2", "not x,y"},
		{"0,0 30,10 30,0 0,20", "crosses itself"},
		{"0,0 100,100 70,0 40,40 0,100", "crosses itself"}, // touches itself at 40,40
		{"0,0 100,0 555555550,200", "more than a block's 5000"},
	}
	for _, c := range cases {
		_, err := block.ParsePolygon(c.text)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v", c.text, err)
		}
	}
	cw, _ := block.ParsePolygon("0,0 0,50 100,50 100,0")
	near(t, cw.Area(), -5000, 1e-9)
}

func TestLayMatchesTheRectangle(t *testing.T) {
	s := block.Spacing{Row: 2.5, Vine: 1}
	o := block.DefaultOptions(s)
	rect, _ := block.Rectangle(212, 105, s, o)
	p, _ := block.ParsePolygon("0,0 105,0 105,212 0,212")
	laid, err := block.Lay(p, 0, s, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.Rows) != len(rect.Rows) || laid.Vines != rect.Vines || laid.LinePosts != rect.LinePosts {
		t.Fatalf("rows %d vs %d, vines %d vs %d", len(laid.Rows), len(rect.Rows), laid.Vines, rect.Vines)
	}
	near(t, laid.Gross, rect.Gross, 1e-9)
	r := laid.Rows[0]
	near(t, r.A.X, 2.5, 1e-9)
	near(t, r.A.Y, 6, 1e-9)
	near(t, r.B.Y, 206, 1e-9)
	if rect.Rows[3].A.X != 10 || rect.Rows[3].B.Y != 206 {
		t.Fatalf("rectangle rows know their place: %+v", rect.Rows[3])
	}
}

func TestLayAcrossTheBlock(t *testing.T) {
	s := block.Spacing{Row: 2.5, Vine: 1}
	o := block.DefaultOptions(s)
	p, _ := block.ParsePolygon("0,0 105,0 105,212 0,212")
	laid, err := block.Lay(p, 90, s, o)
	if err != nil {
		t.Fatal(err)
	}
	// east west rows: 212 m less two margins across, 105 m less two headlands along
	if len(laid.Rows) != 83 || math.Abs(laid.Rows[0].Length-93) > 1e-9 {
		t.Fatalf("rows %d of %v", len(laid.Rows), laid.Rows[0].Length)
	}
	if laid.Bearing != 90 {
		t.Fatal("bearing kept")
	}
}

func TestLayATriangleShortensRows(t *testing.T) {
	s := block.Spacing{Row: 3, Vine: 1.5}
	o := block.DefaultOptions(s)
	p, _ := block.ParsePolygon("0,0 120,0 0,200")
	l, err := block.Lay(p, 0, s, o)
	if err != nil {
		t.Fatal(err)
	}
	first, last := l.Rows[0], l.Rows[len(l.Rows)-1]
	if !(first.Length > last.Length) {
		t.Fatal("rows shorten toward the point")
	}
	if last.Length < block.MinRow {
		t.Fatal("rows shorter than the least are dropped")
	}
	if l.Share() >= 1 || l.Share() < 0.6 {
		t.Fatalf("share %v", l.Share())
	}
	if len(l.Boundary) != 3 {
		t.Fatal("the boundary is kept")
	}
}

func TestLayABlockWithABay(t *testing.T) {
	// a U shaped block: rows running north are cut in two by the bay
	p, _ := block.ParsePolygon("0,0 100,0 100,100 60,100 60,40 40,40 40,100 0,100")
	s := block.Spacing{Row: 2.5, Vine: 1}
	o := block.Options{Headland: 0, Margin: 0, EndGap: 0.5, PostEvery: 5}
	l, err := block.Lay(p, 0, s, o)
	if err != nil {
		t.Fatal(err)
	}
	full, short := 0, 0
	for _, r := range l.Rows {
		switch {
		case math.Abs(r.Length-100) < 1e-6:
			full++
		case math.Abs(r.Length-40) < 1e-6:
			short++
		}
	}
	if full == 0 || short == 0 {
		t.Fatalf("full %d short %d", full, short)
	}
}

func TestLayRefuses(t *testing.T) {
	p, _ := block.ParsePolygon("0,0 105,0 105,212 0,212")
	s := block.Spacing{Row: 2.5, Vine: 1}
	o := block.DefaultOptions(s)
	if _, err := block.Lay(p, 180, s, o); err == nil || !strings.Contains(err.Error(), "bearing") {
		t.Fatalf("got %v", err)
	}
	if _, err := block.Lay(block.Polygon{{X: 0, Y: 0}}, 0, s, o); err == nil {
		t.Fatal("no block")
	}
	if _, err := block.Lay(p, 0, block.Spacing{Row: 9, Vine: 1}, o); err == nil {
		t.Fatal("bad spacing")
	}
	if _, err := block.Lay(p, 0, s, block.Options{PostEvery: 99}); err == nil {
		t.Fatal("bad options")
	}
	tiny, _ := block.ParsePolygon("0,0 15,0 15,15 0,15")
	if _, err := block.Lay(tiny, 0, s, o); err == nil || !strings.Contains(err.Error(), "no row") {
		t.Fatalf("got %v", err)
	}
}
