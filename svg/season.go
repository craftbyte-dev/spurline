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

// Season draws series against the date, with the first of each month marked along the
// bottom, upright lines for dated events and level lines for thresholds.
func Season(title, ylabel string, dates []time.Time, series []Series, marks []Mark, bands []Band) string {
	const width, left, right, top, high = 820.0, 70.0, 170.0, 50.0, 320.0
	height := top + high + 40 + 16*float64(len(series))
	d := New(width, height)
	d.Title(title)
	if len(dates) == 0 {
		d.Text(width/2, height/2, "middle", "nothing to draw")
		return d.String()
	}
	start := dates[0]
	day := func(t time.Time) float64 { return t.Sub(start).Hours() / 24 }
	x1 := day(dates[len(dates)-1])
	y0, y1 := math.Inf(1), math.Inf(-1)
	for _, s := range series {
		for _, y := range s.Y {
			y0, y1 = math.Min(y0, y), math.Max(y1, y)
		}
	}
	if math.IsInf(y0, 1) {
		y0, y1 = 0, 1
	}
	// a threshold just past the data is worth the room to show it; one far past is not
	reach := y1 + 0.2*math.Max(y1-y0, 1)
	for _, b := range bands {
		if b.Y <= reach {
			y1 = math.Max(y1, b.Y)
		}
	}
	ys := Nice(y1-y0, 6)
	c := &Chart{Doc: d, Left: left, Top: top, Width: width - left - right, High: high,
		X0: 0, X1: math.Max(x1, 1), Y0: math.Floor(y0/ys+1e-9) * ys, Y1: math.Ceil(y1/ys-1e-9) * ys}
	grid := Style{Stroke: "#dfe3d6", Width: 1}
	for y := c.Y0; y <= c.Y1+ys/1e6; y += ys {
		d.Line(left, c.Y(y), left+c.Width, c.Y(y), grid)
		d.Text(left-6, c.Y(y)+4, "end", Label(y, ys))
	}
	for m := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC); !m.After(dates[len(dates)-1]); m = m.AddDate(0, 1, 0) {
		if m.Before(start) {
			continue
		}
		x := c.X(day(m))
		d.Line(x, top, x, top+high, grid)
		d.Text(x+3, top+high+15, "start", m.Format("Jan"))
	}
	d.Rect(left, top, c.Width, high, Style{Stroke: "#33402b", Width: 1})
	d.Text(left, top-8, "start", ylabel)
	for _, b := range bands {
		if b.Y < c.Y0 || b.Y > c.Y1 {
			continue
		}
		d.Line(left, c.Y(b.Y), left+c.Width, c.Y(b.Y), Style{Stroke: "#8a8a7a", Width: 1, Dash: "6 4"})
		d.Text(left+c.Width+4, c.Y(b.Y)+4, "start", b.Label)
	}
	for _, m := range marks {
		x := day(m.Date)
		if x < 0 || x > c.X1 {
			continue
		}
		d.Line(c.X(x), top, c.X(x), top+high, Style{Stroke: "#6b2e5f", Width: 1, Dash: "2 3"})
		d.Text(c.X(x)+3, top+12, "start", m.Label)
	}
	for j, s := range series {
		colour := s.Colour
		if colour == "" {
			colour = Palette[j%len(Palette)]
		}
		xs := make([]float64, len(s.Y))
		for i := range s.Y {
			if i < len(dates) {
				xs[i] = day(dates[i])
			}
		}
		c.Series(xs[:min(len(xs), len(dates))], s.Y, Style{Stroke: colour, Width: 2})
		ly := top + high + 36 + float64(j)*16
		d.Line(left, ly-4, left+24, ly-4, Style{Stroke: colour, Width: 3})
		d.Text(left+30, ly, "start", s.Name)
	}
	return d.String()
}
