// Package soil reads a vineyard soil from a laboratory's particle size analysis: its
// texture class on the USDA triangle, and the water it holds, by Saxton and Rawls's
// equations from sand, clay and organic matter.
//
// Water between field capacity, at 33 kPa of suction, and the permanent wilting point, at
// 1500 kPa, is what roots can take. Stones hold none, so a gravelly soil holds less in each
// metre by the share of its volume that is stone.
package soil

import (
	"fmt"
	"math"
)

// Analysis is a laboratory's figures for a soil.
type Analysis struct {
	Sand, Silt, Clay float64 // percent of the fine earth by weight
	Organic          float64 // organic matter, percent by weight
	Gravel           float64 // stones by volume, percent of the whole soil
}

// Check refuses an analysis whose parts do not make a whole.
func (a Analysis) Check() error {
	for _, v := range []float64{a.Sand, a.Silt, a.Clay} {
		if v < 0 || v > 100 {
			return fmt.Errorf("sand, silt and clay must each be 0 to 100 percent")
		}
	}
	if math.Abs(a.Sand+a.Silt+a.Clay-100) > 1 {
		return fmt.Errorf("sand, silt and clay make %.1f%%, not 100", a.Sand+a.Silt+a.Clay)
	}
	if a.Organic < 0 || a.Organic > 8 {
		return fmt.Errorf("organic matter of %g%% is outside the 0 to 8 the equations were fitted to", a.Organic)
	}
	if a.Gravel < 0 || a.Gravel >= 90 {
		return fmt.Errorf("gravel of %g%% is outside 0 to 90", a.Gravel)
	}
	return nil
}

// Texture is the soil's class on the USDA texture triangle.
func (a Analysis) Texture() string {
	s, si, c := a.Sand, a.Silt, a.Clay
	switch {
	case si+1.5*c < 15:
		return "sand"
	case si+1.5*c >= 15 && si+2*c < 30:
		return "loamy sand"
	case c >= 7 && c < 20 && s > 52 && si+2*c >= 30, c < 7 && si < 50 && si+2*c >= 30:
		return "sandy loam"
	case c >= 7 && c < 27 && si >= 28 && si < 50 && s <= 52:
		return "loam"
	case si >= 50 && c >= 12 && c < 27, si >= 50 && si < 80 && c < 12:
		return "silt loam"
	case si >= 80 && c < 12:
		return "silt"
	case c >= 20 && c < 35 && si < 28 && s > 45:
		return "sandy clay loam"
	case c >= 27 && c < 40 && s > 20 && s <= 45:
		return "clay loam"
	case c >= 27 && c < 40 && s <= 20:
		return "silty clay loam"
	case c >= 35 && s > 45:
		return "sandy clay"
	case c >= 40 && si >= 40:
		return "silty clay"
	}
	return "clay"
}

// Water is what a soil holds, as volume shares and as millimetres in each metre.
type Water struct {
	FieldCapacity float64 // m3/m3 of fine earth
	Wilting       float64 // m3/m3 of fine earth
	Available     float64 // mm in each metre of soil, stones allowed for
}

// Hold works out the water the soil holds by Saxton and Rawls's equations.
func (a Analysis) Hold() (Water, error) {
	if err := a.Check(); err != nil {
		return Water{}, err
	}
	s, c, om := a.Sand/100, a.Clay/100, a.Organic
	wp := -0.024*s + 0.487*c + 0.006*om + 0.005*s*om - 0.013*c*om + 0.068*s*c + 0.031
	wp += 0.14*wp - 0.02
	fc := -0.251*s + 0.195*c + 0.011*om + 0.006*s*om - 0.027*c*om + 0.452*s*c + 0.299
	fc += 1.283*fc*fc - 0.374*fc - 0.015
	avail := math.Max(0, fc-wp) * (1 - a.Gravel/100) * 1000
	return Water{FieldCapacity: fc, Wilting: wp, Available: avail}, nil
}
