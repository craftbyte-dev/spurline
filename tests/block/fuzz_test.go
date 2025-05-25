package block_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/spurline/block"
)

// FuzzLay holds the corner reader and the row layer to never panicking, and every layout
// to rows of a row's worth with sensible counts.
func FuzzLay(f *testing.F) {
	f.Add("0,0 105,0 105,212 0,212", 0.0)
	f.Add("0,0 120,0 0,200", 37.5)
	f.Add("0,0 100,0 100,100 60,100 60,40 40,40 40,100 0,100", 90.0)
	f.Add("0,0 30,10 30,0 0,20", 10.0)
	f.Add("0,0 100,100 70,0 40,40 0,100", 107.0) // found by the fuzzer: a boundary touching itself
	f.Add("0,0 100,0 555555550,200", 16.3)       // and a sliver half a million kilometres long
	f.Fuzz(func(t *testing.T, corners string, bearing float64) {
		p, err := block.ParsePolygon(corners)
		if err != nil || math.Abs(p.Area()) > 1e7 {
			return
		}
		s := block.Spacing{Row: 2.5, Vine: 1}
		l, err := block.Lay(p, bearing, s, block.DefaultOptions(s))
		if err != nil {
			return
		}
		for _, r := range l.Rows {
			if r.Length < block.MinRow || r.Vines < 1 || r.LinePosts < 0 {
				t.Fatalf("row %+v", r)
			}
		}
		if l.Planted > l.Gross*1.5 || l.Vines <= 0 {
			t.Fatalf("planted %v of %v, %d vines", l.Planted, l.Gross, l.Vines)
		}
	})
}
