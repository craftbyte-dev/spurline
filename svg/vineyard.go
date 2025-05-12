package svg

import (
	"fmt"
	"math"
)

// MapBlock is one block on a vineyard map.
type MapBlock struct {
	ID      string
	Label   string       // a line under the id
	Corners [][2]float64 // m east and north; a tile sized by area is drawn when there are none
	Area    float64      // m2
	Colour  string
}

// LegendItem is one colour of a map's legend and what it means.
type LegendItem struct {
	Colour, Label string
}

// Map draws a vineyard from above: the blocks that have corners at their places, north up,
// and those that have none as tiles beneath, sized by their area, each coloured and named.
func Map(title string, blocks []MapBlock, legend []LegendItem) string {
	const width, pad = 820.0, 50.0
	var placed, loose []MapBlock
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, b := range blocks {
		if len(b.Corners) < 3 {
			loose = append(loose, b)
			continue
		}
		placed = append(placed, b)
		for _, c := range b.Corners {
			x0, x1 = math.Min(x0, c[0]), math.Max(x1, c[0])
			y0, y1 = math.Min(y0, c[1]), math.Max(y1, c[1])
		}
	}
	plan := 0.0
	scale := 1.0
	if len(placed) > 0 {
		scale = (width - 2*pad - 180) / math.Max(x1-x0, 1)
		plan = (y1 - y0) * scale
	}
	tiles := 0.0
	if len(loose) > 0 {
		tiles = 130
	}
	height := 60 + plan + tiles + 40
	d := New(width, math.Max(height, 200))
	d.Title(title)
	if len(blocks) == 0 {
		d.Text(width/2, 100, "middle", "nothing to draw")
		return d.String()
	}
	top := 50.0
	for _, b := range placed {
		xs := make([]float64, len(b.Corners))
		ys := make([]float64, len(b.Corners))
		var cx, cy float64
		for i, c := range b.Corners {
			xs[i] = pad + (c[0]-x0)*scale
			ys[i] = top + plan - (c[1]-y0)*scale
			cx += xs[i]
			cy += ys[i]
		}
		n := float64(len(b.Corners))
		d.Poly(xs, ys, true, Style{Stroke: "#33402b", Width: 1.5, Fill: b.Colour})
		d.Text(cx/n, cy/n, "middle", b.ID)
		if b.Label != "" {
			d.Text(cx/n, cy/n+15, "middle", b.Label)
		}
	}
	if len(loose) > 0 {
		x := pad
		ty := top + plan + 30
		d.Text(pad, ty-8, "start", "blocks without corners, sized by area:")
		biggest := 0.0
		for _, b := range loose {
			biggest = math.Max(biggest, b.Area)
		}
		for _, b := range loose {
			side := 90 * math.Sqrt(b.Area/math.Max(biggest, 1))
			side = math.Max(side, 24)
			d.Rect(x, ty, side, side, Style{Stroke: "#33402b", Width: 1.5, Fill: b.Colour})
			d.Text(x+side/2, ty+side/2+4, "middle", b.ID)
			x += side + 14
		}
	}
	for i, l := range legend {
		ly := 60 + float64(i)*20
		d.Rect(width-pad-160, ly-11, 14, 14, Style{Stroke: "#33402b", Width: 1, Fill: l.Colour})
		d.Text(width-pad-140, ly, "start", l.Label)
	}
	if len(placed) > 0 {
		bar := Nice((x1-x0)/4, 1)
		d.Line(pad, height-14, pad+bar*scale, height-14, Style{Stroke: "#33402b", Width: 3})
		d.Text(pad+bar*scale/2, height-20, "middle", fmt.Sprintf("%s m", Label(bar, bar)))
	}
	return d.String()
}

// Ramp is a colour between pale and deep green for a share from 0 to 1, for maps coloured
// by a quantity.
func Ramp(share float64) string {
	s := math.Max(0, math.Min(1, share))
	r := int(235 - s*(235-47))
	g := int(242 - s*(242-95))
	b := int(214 - s*(214-42))
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}
