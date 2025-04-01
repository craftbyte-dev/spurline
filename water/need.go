package water

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/spurline/sun"
)

// Shade is the share of the ground a row's canopy shades at solar noon on a day: the
// canopy's width, plus the shadow its height throws across the row, over the row spacing.
func Shade(latitude float64, day int, bearing, height, width, rowSpacing float64) float64 {
	alt, az := sun.Position(latitude, day, 12)
	if alt <= 0 {
		return 0
	}
	zenith := (90 - alt) * math.Pi / 180
	// the part of the shadow's reach that lies across the row
	across := math.Abs(math.Sin((az - bearing) * math.Pi / 180))
	shadow := width + height*math.Tan(zenith)*across
	return math.Min(1, shadow/rowSpacing)
}

// Coefficient is the vines' crop coefficient from the share of ground their canopy shades at
// noon, by Williams and Ayars's line from weighing lysimeters under vines.
func Coefficient(shade float64) float64 {
	return math.Min(1.1, 0.002+1.7*math.Max(0, shade))
}

// Drip is a drip system along each row.
type Drip struct {
	Emitters   float64 // drippers on each vine
	Flow       float64 // each dripper's flow, L/h
	Efficiency float64 // the share of water that reaches the roots
}

// Need is a day's water for the vines.
type Need struct {
	ET0     float64 // mm
	Kc      float64
	ETc     float64 // the vines' use, mm
	Deficit float64 // the share of it given, 1 for full
	Given   float64 // mm
	PerVine float64 // L
	Hours   float64 // of drip
}

// Water works out a day's need for vines at a spacing given their shade, the reference
// evapotranspiration and the share of their use to give.
func Water(et0, shade, share, rowSpacing, vineSpacing float64, d Drip) (Need, error) {
	switch {
	case et0 < 0 || et0 > 20:
		return Need{}, fmt.Errorf("a reference evapotranspiration of %g mm is outside 0 to 20", et0)
	case shade < 0 || shade > 1:
		return Need{}, fmt.Errorf("a shade of %g is outside 0 to 1", shade)
	case share < 0 || share > 1.5:
		return Need{}, fmt.Errorf("giving %g of the vines' use is outside 0 to 1.5", share)
	case rowSpacing <= 0 || vineSpacing <= 0:
		return Need{}, fmt.Errorf("a spacing of %g by %g m", rowSpacing, vineSpacing)
	case d.Emitters <= 0 || d.Flow <= 0 || d.Efficiency <= 0 || d.Efficiency > 1:
		return Need{}, fmt.Errorf("a drip system needs drippers, a flow and an efficiency up to 1")
	}
	n := Need{ET0: et0, Kc: Coefficient(shade), Deficit: share}
	n.ETc = n.Kc * et0
	n.Given = n.ETc * share
	// a millimetre over a square metre is a litre
	n.PerVine = n.Given * rowSpacing * vineSpacing
	n.Hours = n.PerVine / d.Efficiency / (d.Emitters * d.Flow)
	return n, nil
}
