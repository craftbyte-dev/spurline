package spray

import "fmt"

// Dosing to the canopy: a label's dose a hectare assumes a full grown canopy, but in spring
// the shoots are a fraction of their summer size and need a fraction of the product. The
// leaf wall area, both faces of the canopy along every metre of row on a hectare, is the
// European measure the dose can be scaled by; the tree row volume, the canopy's whole bulk,
// sets the water to carry it.

// LeafWall is the leaf wall area on a hectare, m2: two faces of the canopy's height along
// all the row on it.
func LeafWall(height, rowSpacing float64) float64 { return 2 * height * 1e4 / rowSpacing }

// RowVolume is the tree row volume on a hectare, m3.
func RowVolume(height, width, rowSpacing float64) float64 { return height * width * 1e4 / rowSpacing }

// ReferenceWall is the leaf wall area a label's dose a hectare is taken to cover, m2 a
// hectare: a full canopy 1.2 m high in rows 2.4 m apart.
const ReferenceWall = 10000.0

// Canopy is the canopy being sprayed.
type Canopy struct {
	Height, Width float64 // m
	Rows          float64 // the distance between rows, m
}

// Check refuses a canopy no vine has.
func (c Canopy) Check() error {
	switch {
	case c.Height <= 0 || c.Height > 4:
		return fmt.Errorf("a canopy %g m high is outside 0 to 4", c.Height)
	case c.Width <= 0 || c.Width > 4:
		return fmt.Errorf("a canopy %g m wide is outside 0 to 4", c.Width)
	case c.Rows <= c.Width || c.Rows > 6:
		return fmt.Errorf("rows %g m apart leave no alley beside a canopy %g m wide", c.Rows, c.Width)
	}
	return nil
}

// Dosed is a product's dose scaled to the canopy.
type Dosed struct {
	Wall   float64 // leaf wall area, m2 a hectare
	Volume float64 // tree row volume, m3 a hectare
	Share  float64 // the canopy's wall as a share of the reference
	Dose   float64 // the product a hectare, in the label's unit
	Water  float64 // water a hectare, L
}

// LitresPerCubic is the water each cubic metre of canopy takes to wet it without run off.
const LitresPerCubic = 0.1

// Dose scales a label's dose a hectare to the canopy, never above the label, and works out
// the water to carry it.
func Dose(c Canopy, label float64) (Dosed, error) {
	if err := c.Check(); err != nil {
		return Dosed{}, err
	}
	if label <= 0 {
		return Dosed{}, fmt.Errorf("a label dose of %g", label)
	}
	d := Dosed{Wall: LeafWall(c.Height, c.Rows), Volume: RowVolume(c.Height, c.Width, c.Rows)}
	d.Share = d.Wall / ReferenceWall
	if d.Share > 1 {
		d.Share = 1
	}
	d.Dose = label * d.Share
	d.Water = d.Volume * LitresPerCubic
	return d, nil
}
