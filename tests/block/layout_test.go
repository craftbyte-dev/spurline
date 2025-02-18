package block_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/block"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDensity(t *testing.T) {
	near(t, block.Spacing{Row: 2.5, Vine: 1}.Density(), 4000, 1e-9)
	near(t, block.Spacing{Row: 1, Vine: 1}.Density(), 10000, 1e-9)
	near(t, block.Spacing{Row: 3.6, Vine: 1.8}.Density(), 1543.2, 0.1)
}

func TestRowOf(t *testing.T) {
	s := block.Spacing{Row: 2.4, Vine: 1.2}
	o := block.DefaultOptions(s)
	r := block.RowOf(100, s, o)
	// 97.6 m between the first and last vine positions takes 82 vines
	if r.Vines != 82 {
		t.Fatalf("vines %d", r.Vines)
	}
	// bays of 6 m: 17 over 100 m, so 16 line posts
	if r.LinePosts != 16 {
		t.Fatalf("line posts %d", r.LinePosts)
	}
	if got := block.RowOf(2, s, o); got.Vines != 0 {
		t.Fatal("a row shorter than its end gaps takes no vines")
	}
	// a row of exactly whole bays needs no extra post
	exact := block.RowOf(60, s, o)
	if exact.LinePosts != 9 {
		t.Fatalf("got %d", exact.LinePosts)
	}
}

func TestRectangle(t *testing.T) {
	s := block.Spacing{Row: 2.5, Vine: 1}
	l, err := block.Rectangle(212, 105, s, block.DefaultOptions(s))
	if err != nil {
		t.Fatal(err)
	}
	// 100 m across after a row's margin each side: 41 rows of 200 m
	if len(l.Rows) != 41 || l.Rows[0].Length != 200 {
		t.Fatalf("rows %d of %v", len(l.Rows), l.Rows[0].Length)
	}
	if l.Rows[0].Vines != 199 || l.Vines != 41*199 {
		t.Fatalf("vines %d", l.Vines)
	}
	if l.EndPosts != 82 || l.LinePosts != 41*39 {
		t.Fatalf("posts %d %d", l.EndPosts, l.LinePosts)
	}
	near(t, l.RowMetres, 8200, 1e-9)
	near(t, l.Planted, 20500, 1e-9)
	near(t, l.Gross, 22260, 1e-9)
	near(t, l.Share(), 20500.0/22260, 1e-12)
	near(t, l.Density(), 41*199/2.05, 1e-6)
}

func TestRectangleOptions(t *testing.T) {
	s := block.Spacing{Row: 2, Vine: 1}
	o := block.Options{Headland: 0, Margin: 0, EndGap: 0, PostEvery: 4}
	l, err := block.Rectangle(100, 10, s, o)
	if err != nil {
		t.Fatal(err)
	}
	// rows on both edges: 6 rows, 101 vines each from end to end
	if len(l.Rows) != 6 || l.Rows[0].Vines != 101 || l.Rows[0].LinePosts != 24 {
		t.Fatalf("got %+v", l.Rows[0])
	}
}

func TestRectangleRefuses(t *testing.T) {
	s := block.Spacing{Row: 2.5, Vine: 1}
	o := block.DefaultOptions(s)
	cases := []struct {
		length, width float64
		s             block.Spacing
		o             block.Options
		want          string
	}{
		{100, 50, block.Spacing{Row: 0.5, Vine: 1}, o, "rows 0.50 m apart"},
		{100, 50, block.Spacing{Row: 2, Vine: 5}, o, "vines 5.00 m apart"},
		{0, 50, s, o, "outside what a block can be"},
		{9000, 50, s, o, "outside what a block can be"},
		{20, 50, s, o, "leaves no row"},
		{100, 2, s, o, "leaves no row"},
		{100, 50, s, block.Options{Headland: -1, PostEvery: 5}, "headland"},
		{100, 50, s, block.Options{Margin: 40, PostEvery: 5}, "margin"},
		{100, 50, s, block.Options{EndGap: 9, PostEvery: 5}, "gap"},
		{100, 50, s, block.Options{PostEvery: 0}, "line post every 0"},
	}
	for _, c := range cases {
		_, err := block.Rectangle(c.length, c.width, c.s, c.o)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}

func TestEmptyLayout(t *testing.T) {
	var l block.Layout
	if l.Density() != 0 || l.Share() != 0 {
		t.Fatal("an empty layout has no density or share")
	}
}
