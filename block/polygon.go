package block

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Point is a place in the block, m east and north of an origin.
type Point struct{ X, Y float64 }

// Polygon is a block's boundary, its corners in order around it.
type Polygon []Point

// ParsePolygon reads corners written as "x,y x,y ...", in metres east and north.
func ParsePolygon(text string) (Polygon, error) {
	var p Polygon
	for _, pair := range strings.Fields(text) {
		xs, ys, ok := strings.Cut(pair, ",")
		if !ok {
			return nil, fmt.Errorf("corner %q is not x,y", pair)
		}
		x, err1 := strconv.ParseFloat(xs, 64)
		y, err2 := strconv.ParseFloat(ys, 64)
		if err1 != nil || err2 != nil || math.IsInf(x, 0) || math.IsInf(y, 0) || math.IsNaN(x) || math.IsNaN(y) {
			return nil, fmt.Errorf("corner %q is not two numbers", pair)
		}
		p = append(p, Point{x, y})
	}
	return p, p.Check()
}

// MaxSpan is the farthest a block may stretch, m.
const MaxSpan = 5000.0

// Check refuses a boundary that encloses nothing, crosses itself or stretches past what a
// block can be.
func (p Polygon) Check() error {
	if len(p) < 3 {
		return fmt.Errorf("a block needs at least three corners, not %d", len(p))
	}
	if math.Abs(p.Area()) < 1 {
		return fmt.Errorf("the corners enclose no area")
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range p {
		x0, x1 = math.Min(x0, c.X), math.Max(x1, c.X)
		y0, y1 = math.Min(y0, c.Y), math.Max(y1, c.Y)
	}
	if x1-x0 > MaxSpan || y1-y0 > MaxSpan {
		return fmt.Errorf("the corners span %.0f by %.0f m, more than a block's %g", x1-x0, y1-y0, MaxSpan)
	}
	n := len(p)
	for i := 0; i < n; i++ {
		a, b := p[i], p[(i+1)%n]
		for j := i + 1; j < n; j++ {
			if j == i || (j+1)%n == i || j == (i+1)%n {
				continue
			}
			if crosses(a, b, p[j], p[(j+1)%n]) {
				return fmt.Errorf("the boundary crosses itself between corners %d and %d", i+1, j+1)
			}
		}
	}
	return nil
}

// crosses says whether two edges meet: crossing, or one touching the other, which for edges
// that are not neighbours makes the boundary touch itself.
func crosses(a, b, c, d Point) bool {
	o := func(p, q, r Point) float64 { return (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X) }
	on := func(p, q, r Point) bool {
		return math.Min(p.X, q.X) <= r.X && r.X <= math.Max(p.X, q.X) && math.Min(p.Y, q.Y) <= r.Y && r.Y <= math.Max(p.Y, q.Y)
	}
	d1, d2, d3, d4 := o(c, d, a), o(c, d, b), o(a, b, c), o(a, b, d)
	if ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) && ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0)) {
		return true
	}
	return d1 == 0 && on(c, d, a) || d2 == 0 && on(c, d, b) || d3 == 0 && on(a, b, c) || d4 == 0 && on(a, b, d)
}

// Area is the boundary's area by the shoelace formula, positive when the corners run
// anticlockwise, m2.
func (p Polygon) Area() float64 {
	s := 0.0
	for i := range p {
		a, b := p[i], p[(i+1)%len(p)]
		s += a.X*b.Y - b.X*a.Y
	}
	return s / 2
}

// Perimeter is the boundary's length, m, the run of a fence around the block.
func (p Polygon) Perimeter() float64 {
	s := 0.0
	for i := range p {
		a, b := p[i], p[(i+1)%len(p)]
		s += math.Hypot(b.X-a.X, b.Y-a.Y)
	}
	return s
}

// axes are the unit vectors along rows on a bearing, degrees clockwise from north, and
// across them.
func axes(bearing float64) (along, across Point) {
	r := bearing * math.Pi / 180
	return Point{math.Sin(r), math.Cos(r)}, Point{math.Cos(r), -math.Sin(r)}
}

func dot(a, b Point) float64 { return a.X*b.X + a.Y*b.Y }

// Lay lays rows on a bearing across a block of any shape. Each row line is cut where it
// meets the boundary, which may be several times in a block with a bay in it; each piece
// is shortened by the headland at both ends and kept if a row's worth remains.
func Lay(p Polygon, bearing float64, s Spacing, o Options) (Layout, error) {
	if err := p.Check(); err != nil {
		return Layout{}, err
	}
	if err := s.Check(); err != nil {
		return Layout{}, err
	}
	if err := o.check(); err != nil {
		return Layout{}, err
	}
	if bearing < 0 || bearing >= 180 {
		return Layout{}, fmt.Errorf("a row bearing of %g is outside 0 to 180 degrees", bearing)
	}
	along, across := axes(bearing)
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, c := range p {
		v := dot(c, across)
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	l := Layout{Spacing: s, Options: o, Gross: math.Abs(p.Area()), Bearing: bearing}
	for v := lo + o.Margin; v <= hi-o.Margin+1e-9; v += s.Row {
		var us []float64
		for i := range p {
			a, b := p[i], p[(i+1)%len(p)]
			va, vb := dot(a, across), dot(b, across)
			if va == vb || v < math.Min(va, vb) || v >= math.Max(va, vb) {
				continue
			}
			ua, ub := dot(a, along), dot(b, along)
			us = append(us, ua+(v-va)*(ub-ua)/(vb-va))
		}
		sort.Float64s(us)
		for i := 0; i+1 < len(us); i += 2 {
			u0, u1 := us[i]+o.Headland, us[i+1]-o.Headland
			if u1-u0 < MinRow {
				continue
			}
			r := RowOf(u1-u0, s, o)
			r.A = Point{along.X*u0 + across.X*v, along.Y*u0 + across.Y*v}
			r.B = Point{along.X*u1 + across.X*v, along.Y*u1 + across.Y*v}
			l.add(r)
		}
	}
	if len(l.Rows) == 0 {
		return Layout{}, fmt.Errorf("no row of %g m fits the block on a bearing of %g", MinRow, bearing)
	}
	l.Boundary = append(Polygon(nil), p...)
	return l, nil
}
