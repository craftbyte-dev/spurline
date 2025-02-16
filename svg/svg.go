// Package svg writes the drawings spurline makes: curves of a season's heat and of ripening
// fruit, plans of a block's rows, and maps of a vineyard.
package svg

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
)

// Doc is an SVG drawing being built.
type Doc struct {
	W, H float64
	b    strings.Builder
}

// New starts a drawing of the given size in pixels, on a pale ground.
func New(w, h float64) *Doc {
	d := &Doc{W: w, H: h}
	fmt.Fprintf(&d.b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" font-family="sans-serif" font-size="12">`+"\n",
		num(w), num(h), num(w), num(h))
	fmt.Fprintf(&d.b, `<rect width="%s" height="%s" fill="#fafaf5"/>`+"\n", num(w), num(h))
	return d
}

// num writes a coordinate to two decimals without trailing zeros.
func num(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

// Style is how a shape is drawn.
type Style struct {
	Stroke string
	Width  float64
	Fill   string
	Dash   string
}

func (s Style) attrs() string {
	stroke, fill := s.Stroke, s.Fill
	if stroke == "" {
		stroke = "none"
	}
	if fill == "" {
		fill = "none"
	}
	out := fmt.Sprintf(` stroke="%s" fill="%s"`, stroke, fill)
	if s.Width > 0 {
		out += fmt.Sprintf(` stroke-width="%s"`, num(s.Width))
	}
	if s.Dash != "" {
		out += fmt.Sprintf(` stroke-dasharray="%s"`, s.Dash)
	}
	return out
}

// Line draws a straight line.
func (d *Doc) Line(x1, y1, x2, y2 float64, s Style) {
	fmt.Fprintf(&d.b, `<line x1="%s" y1="%s" x2="%s" y2="%s"%s/>`+"\n", num(x1), num(y1), num(x2), num(y2), s.attrs())
}

// Rect draws a rectangle from its top left corner.
func (d *Doc) Rect(x, y, w, h float64, s Style) {
	fmt.Fprintf(&d.b, `<rect x="%s" y="%s" width="%s" height="%s"%s/>`+"\n", num(x), num(y),
		num(math.Max(0, w)), num(math.Max(0, h)), s.attrs())
}

// Circle draws a circle.
func (d *Doc) Circle(cx, cy, r float64, s Style) {
	fmt.Fprintf(&d.b, `<circle cx="%s" cy="%s" r="%s"%s/>`+"\n", num(cx), num(cy), num(r), s.attrs())
}

// Poly draws a polyline, or a closed polygon when closed is set.
func (d *Doc) Poly(xs, ys []float64, closed bool, s Style) {
	pts := make([]string, len(xs))
	for i := range xs {
		pts[i] = num(xs[i]) + "," + num(ys[i])
	}
	tag := "polyline"
	if closed {
		tag = "polygon"
	}
	fmt.Fprintf(&d.b, `<%s points="%s"%s/>`+"\n", tag, strings.Join(pts, " "), s.attrs())
}

// Text writes a label; anchor is start, middle or end.
func (d *Doc) Text(x, y float64, anchor, text string) {
	fmt.Fprintf(&d.b, `<text x="%s" y="%s" text-anchor="%s">%s</text>`+"\n", num(x), num(y), anchor,
		html.EscapeString(text))
}

// Title writes a heading in bold at the top left.
func (d *Doc) Title(text string) {
	fmt.Fprintf(&d.b, `<text x="16" y="22" font-size="15" font-weight="bold">%s</text>`+"\n", html.EscapeString(text))
}

// String closes the drawing and returns it.
func (d *Doc) String() string { return d.b.String() + "</svg>\n" }

// Nice is a round step for axis ticks that gives about n ticks over a span.
func Nice(span float64, n int) float64 {
	if !(span > 0) || n < 1 || math.IsInf(span, 0) {
		return 1
	}
	raw := span / float64(n)
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 2.5, 5} {
		if m*mag >= raw*(1-1e-12) {
			return m * mag
		}
	}
	return 10 * mag
}

// Chart is a plotting area within a drawing, with data ranges mapped to it.
type Chart struct {
	Doc                    *Doc
	Left, Top, Width, High float64 // the plotting area in pixels
	X0, X1, Y0, Y1         float64 // the data it shows
}

// Axes draws a chart's frame, grid and labels. The data ranges are widened to whole
// ticks.
func Axes(d *Doc, left, top, width, high, x0, x1, y0, y1 float64, xlabel, ylabel string) *Chart {
	if !(x1 > x0) {
		x1 = x0 + 1
	}
	if !(y1 > y0) {
		y1 = y0 + 1
	}
	xs, ys := Nice(x1-x0, 8), Nice(y1-y0, 6)
	c := &Chart{Doc: d, Left: left, Top: top, Width: width, High: high,
		X0: math.Floor(x0/xs+1e-9) * xs, X1: math.Ceil(x1/xs-1e-9) * xs,
		Y0: math.Floor(y0/ys+1e-9) * ys, Y1: math.Ceil(y1/ys-1e-9) * ys}
	grid := Style{Stroke: "#dfe3d6", Width: 1}
	for x := c.X0; x <= c.X1+xs/1e6; x += xs {
		d.Line(c.X(x), top, c.X(x), top+high, grid)
		d.Text(c.X(x), top+high+15, "middle", Label(x, xs))
	}
	for y := c.Y0; y <= c.Y1+ys/1e6; y += ys {
		d.Line(left, c.Y(y), left+width, c.Y(y), grid)
		d.Text(left-6, c.Y(y)+4, "end", Label(y, ys))
	}
	d.Rect(left, top, width, high, Style{Stroke: "#33402b", Width: 1})
	d.Text(left+width/2, top+high+34, "middle", xlabel)
	d.Text(left, top-8, "start", ylabel)
	return c
}

// Label writes a tick value to as many decimals as its step needs.
func Label(v, step float64) string {
	decimals := 0
	for decimals < 4 {
		scaled := step * math.Pow(10, float64(decimals))
		if math.Abs(scaled-math.Round(scaled)) < 1e-9*math.Max(1, scaled) {
			break
		}
		decimals++
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		return strings.TrimPrefix(s, "-")
	}
	return s
}

// X maps a data value to a pixel across the chart.
func (c *Chart) X(v float64) float64 { return c.Left + (v-c.X0)/(c.X1-c.X0)*c.Width }

// Y maps a data value to a pixel up the chart.
func (c *Chart) Y(v float64) float64 { return c.Top + c.High - (v-c.Y0)/(c.Y1-c.Y0)*c.High }

// Series draws a line through data points, as many as have both an x and a y.
func (c *Chart) Series(xs, ys []float64, s Style) {
	n := min(len(xs), len(ys))
	px := make([]float64, n)
	py := make([]float64, n)
	for i := 0; i < n; i++ {
		px[i], py[i] = c.X(xs[i]), c.Y(ys[i])
	}
	c.Doc.Poly(px, py, false, s)
}
