// Package properties_test holds laws that must hold over many random inputs, across the
// packages, where a single example could pass by luck.
package properties_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/block"
	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/frost"
	"github.com/craftbyte-dev/spurline/must"
	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/water"
)

func rng(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed*7+1)) }

func between(r *rand.Rand, lo, hi float64) float64 { return lo + r.Float64()*(hi-lo) }

func TestGravityRisesWithSugar(t *testing.T) {
	r := rng(1)
	for i := 0; i < 2000; i++ {
		a, b := between(r, -5, 40), between(r, -5, 40)
		if a < b && must.GravityOf(a) >= must.GravityOf(b) {
			t.Fatalf("gravity at %v not below %v", a, b)
		}
	}
}

func TestChaptalisingReachesItsTarget(t *testing.T) {
	r := rng(2)
	none, _ := must.ZoneNamed("none")
	for i := 0; i < 500; i++ {
		litres := between(r, 100, 50000)
		start := must.Sugar{Brix: between(r, 14, 21)}
		p, _ := must.PotentialOf(start, must.NonSugarSolids, must.SugarPerDegree)
		target := between(r, p.Alcohol+0.2, 15.5)
		c, err := must.Chaptalise(litres, start, target, none)
		if err != nil {
			t.Fatal(err)
		}
		sugar := (p.Sugar*litres + c.Sucrose*1000*must.SucroseInversion) / c.Volume
		if math.Abs(sugar/must.SugarPerDegree-target) > 1e-9 {
			t.Fatalf("%v L at %v Brix to %v: made %v", litres, start.Brix, target, sugar/must.SugarPerDegree)
		}
	}
}

func TestWaterAndBlendsKeepTheSolids(t *testing.T) {
	r := rng(3)
	for i := 0; i < 500; i++ {
		litres := between(r, 100, 20000)
		from := must.Sugar{Brix: between(r, 22, 32)}
		to := must.Sugar{Brix: between(r, 15, from.Brix-0.1)}
		d, err := must.WaterBack(litres, from, to)
		if err != nil {
			t.Fatal(err)
		}
		before := litres * must.GravityOf(from.Brix) * from.Brix
		after := d.Volume * must.GravityOf(to.Brix) * to.Brix
		if math.Abs(before-after) > 1e-6*before {
			t.Fatalf("solids %v became %v", before, after)
		}
		lots := []must.Lot{
			{Litres: between(r, 10, 5000), Sugar: must.Sugar{Brix: between(r, 18, 28)}, Acid: between(r, 4, 9)},
			{Litres: between(r, 10, 5000), Sugar: must.Sugar{Brix: between(r, 18, 28)}, Acid: between(r, 4, 9)},
		}
		b, _ := must.Blend(lots)
		lo := math.Min(lots[0].Sugar.Brix, lots[1].Sugar.Brix)
		hi := math.Max(lots[0].Sugar.Brix, lots[1].Sugar.Brix)
		if b.Sugar.Brix < lo-1e-9 || b.Sugar.Brix > hi+1e-9 {
			t.Fatalf("a blend of %v and %v came to %v", lo, hi, b.Sugar.Brix)
		}
	}
}

func TestQuantitiesRoundTrip(t *testing.T) {
	r := rng(4)
	for i := 0; i < 2000; i++ {
		kind := units.Kind(r.IntN(11))
		names := units.Names(kind)
		unit := names[r.IntN(len(names))]
		v := between(r, -1000, 1000)
		text := fmt.Sprintf("%.6f %s", v, unit)
		base, err := units.Parse(text, kind)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		back, _ := units.In(base, kind, unit)
		if math.Abs(back-v) > 1e-6*math.Max(1, math.Abs(v)) {
			t.Fatalf("%q came back as %v", text, back)
		}
	}
}

// rotate turns a polygon about the origin by degrees clockwise, as a bearing turns.
func rotate(p block.Polygon, deg float64) block.Polygon {
	a := deg * math.Pi / 180
	out := make(block.Polygon, len(p))
	for i, c := range p {
		out[i] = block.Point{X: c.X*math.Cos(a) + c.Y*math.Sin(a), Y: -c.X*math.Sin(a) + c.Y*math.Cos(a)}
	}
	return out
}

