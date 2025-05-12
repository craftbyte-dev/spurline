package svg_test

import (
	"encoding/xml"
	"io"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/spurline/svg"
)

// wellFormed parses a drawing as XML and fails on any error.
func wellFormed(t *testing.T, doc string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(doc))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("not well formed: %v\n%s", err, doc)
		}
	}
}

func TestNice(t *testing.T) {
	cases := []struct {
		span float64
		n    int
		want float64
	}{
		{100, 5, 20}, {580, 8, 100}, {199.6, 6, 50}, {1, 4, 0.25}, {0.58, 8, 0.1}, {7, 7, 1},
		{0, 5, 1}, {-3, 5, 1}, {10, 0, 1}, {math.Inf(1), 3, 1},
	}
	for _, c := range cases {
		if got := svg.Nice(c.span, c.n); math.Abs(got-c.want) > 1e-12 {
			t.Fatalf("Nice(%v, %d) = %v, want %v", c.span, c.n, got, c.want)
		}
	}
}

func TestLabel(t *testing.T) {
	cases := []struct {
		v, step float64
		want    string
	}{{100, 20, "100"}, {0.25, 0.25, "0.25"}, {-0.0000001, 0.5, "0.0"}, {1.5, 0.5, "1.5"}}
	for _, c := range cases {
		if got := svg.Label(c.v, c.step); got != c.want {
			t.Fatalf("Label(%v, %v) = %q, want %q", c.v, c.step, got, c.want)
		}
	}
}

