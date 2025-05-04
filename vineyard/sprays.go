package vineyard

import (
	"sort"
	"time"
)

// Hold is what keeps a block from being picked or entered after a spray.
type Hold struct {
	Spray   Spray
	Product Product
	Until   time.Time // the first day it may be picked, or entered
}

// PickHolds lists the sprays whose pre harvest interval still runs on the given day: each
// spray holds the block until its date plus the product's interval.
func (v Vineyard) PickHolds(b Block, on time.Time) []Hold {
	var out []Hold
	for _, s := range b.Sprays {
		p, ok := v.Product(s.Product)
		if !ok || s.Date.After(on) {
			continue
		}
		until := s.Date.AddDate(0, 0, p.PHI)
		if on.Before(until) {
			out = append(out, Hold{Spray: s, Product: p, Until: until})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Until.After(out[j].Until) })
	return out
}

// EarliestPick is the first day after the last spray before the given day that every
// spray's interval allows the block to be picked.
func (v Vineyard) EarliestPick(b Block, on time.Time) time.Time {
	first := on
	for _, h := range v.PickHolds(b, on) {
		if h.Until.After(first) {
			first = h.Until
		}
	}
	return first
}

// EntryHold is the time after a spray, applied at the start of its day, until workers may
// enter the block without protective gear.
func (v Vineyard) EntryHold(s Spray) time.Time {
	p, _ := v.Product(s.Product)
	return s.Date.Add(time.Duration(p.REI * float64(time.Hour)))
}

// LastSpray is the block's latest spray on or before a day, and whether there is one.
func (b Block) LastSpray(on time.Time) (Spray, bool) {
	var last Spray
	found := false
	for _, s := range b.Sprays {
		if !s.Date.After(on) && (!found || s.Date.After(last.Date.Time)) {
			last, found = s, true
		}
	}
	return last, found
}
