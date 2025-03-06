package svg

import (
	"fmt"
	"math"
)

// PlanRow is one row of a block plan, from end post to end post, m east and north.
type PlanRow struct {
	X1, Y1, X2, Y2 float64
}

// Plan draws a block from above: its boundary, each row, a north arrow and a scale bar,
// with north up the page.
func Plan(title string, boundary [][2]float64, rows []PlanRow, notes []string) string {
	const width, height, pad = 760.0, 640.0, 60.0
	d := New(width, height)
	d.Title(title)
	if len(boundary) < 3 {
		d.Text(width/2, height/2, "middle", "nothing to draw")
		return d.String()
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range boundary {
		x0, x1 = math.Min(x0, p[0]), math.Max(x1, p[0])
		y0, y1 = math.Min(y0, p[1]), math.Max(y1, p[1])
	}
	scale := math.Min((width-2*pad)/math.Max(x1-x0, 1), (height-2*pad-40)/math.Max(y1-y0, 1))
	px := func(x float64) float64 { return pad + (x-x0)*scale }
	py := func(y float64) float64 { return height - pad - 20 - (y-y0)*scale }
	xs := make([]float64, len(boundary))
	ys := make([]float64, len(boundary))
	for i, p := range boundary {
		xs[i], ys[i] = px(p[0]), py(p[1])
	}
	d.Poly(xs, ys, true, Style{Stroke: "#33402b", Width: 2, Fill: "#eef2e2"})
	for _, r := range rows {
		d.Line(px(r.X1), py(r.Y1), px(r.X2), py(r.Y2), Style{Stroke: "#5a7d2a", Width: math.Max(0.6, math.Min(2, scale*0.4))})
	}
	// north arrow at the top right
	ax, ay := width-pad+20, 70.0
	d.Poly([]float64{ax - 8, ax, ax + 8}, []float64{ay + 24, ay, ay + 24}, true, Style{Stroke: "#33402b", Fill: "#33402b"})
	d.Text(ax, ay+40, "middle", "N")
	// a scale bar of a round length
	bar := Nice((x1-x0)/4, 1)
	bx, by := pad, height-24.0
	d.Line(bx, by, bx+bar*scale, by, Style{Stroke: "#33402b", Width: 3})
	d.Text(bx+bar*scale/2, by-6, "middle", fmt.Sprintf("%s m", Label(bar, bar)))
	for i, n := range notes {
		d.Text(width-pad, height-24-float64(len(notes)-1-i)*16, "end", n)
	}
	return d.String()
}