func TestATurnedRectangleLaysLikeTheRectangle(t *testing.T) {
	r := rng(5)
	for i := 0; i < 200; i++ {
		length, width := between(r, 60, 400), between(r, 30, 300)
		s := block.Spacing{Row: between(r, 1.8, 3.5), Vine: between(r, 0.8, 2)}
		o := block.DefaultOptions(s)
		rect, err := block.Rectangle(length, width, s, o)
		if err != nil {
			continue
		}
		bearing := between(r, 0, 179)
		p := rotate(block.Polygon{{X: 0, Y: 0}, {X: width, Y: 0}, {X: width, Y: length}, {X: 0, Y: length}}, bearing)
		laid, err := block.Lay(p, bearing, s, o)
		if err != nil {
			t.Fatal(err)
		}
		// floating point may lose or gain the last row at an edge, never more
		if d := len(laid.Rows) - len(rect.Rows); d < -1 || d > 1 {
			t.Fatalf("%v by %v on %v: %d rows against %d", length, width, bearing, len(laid.Rows), len(rect.Rows))
		}
		if math.Abs(laid.Gross-rect.Gross) > 1e-6*rect.Gross {
			t.Fatal("area changes on turning")
		}
	}
}

func TestSineDegreeDaysNeverFallBelowTheAverage(t *testing.T) {
	r := rng(6)
	for i := 0; i < 5000; i++ {
		lo := between(r, -10, 30)
		d := climate.Day{Min: lo, Max: lo + between(r, 0, 25)}
		cut := 0.0
		if r.IntN(2) == 0 {
			cut = 30
		}
		s := climate.DegreeDays(d, 10, cut, climate.Sine)
		a := climate.DegreeDays(d, 10, cut, climate.Average)
		if s < a-1e-9 && cut == 0 {
			t.Fatalf("%+v: sine %v below average %v", d, s, a)
		}
		if s < 0 || math.IsNaN(s) {
			t.Fatalf("%+v: %v", d, s)
		}
	}
}

func TestTheWaterBalanceBalances(t *testing.T) {
	r := rng(7)
	for trial := 0; trial < 50; trial++ {
		var b strings.Builder
		b.WriteString("date,min,max,rain\n")
		for i := 1; i <= 30; i++ {
			lo := between(r, 8, 18)
			rain := 0.0
			if r.IntN(5) == 0 {
				rain = between(r, 0, 40)
			}
			fmt.Fprintf(&b, "2024-06-%02d,%.1f,%.1f,%.1f\n", i, lo, lo+between(r, 6, 16), rain)
		}
		rec, err := climate.Read(strings.NewReader(b.String()))
		if err != nil {
			t.Fatal(err)
		}
		soil := water.Soil{Available: between(r, 80, 220), Roots: between(r, 0.5, 1.5), Readily: 0.45, Start: between(r, 0, 0.6)}
		p := water.Policy{Trigger: 0.5, Refill: 0.2}
		bal, err := water.Run(rec.Days, 44, 0, func(climate.Day) float64 { return between(r, 0.3, 0.8) }, soil, p)
		if err != nil {
			t.Fatal(err)
		}
		used := 0.0
		for _, d := range bal.Days {
			used += d.Use
			if d.Depletion < -1e-9 || d.Depletion > bal.Store+1e-9 || d.Stress < 0 || d.Stress > 1 {
				t.Fatalf("day %+v", d)
			}
		}
		start := soil.Start * bal.Store
		end := bal.Days[len(bal.Days)-1].Depletion
		// what was used less what came in, plus what drained, is the change in depletion,
		// unless the store ran dry and use was cut off at empty
		if end < bal.Store-1e-9 && math.Abs(start+used-bal.Irrigated-bal.Rain+bal.Drained-end) > 1e-6 {
			t.Fatalf("does not balance: start %v used %v in %v drained %v end %v", start, used, bal.Irrigated+bal.Rain, bal.Drained, end)
		}
	}
}

func TestColderKillsMore(t *testing.T) {
	for _, s := range frost.Stages {
		prev := -1.0
		for c := 5.0; c >= -30; c -= 0.25 {
			k := s.Kill(c)
			if k < prev || k < 0 || k > 1 {
				t.Fatalf("%s at %v: %v after %v", s.Name, c, k, prev)
			}
			prev = k
		}
	}
}
