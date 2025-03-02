// Package establish counts what planting a block takes: the vines and their stakes and
// guards, the posts, anchors and wire of the trellis, and the drip line that waters it.
package establish

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/spurline/block"
	"github.com/craftbyte-dev/spurline/trellis"
)

// Item is one line of a bill of materials.
type Item struct {
	Name     string
	Quantity float64
	Unit     string // vines, posts, m, coils and the like
	Note     string
}

// Options are the allowances a bill is made with.
type Options struct {
	Spares     float64 // extra vines for losses in the first year, a share
	TieOff     float64 // wire for tying off at each end of each strand, m
	Coil       float64 // wire on a coil, m
	Emitters   int     // drippers for each vine
	Anchors    bool    // one earth anchor at each end post
	Guards     bool    // a guard around each young vine
	DripSpare  float64 // extra drip line for the runs to the headland main, a share
	WireSpare  float64 // extra wire for joins and breaks, a share
	Assemblies string  // the end assembly the bill counts: anchor, strut or brace
}

// DefaultOptions are a twentieth spare vines, a metre and a half of wire to tie off each
// end, 650 m coils of 2.5 mm high tensile, one dripper a vine, anchored ends and guards.
func DefaultOptions() Options {
	return Options{Spares: 0.05, TieOff: 1.5, Coil: 650, Emitters: 1, Anchors: true, Guards: true,
		DripSpare: 0.03, WireSpare: 0.02, Assemblies: "anchor"}
}

// Bill counts what a layout takes on a training system.
func Bill(l block.Layout, s trellis.System, o Options) ([]Item, error) {
	if len(l.Rows) == 0 {
		return nil, fmt.Errorf("the layout has no rows")
	}
	if o.Spares < 0 || o.Spares > 0.5 || o.WireSpare < 0 || o.WireSpare > 0.5 || o.DripSpare < 0 || o.DripSpare > 0.5 {
		return nil, fmt.Errorf("allowances must lie between none and a half")
	}
	if o.Coil <= 0 || o.TieOff < 0 || o.Emitters < 0 {
		return nil, fmt.Errorf("coil, tie off and emitters must not be negative")
	}
	rows := float64(len(l.Rows))
	vines := float64(l.Vines)
	items := []Item{
		{"grafted vines", math.Ceil(vines * (1 + o.Spares)), "vines", fmt.Sprintf("%d planted and %.0f%% spare", l.Vines, o.Spares*100)},
	}
	if s.Name == "Bush" {
		items = append(items, Item{"stakes", vines, "stakes", "one for each vine"})
	} else {
		items = append(items,
			Item{"stakes", vines, "stakes", "one for each vine, to the fruiting wire"},
			Item{"end posts", float64(l.EndPosts), "posts", fmt.Sprintf("%.1f m above ground", s.Post+0.1)},
			Item{"line posts", float64(l.LinePosts), "posts", fmt.Sprintf("every %d vines, %.1f m above ground", l.Options.PostEvery, s.Post)},
		)
		switch o.Assemblies {
		case "anchor":
			if o.Anchors {
				items = append(items, Item{"earth anchors", float64(l.EndPosts), "anchors", "with a tie for each"})
			}
		case "strut":
			items = append(items, Item{"struts", float64(l.EndPosts), "struts", "inside each row end"})
		case "brace":
			items = append(items, Item{"brace rails", float64(l.EndPosts), "rails", "with a diagonal brace wire each"})
		default:
			return nil, fmt.Errorf("no end assembly %q", o.Assemblies)
		}
		strands := float64(s.Strands())
		wire := (l.RowMetres + 2*o.TieOff*rows) * strands * (1 + o.WireSpare)
		items = append(items,
			Item{"trellis wire", math.Ceil(wire), "m", fmt.Sprintf("%d strands on each row", s.Strands())},
			Item{"wire coils", math.Ceil(wire / o.Coil), "coils", fmt.Sprintf("of %.0f m", o.Coil)},
			Item{"wire tensioners", strands * rows, "tensioners", "one on each strand of each row"},
		)
		catch := 0
		for _, w := range s.Wires {
			if w.Role == "catch" || w.Role == "foliage" {
				catch += w.Count
			}
		}
		if catch > 0 {
			// the catch wires are held on clips at every line post
			items = append(items, Item{"wire clips", float64(catch * (l.LinePosts + l.EndPosts)), "clips", "for the catch and foliage wires"})
		}
	}
	if o.Guards {
		items = append(items, Item{"vine guards", vines, "guards", "against rabbits and herbicide"})
	}
	items = append(items, Item{"drip line", math.Ceil(l.RowMetres * (1 + o.DripSpare)), "m", "one lateral down each row"})
	if o.Emitters > 0 {
		items = append(items, Item{"drippers", vines * float64(o.Emitters), "drippers", fmt.Sprintf("%d for each vine", o.Emitters)})
	}
	return items, nil
}
