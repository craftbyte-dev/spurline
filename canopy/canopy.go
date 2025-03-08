// Package canopy sizes a vine's canopy against its crop, the balance that decides whether
// fruit ripens: enough leaf to fill the bunches with sugar, not so much that the fruit and
// the inner leaves sit in shade.
//
// The targets are Smart's for a well exposed canopy: 12 to 18 shoots on each metre of row,
// 0.8 to 1.2 m2 of leaf, or about 0.5 to 1 m2 of the canopy's outer surface, for each
// kilogram of fruit, and a canopy no taller than the alley beside it is wide, so one row does not
// shade the next.
package canopy

import (
	"fmt"
	"math"
)

// Canopy is a vine's canopy as counted in the field.
type Canopy struct {
	Shoots   float64 // on each vine
	Leaves   float64 // primary leaves on each shoot
	LeafArea float64 // a mean leaf, cm2
	Laterals float64 // lateral leaf area as a share of the primary
	Height   float64 // of the foliage wall, m
	Width    float64 // of the foliage wall, m
	Gaps     float64 // the share of the wall's face that is gaps
}

// Check refuses figures no vine has.
func (c Canopy) Check() error {
	switch {
	case c.Shoots <= 0 || c.Shoots > 200:
		return fmt.Errorf("%g shoots a vine is outside 1 to 200", c.Shoots)
	case c.Leaves <= 0 || c.Leaves > 40:
		return fmt.Errorf("%g leaves a shoot is outside 1 to 40", c.Leaves)
	case c.LeafArea <= 10 || c.LeafArea > 400:
		return fmt.Errorf("a leaf of %g cm2 is outside 10 to 400", c.LeafArea)
	case c.Laterals < 0 || c.Laterals > 2:
		return fmt.Errorf("laterals of %g times the primary leaf area is outside 0 to 2", c.Laterals)
	case c.Height <= 0 || c.Height > 4 || c.Width <= 0 || c.Width > 4:
		return fmt.Errorf("a canopy %g m high and %g m wide is outside what vines make", c.Height, c.Width)
	case c.Gaps < 0 || c.Gaps >= 1:
		return fmt.Errorf("gaps of %g are outside 0 to 1", c.Gaps)
	}
	return nil
}

// Leaf is the vine's leaf area, m2.
func (c Canopy) Leaf() float64 {
	return c.Shoots * c.Leaves * c.LeafArea * (1 + c.Laterals) / 1e4
}

// ShootsPerMetre is the shoots on each metre of row at vines the given distance apart.
func (c Canopy) ShootsPerMetre(vineSpacing float64) float64 { return c.Shoots / vineSpacing }

// Surface is the outer face of the canopy on a hectare, m2: both sides and the top of the
// foliage wall along every metre of row, its envelope with the gaps in it.
func (c Canopy) Surface(rowSpacing float64) float64 {
	return (2*c.Height + c.Width) * 1e4 / rowSpacing
}

// Balance is a canopy set against its crop.
type Balance struct {
	Leaf           float64 // m2 a vine
	LeafPerKg      float64 // m2 of leaf for each kg of fruit
	SurfacePerKg   float64 // m2 of canopy surface for each kg of fruit
	ShootsPerMetre float64
	Surface        float64 // m2 a hectare
	Shade          float64 // the canopy's height over the alley's width
	Findings       []string
}

// Targets for a well exposed canopy.
const (
	MinShoots, MaxShoots   = 12.0, 18.0
	MinLeafKg, MaxLeafKg   = 0.8, 1.2
	MinSurfKg, MaxSurfKg   = 0.5, 1.0
	MaxShade               = 1.0
	ShadeAlleyClearanceMin = 0.5 // m of alley a tractor needs past the canopy
)

// Weigh sets the canopy against a crop of kg a vine, at the given row and vine spacing.
func (c Canopy) Weigh(crop, rowSpacing, vineSpacing float64) (Balance, error) {
	if err := c.Check(); err != nil {
		return Balance{}, err
	}
	if crop <= 0 || crop > 50 {
		return Balance{}, fmt.Errorf("a crop of %g kg a vine is outside 0 to 50", crop)
	}
	if rowSpacing <= c.Width || vineSpacing <= 0 {
		return Balance{}, fmt.Errorf("rows %g m apart leave no alley beside a canopy %g m wide", rowSpacing, c.Width)
	}
	b := Balance{Leaf: c.Leaf(), ShootsPerMetre: c.ShootsPerMetre(vineSpacing), Surface: c.Surface(rowSpacing)}
	b.LeafPerKg = b.Leaf / crop
	vinesPerHa := 1e4 / (rowSpacing * vineSpacing)
	b.SurfacePerKg = b.Surface / (crop * vinesPerHa)
	alley := rowSpacing - c.Width
	b.Shade = c.Height / alley
	switch {
	case b.ShootsPerMetre > MaxShoots:
		b.Findings = append(b.Findings, fmt.Sprintf("crowded: %.0f shoots a metre, above %g; thin shoots or retain fewer buds", b.ShootsPerMetre, MaxShoots))
	case b.ShootsPerMetre < MinShoots:
		b.Findings = append(b.Findings, fmt.Sprintf("sparse: %.0f shoots a metre, below %g; retain more buds", b.ShootsPerMetre, MinShoots))
	}
	switch {
	case b.LeafPerKg < MinLeafKg:
		b.Findings = append(b.Findings, fmt.Sprintf("overcropped: %.2f m2 of leaf a kg, below %g; thin bunches or the fruit will lag", b.LeafPerKg, MinLeafKg))
	case b.LeafPerKg > MaxLeafKg*1.5:
		b.Findings = append(b.Findings, fmt.Sprintf("undercropped: %.2f m2 of leaf a kg, well above %g; the vine can carry more", b.LeafPerKg, MaxLeafKg))
	}
	if b.Shade > MaxShade {
		b.Findings = append(b.Findings, fmt.Sprintf("tall for the alley: %.2f times its width; rows shade each other low in the day", b.Shade))
	}
	if alley < ShadeAlleyClearanceMin+1 {
		b.Findings = append(b.Findings, fmt.Sprintf("a %.2f m alley is tight for machinery", alley))
	}
	if c.Gaps < 0.2 {
		b.Findings = append(b.Findings, fmt.Sprintf("dense: %.0f%% gaps, below the 20%% that lets light and spray in; leaf pluck the fruit zone", c.Gaps*100))
	} else if c.Gaps > 0.4 {
		b.Findings = append(b.Findings, fmt.Sprintf("open: %.0f%% gaps; fruit may sunburn", c.Gaps*100))
	}
	return b, nil
}

// LeafAreaFromLength estimates a grape leaf's area, cm2, from the length of its main vein,
// cm, by the quadratic fitted across common varieties.
func LeafAreaFromLength(vein float64) float64 {
	if vein <= 0 {
		return 0
	}
	return math.Max(0, 1.82*vein*vein-2.0*vein)
}
