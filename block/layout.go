// Package block lays a vineyard block out: how many rows fit, how long each runs, how many
// vines and posts each takes, and what the planting comes to over the block.
//
// A row ends a headland short of the block's edge, the room a tractor needs to turn into
// the next row, and the first vine stands a little in from the end post so the end
// assembly can be built around it. Line posts carry the wires between the ends, one every
// few vines.
package block

import (
	"fmt"
	"math"
)

// Spacing is the distance between rows and between vines along a row, m.
type Spacing struct {
	Row, Vine float64
}

// Density is the vines a hectare at this spacing.
func (s Spacing) Density() float64 { return 10000 / (s.Row * s.Vine) }

// Check refuses a spacing no vineyard is planted at.
func (s Spacing) Check() error {
	switch {
	case s.Row < 0.8 || s.Row > 6:
		return fmt.Errorf("rows %.2f m apart are outside the 0.8 to 6 m vineyards are planted at", s.Row)
	case s.Vine < 0.5 || s.Vine > 4:
		return fmt.Errorf("vines %.2f m apart are outside the 0.5 to 4 m vineyards are planted at", s.Vine)
	}
	return nil
}

// Options are the margins and post spacing of a layout.
type Options struct {
	Headland  float64 // turning room at each end of the rows, m
	Margin    float64 // from the block's side edges to the outside rows, m
	EndGap    float64 // from an end post to the first vine, m
	PostEvery int     // vines between line posts
}

// DefaultOptions are a six metre headland, a margin of one row, a vine's gap at the ends
// and a line post every five vines.
func DefaultOptions(s Spacing) Options {
	return Options{Headland: 6, Margin: s.Row, EndGap: s.Vine, PostEvery: 5}
}

// Row is one row of a layout.
type Row struct {
	Length    float64 // end post to end post, m
	Vines     int
	LinePosts int
	A, B      Point // the end posts, where the layout knows them
}

// Layout is a block's planting.
type Layout struct {
	Spacing   Spacing
	Options   Options
	Rows      []Row
	Gross     float64 // the block's area, m2
	Planted   float64 // the area the rows stand on, a row's spacing wide, m2
	Vines     int
	EndPosts  int
	LinePosts int
	RowMetres float64 // the length of all rows together, m
	Bearing   float64 // the rows' bearing, degrees clockwise from north
	Boundary  Polygon // the block's edge
}

// Density is the vines on each hectare of the planted area.
func (l Layout) Density() float64 {
	if l.Planted == 0 {
		return 0
	}
	return float64(l.Vines) / l.Planted * 10000
}

// Share is the planted area as a share of the block.
func (l Layout) Share() float64 {
	if l.Gross == 0 {
		return 0
	}
	return l.Planted / l.Gross
}

func (o Options) check() error {
	switch {
	case o.Headland < 0 || o.Headland > 30:
		return fmt.Errorf("a headland of %.1f m is outside 0 to 30", o.Headland)
	case o.Margin < 0 || o.Margin > 30:
		return fmt.Errorf("a margin of %.1f m is outside 0 to 30", o.Margin)
	case o.EndGap < 0 || o.EndGap > 5:
		return fmt.Errorf("a gap of %.1f m at the row ends is outside 0 to 5", o.EndGap)
	case o.PostEvery < 1 || o.PostEvery > 20:
		return fmt.Errorf("a line post every %d vines is outside 1 to 20", o.PostEvery)
	}
	return nil
}

// RowOf plants one row between end posts the given distance apart.
func RowOf(length float64, s Spacing, o Options) Row {
	inner := length - 2*o.EndGap
	if inner < 0 {
		return Row{Length: length}
	}
	vines := int(math.Floor(inner/s.Vine+1e-9)) + 1
	bay := float64(o.PostEvery) * s.Vine
	bays := int(math.Ceil(length/bay - 1e-9))
	return Row{Length: length, Vines: vines, LinePosts: max(0, bays-1)}
}

// MinRow is the shortest row worth planting, m: anything shorter costs two end assemblies
// for a handful of vines.
const MinRow = 10.0

// Rectangle lays out a rectangular block: length along the rows, width across them.
func Rectangle(length, width float64, s Spacing, o Options) (Layout, error) {
	if err := s.Check(); err != nil {
		return Layout{}, err
	}
	if err := o.check(); err != nil {
		return Layout{}, err
	}
	if length <= 0 || width <= 0 || length > 5000 || width > 5000 {
		return Layout{}, fmt.Errorf("a block %.0f by %.0f m is outside what a block can be", length, width)
	}
	rowLen := length - 2*o.Headland
	across := width - 2*o.Margin
	if rowLen < MinRow || across < 0 {
		return Layout{}, fmt.Errorf("a block %.0f by %.0f m leaves no row of %g m after its headlands and margins", length, width, MinRow)
	}
	n := int(math.Floor(across/s.Row+1e-9)) + 1
	l := Layout{Spacing: s, Options: o, Gross: length * width,
		Boundary: Polygon{{0, 0}, {width, 0}, {width, length}, {0, length}}}
	for i := 0; i < n; i++ {
		r := RowOf(rowLen, s, o)
		x := o.Margin + float64(i)*s.Row
		r.A, r.B = Point{x, o.Headland}, Point{x, length - o.Headland}
		l.add(r)
	}
	return l, nil
}

func (l *Layout) add(r Row) {
	if r.Length < MinRow || r.Vines == 0 {
		return
	}
	l.Rows = append(l.Rows, r)
	l.Vines += r.Vines
	l.LinePosts += r.LinePosts
	l.EndPosts += 2
	l.RowMetres += r.Length
	l.Planted += r.Length * l.Spacing.Row
}