func TestPrimitives(t *testing.T) {
	d := svg.New(100, 50)
	d.Title("a <title> & more")
	d.Line(0, 0, 10, 10, svg.Style{Stroke: "red", Width: 1.5, Dash: "2 2"})
	d.Rect(1, 1, -5, 3, svg.Style{Fill: "blue"})
	d.Circle(5, 5, 2, svg.Style{})
	d.Poly([]float64{0, 1}, []float64{0, 1}, true, svg.Style{Stroke: "black"})
	d.Poly([]float64{0, 1}, []float64{0, 1}, false, svg.Style{Stroke: "black"})
	d.Text(1, 1, "middle", "x < y")
	out := d.String()
	wellFormed(t, out)
	for _, want := range []string{`width="100"`, `stroke-dasharray="2 2"`, `width="0"`, "<polygon", "<polyline",
		"a &lt;title&gt; &amp; more", "x &lt; y", `stroke-width="1.5"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("lacks %q:\n%s", want, out)
		}
	}
}

func TestAxesWidenToWholeTicks(t *testing.T) {
	d := svg.New(400, 300)
	c := svg.Axes(d, 50, 20, 300, 200, 0, 580, 0, 199.6, "dip", "litres")
	if c.X0 != 0 || c.X1 != 600 || c.Y1 != 200 {
		t.Fatalf("got %v %v %v", c.X0, c.X1, c.Y1)
	}
	if c.X(0) != 50 || c.X(600) != 350 || c.Y(0) != 220 || c.Y(200) != 20 {
		t.Fatal("mapping")
	}
	e := svg.Axes(svg.New(10, 10), 0, 0, 10, 10, 5, 5, 3, 2, "", "")
	if !(e.X1 > e.X0 && e.Y1 > e.Y0) {
		t.Fatal("an empty range must still make a chart")
	}
}

func TestPanels(t *testing.T) {
	years := []float64{0, 1, 2, 3}
	out := svg.Panels("a cask over three years", "years", []svg.Panel{
		{YLabel: "litres", Series: []svg.Series{{Name: "volume", X: years, Y: []float64{200, 196, 192, 188}}}},
		{YLabel: "index", Series: []svg.Series{
			{Name: "colour", X: years, Y: []float64{0, 40, 70, 90}},
			{Name: "tannin", Colour: "#123456", X: years, Y: []float64{0, 20, 30, 35}},
		}},
	})
	wellFormed(t, out)
	for _, want := range []string{"a cask over three years", "litres", "index", "volume", "colour", "tannin",
		"#123456", svg.Palette[0], "years"} {
		if !strings.Contains(out, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if n := strings.Count(out, "<polyline"); n != 3 {
		t.Fatalf("%d lines", n)
	}
	empty := svg.Panels("nothing", "x", nil)
	wellFormed(t, empty)
	if !strings.Contains(empty, "nothing to draw") {
		t.Fatal("empty")
	}
	flat := svg.Panels("flat", "x", []svg.Panel{{YLabel: "y", Series: []svg.Series{{Name: "a", X: []float64{1}}}}})
	wellFormed(t, flat)
}

func dates(from string, n int) []time.Time {
	t, _ := time.Parse("2006-01-02", from)
	out := make([]time.Time, n)
	for i := range out {
		out[i] = t.AddDate(0, 0, i)
	}
	return out
}

func TestSeasonChart(t *testing.T) {
	ds := dates("2024-04-01", 214)
	ys := make([]float64, len(ds))
	for i := range ys {
		ys[i] = float64(i) * 6
	}
	marks := []svg.Mark{{Date: ds[70], Label: "flowering"}, {Date: ds[0].AddDate(1, 0, 0), Label: "next year"}}
	bands := []svg.Band{{Y: 1111, Label: "Winkler Ib"}, {Y: 1389, Label: "Winkler II"}, {Y: 2222, Label: "Winkler V"}}
	doc := svg.Season("Carrow Hill, heat", "C days", ds, []svg.Series{{Name: "degree days", Y: ys}}, marks, bands)
	wellFormed(t, doc)
	for _, want := range []string{"Carrow Hill, heat", "C days", ">Apr<", ">Oct<", "flowering", "Winkler Ib",
		"Winkler II", "degree days", "polyline"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if strings.Contains(doc, "Winkler V") || strings.Contains(doc, "next year") {
		t.Fatal("a band far past the data and a mark past the season are left out")
	}
	if strings.Contains(doc, ">Mar<") {
		t.Fatal("months before the start are not drawn")
	}
}

func TestSeasonChartWithNothing(t *testing.T) {
	doc := svg.Season("empty", "y", nil, nil, nil, nil)
	wellFormed(t, doc)
	if !strings.Contains(doc, "nothing to draw") {
		t.Fatal(doc)
	}
	doc = svg.Season("flat", "y", dates("2024-06-01", 3), []svg.Series{{Name: "a", Colour: "#000"}}, nil, nil)
	wellFormed(t, doc)
	if !strings.Contains(doc, ">Jun<") {
		t.Fatal(doc)
	}
}

func TestPlan(t *testing.T) {
	boundary := [][2]float64{{0, 0}, {180, 0}, {195, 140}, {20, 160}}
	rows := []svg.PlanRow{{X1: 10, Y1: 6, X2: 30, Y2: 150}, {X1: 12.4, Y1: 6, X2: 32.4, Y2: 150}}
	doc := svg.Plan("Block 4", boundary, rows, []string{"76 rows", "8418 vines"})
	wellFormed(t, doc)
	for _, want := range []string{"Block 4", "<polygon", "<line", ">N<", "50 m", "76 rows", "8418 vines"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if strings.Count(doc, `stroke="#5a7d2a"`) != 2 {
		t.Fatal("one line a row")
	}
	empty := svg.Plan("none", nil, nil, nil)
	wellFormed(t, empty)
	if !strings.Contains(empty, "nothing to draw") {
		t.Fatal(empty)
	}
}

func TestStackBreaksLinesAtGaps(t *testing.T) {
	ds := dates("2024-08-26", 4)
	panels := []svg.SeasonPanel{
		{YLabel: "a", Series: []svg.Series{{Name: "brix", Y: []float64{15, 18, math.NaN(), 22}}}},
		{YLabel: "b", Series: []svg.Series{{Name: "mg", Y: []float64{150, 190, 230, 250}}}, Bands: []svg.Band{{Y: 260, Label: "top"}}},
	}
	doc := svg.Stack("two", ds, panels, []svg.Mark{{Date: ds[2], Label: "plateau"}})
	wellFormed(t, doc)
	// the first series breaks at its gap into two lines; the second is one
	if strings.Count(doc, "<polyline") != 3 {
		t.Fatalf("lines: %d", strings.Count(doc, "<polyline"))
	}
	if strings.Count(doc, "<circle") != 7 || strings.Count(doc, "plateau") != 2 || !strings.Contains(doc, ">top<") {
		t.Fatal(doc)
	}
	if !strings.Contains(svg.Stack("none", ds, nil, nil), "nothing to draw") {
		t.Fatal("no panels")
	}
	flat := svg.Stack("flat", ds, []svg.SeasonPanel{{Series: []svg.Series{{Y: []float64{5, 5, 5, 5}}}}}, nil)
	wellFormed(t, flat)
}

func TestMap(t *testing.T) {
	blocks := []svg.MapBlock{
		{ID: "B1", Label: "Chardonnay", Corners: [][2]float64{{0, 0}, {100, 0}, {100, 200}, {0, 200}}, Colour: "#ddeecc"},
		{ID: "B2", Corners: [][2]float64{{110, 0}, {200, 0}, {200, 200}, {110, 200}}, Colour: svg.Ramp(0.5)},
		{ID: "L1", Area: 8000, Colour: "#ccc"},
		{ID: "L2", Area: 100, Colour: "#ccc"},
	}
	doc := svg.Map("Carrow Hill", blocks, []svg.LegendItem{{Colour: "#ddeecc", Label: "Chardonnay"}})
	wellFormed(t, doc)
	for _, want := range []string{"Carrow Hill", ">B1<", ">Chardonnay<", ">B2<", "blocks without corners", ">L1<", ">L2<", " m<"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if strings.Count(doc, "<polygon") != 2 {
		t.Fatal("two placed blocks")
	}
	only := svg.Map("loose", blocks[2:], nil)
	wellFormed(t, only)
	if strings.Contains(only, "<polygon") || strings.Contains(only, " m<") {
		t.Fatal("no placed blocks, no scale")
	}
	if !strings.Contains(svg.Map("none", nil, nil), "nothing to draw") {
		t.Fatal("empty")
	}
}

func TestRamp(t *testing.T) {
	if svg.Ramp(0) != "#ebf2d6" || svg.Ramp(1) != "#2f5f2a" || svg.Ramp(-1) != svg.Ramp(0) || svg.Ramp(2) != svg.Ramp(1) {
		t.Fatal(svg.Ramp(0), svg.Ramp(1))
	}
}
