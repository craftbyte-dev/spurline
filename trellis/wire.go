package trellis

import (
	"fmt"
	"math"
)

// Gravity is the pull of the earth, m/s2.
const Gravity = 9.80665

// Strand is a length of wire as strung: what it is, how thick, the bays it spans between
// line posts, and the tension it was strung to on a day of a given temperature.
type Strand struct {
	Material Material
	Diameter float64 // mm
	Span     float64 // between line posts, m
	Tension  float64 // as strung, N
	At       float64 // the temperature it was strung at, C
}

// Area is the wire's cross section, mm2.
func (s Strand) Area() float64 { return math.Pi * s.Diameter * s.Diameter / 4 }

// Breaking is the load that breaks the wire, N.
func (s Strand) Breaking() float64 { return s.Material.Strength * s.Area() }

// Weight is the wire's own weight, N for each metre.
func (s Strand) Weight() float64 { return s.Material.Density * s.Area() * 1e-6 * Gravity }

// Check refuses a strand no vineyard would string.
func (s Strand) Check() error {
	switch {
	case s.Diameter < 1.6 || s.Diameter > 5:
		return fmt.Errorf("a wire of %.2f mm is outside the 1.6 to 5 mm used on trellises", s.Diameter)
	case s.Span < 2 || s.Span > 12:
		return fmt.Errorf("line posts %.1f m apart are outside 2 to 12 m", s.Span)
	case s.Tension <= 0 || s.Tension >= s.Breaking():
		return fmt.Errorf("a stringing tension of %.0f N is outside 0 to the wire's %.0f N breaking load", s.Tension, s.Breaking())
	case s.At < -30 || s.At > 50:
		return fmt.Errorf("strung at %.0f C is outside -30 to 50", s.At)
	}
	return nil
}

// State is a strand under a load on a day.
type State struct {
	Load    float64 // on each metre, N, the wire's own weight included
	Tension float64 // N
	Sag     float64 // at mid span, m
	Factor  float64 // the breaking load over the tension
}

// Sag is the mid span sag of a wire at a tension under a load on each metre, by the
// parabola a taut wire makes.
func Sag(load, span, tension float64) float64 { return load * span * span / (8 * tension) }

// Under works out the strand's tension and sag carrying a load on each metre, N, on a day
// at the given temperature. A loaded wire sags, which asks for more length; it finds it by
// stretching, which raises the tension until the stretch and the sag agree. Heat lengthens
// the wire and slackens it; cold shortens and tightens it.
func (s Strand) Under(load, celsius float64) (State, error) {
	if err := s.Check(); err != nil {
		return State{}, err
	}
	if load < 0 {
		return State{}, fmt.Errorf("a load of %.1f N a metre is less than none", load)
	}
	ea := s.Material.Modulus * 1000 * s.Area() // N
	w0 := s.Weight()
	w := w0 + load
	slack0 := 8 * math.Pow(Sag(w0, s.Span, s.Tension), 2) / (3 * s.Span * s.Span)
	heat := s.Material.Expansion * (celsius - s.At)
	gap := func(t float64) float64 {
		slack := 8 * math.Pow(Sag(w, s.Span, t), 2) / (3 * s.Span * s.Span)
		return (t-s.Tension)/ea + heat - (slack - slack0)
	}
	lo, hi := 1e-3, s.Breaking()*20
	if gap(hi) < 0 {
		return State{}, fmt.Errorf("no tension holds that load")
	}
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if gap(mid) < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	t := (lo + hi) / 2
	return State{Load: w, Tension: t, Sag: Sag(w, s.Span, t), Factor: s.Breaking() / t}, nil
}

// CropLoad is the load on each metre of a fruiting wire from crop, canopy and the cordon's
// wood, N. Crop is kg a vine at vines the given distance apart.
func CropLoad(cropPerVine, vineSpacing, canopyPerMetre, woodPerMetre float64) float64 {
	return (cropPerVine/vineSpacing + canopyPerMetre + woodPerMetre) * Gravity
}

// Usual stringing tensions: high tensile wire is pulled to about 1.1 kN, a quarter or less
// of its breaking load, and checked again each winter.
const (
	StringingTension = 1100.0 // N
	SafeFactor       = 2.5    // a working tension below the breaking load by at least this
)
