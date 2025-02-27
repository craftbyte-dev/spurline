package trellis

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Pull is the tension one wire puts on an end post, at its height.
type Pull struct {
	Height  float64 // m
	Tension float64 // N
}

// Assembly is how an end post is held against the wires' pull.
type Assembly struct {
	Kind string // anchor, strut or brace
	// For an anchor: the tie runs from the post at Height down to an anchor Reach out from
	// the post. For a strut: a timber from the post at Height down to the ground Reach back
	// inside the row. For an H brace: a rail at Height to the first line post Reach away,
	// with a diagonal brace wire.
	Height, Reach float64
}

// Load is what the wires ask of an end assembly.
type Load struct {
	Horizontal float64 // the sum of the wires' pull, N
	Moment     float64 // their turning moment about the post's foot, N m
	Effective  float64 // the height the pull acts at on average, m
	Member     float64 // the force in the tie, strut or brace wire, N
	Down       float64 // the force driving the post into the ground, N
}

// Bear works out the load an assembly carries for a set of wire pulls. Taking moments about
// the foot of the post, the member at its height must balance the wires at theirs; its
// slope then sets how much more than the horizontal it carries.
func (a Assembly) Bear(pulls []Pull) (Load, error) {
	if len(pulls) == 0 {
		return Load{}, fmt.Errorf("no wires pull on the post")
	}
	if a.Height <= 0 || a.Height > 3 || a.Reach <= 0 || a.Reach > 6 {
		return Load{}, fmt.Errorf("an assembly %.2f m high reaching %.2f m is outside what is built", a.Height, a.Reach)
	}
	var l Load
	for _, p := range pulls {
		if p.Tension < 0 || p.Height < 0 {
			return Load{}, fmt.Errorf("a wire at %.2f m pulling %.0f N", p.Height, p.Tension)
		}
		l.Horizontal += p.Tension
		l.Moment += p.Tension * p.Height
	}
	if l.Horizontal > 0 {
		l.Effective = l.Moment / l.Horizontal
	}
	slope := math.Atan2(a.Height, a.Reach)
	switch a.Kind {
	case "anchor", "strut":
		h := l.Moment / a.Height
		l.Member = h / math.Cos(slope)
		l.Down = h * math.Tan(slope)
		if a.Kind == "strut" {
			// a strut pushes the post up where a tie pulls it down
			l.Down = -l.Down
		}
	case "brace":
		// the rail carries the pull to the line post; the diagonal wire from the line post's
		// top to the end post's foot holds the pair square
		h := l.Moment / a.Height
		l.Member = h / math.Cos(slope)
		l.Down = 0
	default:
		return Load{}, fmt.Errorf("no assembly %q; use anchor, strut or brace", a.Kind)
	}
	return l, nil
}

// Anchor is a screw anchor with its holding in firm ground.
type Anchor struct {
	Name    string
	Holding float64 // N in firm ground
}

// Anchors are the screw anchors sold for vineyard end posts, smallest first.
var Anchors = []Anchor{
	{"75 mm disc", 6500}, {"100 mm disc", 10000}, {"125 mm disc", 14000}, {"150 mm disc", 18000},
	{"200 mm disc", 26000},
}

// Soils scale an anchor's holding from firm ground.
var Soils = map[string]float64{
	"firm": 1.0, "loam": 0.75, "gravel": 0.65, "sand": 0.5, "wet clay": 0.4,
}

// SoilNamed finds a soil's holding factor.
func SoilNamed(name string) (float64, error) {
	if f, ok := Soils[strings.ToLower(strings.TrimSpace(name))]; ok {
		return f, nil
	}
	var keys []string
	for k := range Soils {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return 0, fmt.Errorf("no soil %q; use one of %s", name, strings.Join(keys, ", "))
}

// AnchorFactor is the margin an anchor's holding should keep over its working load.
const AnchorFactor = 1.5

// ChooseAnchor picks the smallest anchor that holds a tie's load in the soil with the
// margin, and says whether any does.
func ChooseAnchor(tie float64, soil float64) (Anchor, bool) {
	for _, a := range Anchors {
		if a.Holding*soil >= tie*AnchorFactor {
			return a, true
		}
	}
	return Anchors[len(Anchors)-1], false
}
