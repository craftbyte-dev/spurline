package crop

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

// SampleSize is the vines to count for the mean to fall within the margin, a share, of the
// truth nineteen times in twenty, for counts that vary by the coefficient given. It is the
// least n for which Student's t at n less one, times the coefficient over the root of n,
// comes within the margin.
func SampleSize(cv, margin float64) (int, error) {
	if cv <= 0 || cv > 3 {
		return 0, fmt.Errorf("a coefficient of variation of %g is outside 0 to 3", cv)
	}
	if margin <= 0 || margin >= 1 {
		return 0, fmt.Errorf("a margin of %g is outside 0 to 1", margin)
	}
	for n := 2; n <= 100000; n++ {
		if T95(n-1)*cv/math.Sqrt(float64(n)) <= margin {
			return n, nil
		}
	}
	return 0, fmt.Errorf("no sample of a reasonable size reaches a margin of %g", margin)
}

// Vine is a place in the block: a row and the vine's number along it, both from one.
type Vine struct{ Row, Position int }

// Pick chooses n vines to count, spread across the rows: the rows are taken at even steps
// across the block, each with a vine at random along it, keeping clear of the vines at the
// row ends, which grow unlike the rest. The same seed always picks the same vines.
func Pick(vinesPerRow []int, n, skipEnds int, seed uint64) ([]Vine, error) {
	if len(vinesPerRow) == 0 {
		return nil, fmt.Errorf("the block has no rows")
	}
	if skipEnds < 0 {
		return nil, fmt.Errorf("skip %d vines at the ends", skipEnds)
	}
	var usable []int
	room := 0
	for i, v := range vinesPerRow {
		if v-2*skipEnds > 0 {
			usable = append(usable, i)
			room += v - 2*skipEnds
		}
	}
	if n < 1 || n > room {
		return nil, fmt.Errorf("cannot pick %d vines from the %d away from the row ends", n, room)
	}
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	taken := map[Vine]bool{}
	used := map[int]int{}
	var out []Vine
	for j := 0; j < n; j++ {
		// rows at an even stride across the block, or round and round when there are more
		// vines to pick than rows; a full row hands its pick to the next with room
		at := j % len(usable)
		if n < len(usable) {
			at = j * len(usable) / n
		}
		k := usable[at]
		for used[k] >= vinesPerRow[k]-2*skipEnds {
			at = (at + 1) % len(usable)
			k = usable[at]
		}
		span := vinesPerRow[k] - 2*skipEnds
		for {
			v := Vine{Row: k + 1, Position: skipEnds + 1 + r.IntN(span)}
			if !taken[v] {
				taken[v] = true
				used[k]++
				out = append(out, v)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Row != out[j].Row {
			return out[i].Row < out[j].Row
		}
		return out[i].Position < out[j].Position
	})
	return out, nil
}
