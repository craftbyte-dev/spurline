package climate

import (
	"fmt"
	"math"
	"time"
)

// Class is a band of a climate index with its name.
type Class struct {
	Name     string
	From, To float64
}

func classOf(classes []Class, v float64) string {
	for _, c := range classes {
		if v < c.To {
			return c.Name
		}
	}
	return classes[len(classes)-1].Name
}

// HuglinClasses are the bands of the Huglin index used by the geoviticulture
// classification.
var HuglinClasses = []Class{
	{"very cool", 0, 1500}, {"cool", 1500, 1800}, {"temperate", 1800, 2100},
	{"warm temperate", 2100, 2400}, {"warm", 2400, 3000}, {"very warm", 3000, math.Inf(1)},
}

// CoolNightClasses are the bands of the cool night index, the mean least temperature of the
// month before harvest, which shapes colour and aroma.
var CoolNightClasses = []Class{
	{"very cool nights", -50, 12}, {"cool nights", 12, 14}, {"temperate nights", 14, 18},
	{"warm nights", 18, math.Inf(1)},
}

// SeasonTemperatureClasses are Jones's bands of the growing season's mean temperature.
var SeasonTemperatureClasses = []Class{
	{"too cool", -50, 13}, {"cool", 13, 15}, {"intermediate", 15, 17}, {"warm", 17, 19},
	{"hot", 19, 21}, {"very hot", 21, 24}, {"too hot", 24, math.Inf(1)},
}

// HuglinLength is the Huglin index's allowance for the longer days of higher latitudes.
func HuglinLength(latitude float64) float64 {
	lat := math.Abs(latitude)
	switch {
	case lat <= 40:
		return 1.00
	case lat <= 42:
		return 1.02
	case lat <= 44:
		return 1.03
	case lat <= 46:
		return 1.04
	case lat <= 48:
		return 1.05
	}
	return 1.06
}

// BEDDLength is Gladstones's day length factor for biologically effective degree days,
// which grows from 1 at 40 degrees to about 1.045 at 50.
func BEDDLength(latitude float64) float64 {
	lat := math.Abs(latitude)
	if lat <= 40 {
		return 1
	}
	return 1 + math.Min(lat-40, 15)*0.0045
}

// Indices are a season's climate figures.
type Indices struct {
	Year        int
	Latitude    float64
	GDD         float64 // degree days above 10 C, April to October or the south's months
	Region      Region
	Huglin      float64
	HuglinClass string
	BEDD        float64 // biologically effective degree days
	CoolNight   float64 // mean least temperature of September, or March in the south
	CoolClass   string
	GST         float64 // mean temperature of the growing season
	GSTClass    string
	Frosts      int     // days of the season at or below 0 C
	Hot         int     // days of the season above 35 C
	Rain        float64 // mm over the season, where kept
	Complete    float64 // share of the season's days the record holds
}

// SeasonIndices works out a season's figures from the record, for the season ending in the
// given year at the given latitude.
func (r Record) SeasonIndices(year int, latitude float64, m Method) (Indices, error) {
	if latitude < -60 || latitude > 60 {
		return Indices{}, fmt.Errorf("a latitude of %g is outside where vines grow", latitude)
	}
	h := HemisphereOf(latitude)
	from, to := Season(h, year)
	sum := r.SumBetween(from, to, 10, 0, m)
	if sum.Days == 0 {
		return Indices{}, fmt.Errorf("the record has no days in the %d season (%s to %s)", year,
			from.Format("2006-01-02"), to.Format("2006-01-02"))
	}
	ix := Indices{Year: year, Latitude: latitude, GDD: sum.Total, Region: RegionOf(sum.Total), Complete: sum.Complete()}
	// Huglin runs a month shorter: April to September, or October to March
	hTo := time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	k := HuglinLength(latitude)
	kb := BEDDLength(latitude)
	season := r.Between(from, to)
	var total float64
	for _, d := range season {
		total += d.Mean()
		if d.Min <= 0 {
			ix.Frosts++
		}
		if d.Max > 35 {
			ix.Hot++
		}
		if !d.Date.After(hTo) {
			ix.Huglin += math.Max(0, (d.Mean()-10+d.Max-10)/2) * k
		}
		ix.BEDD += bedd(d) * kb
	}
	ix.GST = total / float64(len(season))
	ix.Rain = RainTotal(season)
	month := time.September
	if h == South {
		month = time.March
	}
	var cold float64
	var n int
	for _, d := range season {
		if d.Date.Month() == month {
			cold += d.Min
			n++
		}
	}
	if n > 0 {
		ix.CoolNight = cold / float64(n)
		ix.CoolClass = classOf(CoolNightClasses, ix.CoolNight)
	} else {
		ix.CoolNight = math.NaN()
		ix.CoolClass = "not kept"
	}
	ix.HuglinClass = classOf(HuglinClasses, ix.Huglin)
	ix.GSTClass = classOf(SeasonTemperatureClasses, ix.GST)
	return ix, nil
}

// bedd is a day's biologically effective degree days: the mean above 10 C, nudged for a
// wide or narrow spread between night and day, and capped at 9 since the vine works no
// faster past a mean of 19 C.
func bedd(d Day) float64 {
	v := d.Mean() - 10
	spread := d.Max - d.Min
	switch {
	case spread > 13:
		v += 0.25 * (spread - 13)
	case spread < 10:
		v -= 0.25 * (10 - spread)
	}
	return math.Max(0, math.Min(9, v))
}
