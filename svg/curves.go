package svg

import "math"

// Series is one line on a chart.
type Series struct {
	Name   string
	Colour string
	X, Y   []float64
}

// Panel is one chart in a stack, all sharing the same run along the bottom.
type Panel struct {
	YLabel string
	Series []Series
}

// Palette is the colours series take in turn when they name none.
var Palette = []string{"#6b2e5f", "#5a7d2a", "#c48a1c", "#3d6b8c", "#a33b3b", "#7a6a3a", "#2f5f4f", "#8c5a9e"}

// Panels draws charts stacked one above another over a shared run of x, each with its own
// axis and a legend of its series down the right.
func Panels(title, xlabel string, panels []Panel) string {
	const width, left, right, gap, high = 820.0, 70.0, 170.0, 60.0, 220.0
	h := 50 + float64(len(panels))*(high+gap) + 10
	d := New(width, h)
	d.Title(title)
	x0, x1 := math.Inf(1), math.Inf(-1)
	for _, p := range panels {
		for _, s := range p.Series {
			for _, x := range s.X {
				x0, x1 = math.Min(x0, x), math.Max(x1, x)
			}
		}
	}
	if math.IsInf(x0, 1) {
		d.Text(width/2, h/2, "middle", "nothing to draw")
		return d.String()
	}
	for i, p := range panels {
		top := 50 + float64(i)*(high+gap)
		y0, y1 := math.Inf(1), math.Inf(-1)
		for _, s := range p.Series {
			for _, y := range s.Y {
				y0, y1 = math.Min(y0, y), math.Max(y1, y)
			}
		}
		if math.IsInf(y0, 1) {
			y0, y1 = 0, 1
		}
		label := ""
		if i == len(panels)-1 {
			label = xlabel
		}
		c := Axes(d, left, top, width-left-right, high, x0, x1, y0, y1, label, p.YLabel)
		for j, s := range p.Series {
			colour := s.Colour
			if colour == "" {
				colour = Palette[j%len(Palette)]
			}
			c.Series(s.X, s.Y, Style{Stroke: colour, Width: 2})
			ly := top + 14 + float64(j)*18
			d.Line(width-right+14, ly-4, width-right+38, ly-4, Style{Stroke: colour, Width: 3})
			d.Text(width-right+44, ly, "start", s.Name)
		}
	}
	return d.String()
}
