package svg

import (
	"math"
	"time"
)

// Mark is a dated event drawn as a labelled upright line across a season chart.
type Mark struct {
	Date  time.Time
	Label string
}

// Band is a level drawn as a labelled level line across a season chart.
type Band struct {
	Y     float64
	Label string
}

// SeasonPanel is one chart in a stack over a season, with its own axis.
type SeasonPanel struct {
	YLabel string
	Series []Series // Y only; each value goes with the date at the same place
	Bands  []Band
}

// Season draws series against the date, with the first of each month marked along the
// bottom, upright lines for dated events and level lines for thresholds.
func Season(title, ylabel string, dates []time.Time, series []Series, marks []Mark, bands []Band) string {
	return Stack(title, dates, []SeasonPanel{{YLabel: ylabel, Series: series, Bands: bands}}, marks)
}

// Stack draws panels one above another over the same run of dates, each with its own axis
// and legend, and the dated marks across them all.
func Stack(title string, dates []time.Time, panels []SeasonPanel, marks []Mark) string {
	const width, left, right, top, high, gap = 820.0, 70.0, 170.0, 50.0, 300.0, 70.0
	legend := 0
	for _, p := range panels {
		legend = max(legend, len(p.Series))
	}
	height := top + float64(len(panels))*(high+gap) - gap + 40 + 16*float64(legend)
	d := New(width, height)
	d.Title(title)
	if len(dates) == 0 || len(panels) == 0 {
		d.Text(width/2, height/2, "middle", "nothing to draw")
		return d.String()
	}
	start := dates[0]
	day := func(t time.Time) float64 { return t.Sub(start).Hours() / 24 }
	x1 := math.Max(day(dates[len(dates)-1]), 1)
	for i, p := range panels {
		ptop := top + float64(i)*(high+gap)
		seasonPanel(d, ptop, high, left, width-left-right, x1, dates, day, p, marks, i == len(panels)-1)
	}
	return d.String()
}

func seasonPanel(d *Doc, top, high, left, w, x1 float64, dates []time.Time, day func(time.Time) float64,
	p SeasonPanel, marks []Mark, last bool) {
	y0, y1 := math.Inf(1), math.Inf(-1)
	for _, s := range p.Series {
		for _, y := range s.Y {
			if !math.IsNaN(y) {
				y0, y1 = math.Min(y0, y), math.Max(y1, y)
			}
		}
	}
	if math.IsInf(y0, 1) {
		y0, y1 = 0, 1
	}
	// a threshold just past the data is worth the room to show it; one far past is not
	reach := y1 + 0.2*math.Max(y1-y0, 1)
	for _, b := range p.Bands {
		if b.Y <= reach {
			y1 = math.Max(y1, b.Y)
			y0 = math.Min(y0, b.Y)
		}
	}
	ys := Nice(y1-y0, 6)
	c := &Chart{Doc: d, Left: left, Top: top, Width: w, High: high,
		X0: 0, X1: x1, Y0: math.Floor(y0/ys+1e-9) * ys, Y1: math.Ceil(y1/ys-1e-9) * ys}
	if c.Y1 <= c.Y0 {
		c.Y1 = c.Y0 + ys
	}
	grid := Style{Stroke: "#dfe3d6", Width: 1}
	for y := c.Y0; y <= c.Y1+ys/1e6; y += ys {
		d.Line(left, c.Y(y), left+w, c.Y(y), grid)
		d.Text(left-6, c.Y(y)+4, "end", Label(y, ys))
	}
	start := dates[0]
	for m := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC); !m.After(dates[len(dates)-1]); m = m.AddDate(0, 1, 0) {
		if m.Before(start) {
			continue
		}
		x := c.X(day(m))
		d.Line(x, top, x, top+high, grid)
		d.Text(x+3, top+high+15, "start", m.Format("Jan"))
	}
	d.Rect(left, top, w, high, Style{Stroke: "#33402b", Width: 1})
	d.Text(left, top-8, "start", p.YLabel)
	for _, b := range p.Bands {
		if b.Y < c.Y0 || b.Y > c.Y1 {
			continue
		}
		d.Line(left, c.Y(b.Y), left+w, c.Y(b.Y), Style{Stroke: "#8a8a7a", Width: 1, Dash: "6 4"})
		d.Text(left+w+4, c.Y(b.Y)+4, "start", b.Label)
	}
	for _, m := range marks {
		x := day(m.Date)
		if x < 0 || x > c.X1 {
			continue
		}
		d.Line(c.X(x), top, c.X(x), top+high, Style{Stroke: "#6b2e5f", Width: 1, Dash: "2 3"})
		d.Text(c.X(x)+3, top+12, "start", m.Label)
	}
	for j, s := range p.Series {
		colour := s.Colour
		if colour == "" {
			colour = Palette[j%len(Palette)]
		}
		// a gap in the figures breaks the line rather than joining across it
		var xs, yv []float64
		flush := func() {
			if len(xs) > 0 {
				c.Series(xs, yv, Style{Stroke: colour, Width: 2})
				// samples taken now and then get a dot each; a daily record does not
				for i := 0; i < len(xs) && len(s.Y) <= 60; i++ {
					d.Circle(c.X(xs[i]), c.Y(yv[i]), 2.5, Style{Fill: colour})
				}
			}
			xs, yv = nil, nil
		}
		for i, y := range s.Y {
			if i >= len(dates) || math.IsNaN(y) {
				flush()
				continue
			}
			xs = append(xs, day(dates[i]))
			yv = append(yv, y)
		}
		flush()
		ly := top + high + 36 + float64(j)*16
		if !last {
			ly = top + 14 + float64(j)*16
			d.Line(left+w+8, ly-4, left+w+32, ly-4, Style{Stroke: colour, Width: 3})
			d.Text(left+w+38, ly, "start", s.Name)
			continue
		}
		d.Line(left, ly-4, left+24, ly-4, Style{Stroke: colour, Width: 3})
		d.Text(left+30, ly, "start", s.Name)
	}
}
