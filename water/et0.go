// Package water works out what a vineyard drinks: the reference evapotranspiration of the
// weather, the share of it the vines' canopy uses, the deficit a winemaker may hold them to,
// and the hours a drip system must run to make it up.
//
// Reference evapotranspiration is the water a broad field of short green grass would give
// off, mm a day. The FAO's Penman-Monteith equation needs the day's temperatures, humidity
// and wind; with only the temperatures, Hargreaves's equation stands in, using the spread
// between night and day as a measure of the sun.
package water

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/spurline/climate"
)

// Extraterrestrial is the sun's energy reaching the top of the air on a day of the year at
// a latitude, MJ/m2 a day, as FAO-56 sets it out.
func Extraterrestrial(latitude float64, day int) float64 {
	phi := latitude * math.Pi / 180
	j := float64(day)
	dr := 1 + 0.033*math.Cos(2*math.Pi*j/365)
	decl := 0.409 * math.Sin(2*math.Pi*j/365-1.39)
	x := -math.Tan(phi) * math.Tan(decl)
	ws := math.Acos(math.Max(-1, math.Min(1, x)))
	return 24 * 60 / math.Pi * 0.0820 * dr * (ws*math.Sin(phi)*math.Sin(decl) + math.Cos(phi)*math.Cos(decl)*math.Sin(ws))
}

// Hargreaves is a day's reference evapotranspiration from its temperatures alone, mm.
func Hargreaves(d climate.Day, latitude float64) float64 {
	ra := Extraterrestrial(latitude, d.Date.YearDay()) * 0.408
	spread := math.Max(0, d.Max-d.Min)
	return math.Max(0, 0.0023*ra*(d.Mean()+17.8)*math.Sqrt(spread))
}

// saturation is the vapour pressure of saturated air at a temperature, kPa.
func saturation(t float64) float64 { return 0.6108 * math.Exp(17.27*t/(t+237.3)) }

// PenmanMonteith is a day's reference evapotranspiration by the FAO-56 equation, mm, at an
// elevation in metres. The sun is estimated from the temperature spread, with the inland
// coefficient, since few vineyards log radiation.
func PenmanMonteith(d climate.Day, latitude, elevation float64) (float64, error) {
	if math.IsNaN(d.Humidity) || math.IsNaN(d.Wind) {
		return 0, fmt.Errorf("%s: Penman-Monteith needs the day's humidity and wind", d.Date.Format("2006-01-02"))
	}
	t := d.Mean()
	ra := Extraterrestrial(latitude, d.Date.YearDay())
	rs := 0.16 * math.Sqrt(math.Max(0, d.Max-d.Min)) * ra
	rso := (0.75 + 2e-5*elevation) * ra
	es := (saturation(d.Max) + saturation(d.Min)) / 2
	ea := d.Humidity / 100 * es
	rns := 0.77 * rs
	const sigma = 4.903e-9
	tk4 := (math.Pow(d.Max+273.16, 4) + math.Pow(d.Min+273.16, 4)) / 2
	ratio := 1.0
	if rso > 0 {
		ratio = math.Min(1, rs/rso)
	}
	rnl := sigma * tk4 * (0.34 - 0.14*math.Sqrt(ea)) * (1.35*ratio - 0.35)
	rn := rns - rnl
	pressure := 101.3 * math.Pow((293-0.0065*elevation)/293, 5.26)
	gamma := 0.000665 * pressure
	delta := 4098 * saturation(t) / math.Pow(t+237.3, 2)
	u2 := d.Wind
	et := (0.408*delta*rn + gamma*900/(t+273)*u2*(es-ea)) / (delta + gamma*(1+0.34*u2))
	return math.Max(0, et), nil
}

// ET0 is a day's reference evapotranspiration by the best equation its figures allow, and
// the name of the equation used.
func ET0(d climate.Day, latitude, elevation float64) (float64, string) {
	if et, err := PenmanMonteith(d, latitude, elevation); err == nil {
		return et, "Penman-Monteith"
	}
	return Hargreaves(d, latitude), "Hargreaves"
}
