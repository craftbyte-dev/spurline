package vineyard

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Event is one thing that happened to a block.
type Event struct {
	Date time.Time
	Kind string // planted, spray, estimate or harvest
	Text string
}

// History lists everything the record holds of a block in date order: its planting, each
// spray, estimate and harvest, between two dates if they are not zero.
func (v Vineyard) History(b Block, from, until time.Time) []Event {
	var out []Event
	add := func(d time.Time, kind, text string) {
		if (!from.IsZero() && d.Before(from)) || (!until.IsZero() && d.After(until)) {
			return
		}
		out = append(out, Event{d, kind, text})
	}
	add(time.Date(b.Planted, 1, 1, 0, 0, 0, 0, time.UTC), "planted",
		fmt.Sprintf("%d vines of %s on %s, %s", b.Vines, b.Variety, b.Rootstock, b.Trellis))
	for _, s := range b.Sprays {
		p, _ := v.Product(s.Product)
		text := fmt.Sprintf("%s at %g", p.Name, s.Rate)
		if p.Unit != "" {
			text += " " + p.Unit + "/ha"
		}
		if p.Target != "" {
			text += " against " + p.Target
		}
		if s.Note != "" {
			text += "; " + s.Note
		}
		add(s.Date.Time, "spray", text)
	}
	for _, e := range b.Estimates {
		add(e.Date.Time, "estimate", fmt.Sprintf("%.1f t", e.Tonnes))
	}
	for _, h := range b.Harvests {
		var parts []string
		parts = append(parts, fmt.Sprintf("%.1f t", h.Tonnes))
		if h.Brix > 0 {
			parts = append(parts, fmt.Sprintf("%.1f Brix", h.Brix))
		}
		if h.Acid > 0 {
			parts = append(parts, fmt.Sprintf("%.1f g/L acid", h.Acid))
		}
		if h.PH > 0 {
			parts = append(parts, fmt.Sprintf("pH %.2f", h.PH))
		}
		if h.Buyer != "" {
			parts = append(parts, "to "+h.Buyer)
		}
		add(h.Date.Time, "harvest", strings.Join(parts, ", "))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}
