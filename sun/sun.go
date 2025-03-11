// Package sun follows the sun across a vineyard's sky and works out the direct light each
// face of a row of vines takes through a day, which is what the choice of row bearing
// changes.
//
// The canopy is taken as a wall along the row. Each face takes the beam at the angle it
// meets it, less the part of the face in the shadow of the next row across the alley. The
// beam is a clear sky's: a thousand watts a square metre at the top of the air, dimmed by
// the length of air it crosses.
package sun

import (
	"fmt"
	"math"
)

const rad = math.Pi / 180

// Declination is the sun's declination on a day of the year, degrees.
func Declination(day int) float64 {
	return 23.44 * math.Sin(2*math.Pi*float64(284+day)/365)
}

// Position is where the sun stands at a solar hour of a day at a latitude: its height above
// the horizon and its bearing, degrees clockwise from north.
func Position(latitude float64, day int, hour float64) (altitude, azimuth float64) {
	d := Declination(day) * rad
	phi := latitude * rad
	h := (hour - 12) * 15 * rad
	sinAlt := math.Sin(phi)*math.Sin(d) + math.Cos(phi)*math.Cos(d)*math.Cos(h)
	alt := math.Asin(math.Max(-1, math.Min(1, sinAlt)))
	// azimuth from north, clockwise, from the east and north parts of the sun's direction
	east := -math.Cos(d) * math.Sin(h)
	north := math.Sin(d)*math.Cos(phi) - math.Cos(d)*math.Sin(phi)*math.Cos(h)
	az := math.Atan2(east, north) / rad
	if az < 0 {
		az += 360
	}
	return alt / rad, az
}

// DayLength is the hours the sun is up on a day at a latitude.
func DayLength(latitude float64, day int) float64 {
	x := -math.Tan(latitude*rad) * math.Tan(Declination(day)*rad)
	switch {
	case x <= -1:
		return 24
	case x >= 1:
		return 0
	}
	return 2 * math.Acos(x) / rad / 15
}

// Beam is the clear sky's direct beam at a solar altitude, W/m2 on a surface facing the sun.
func Beam(altitude float64) float64 {
	if altitude <= 0 {
		return 0
	}
	air := 1 / (math.Sin(altitude*rad) + 0.50572*math.Pow(altitude+6.07995, -1.6364))
	return 1353 * math.Pow(0.7, math.Pow(air, 0.678))
}

// Rows is a block's rows as the sun sees them.
type Rows struct {
	Bearing float64 // degrees clockwise from north, 0 to 180
	Height  float64 // the canopy wall, m
	Alley   float64 // the open ground between canopies, m
}

// Light is a day's direct light on each face of a row and on its top, kWh for each square
// metre of face.
type Light struct {
	Left, Right, Top float64 // left and right as one looks along the bearing
	Morning          float64 // the share of the faces' light before noon
	Afternoon        float64 // the share after noon
}

// Faces works out a day's direct light on a row's faces, stepping through the day.
func (r Rows) Faces(latitude float64, day int) (Light, error) {
	switch {
	case latitude < -60 || latitude > 60:
		return Light{}, fmt.Errorf("a latitude of %g is outside where vines grow", latitude)
	case day < 1 || day > 366:
		return Light{}, fmt.Errorf("day %d is not a day of the year", day)
	case r.Height <= 0 || r.Height > 4 || r.Alley <= 0 || r.Alley > 10:
		return Light{}, fmt.Errorf("a canopy %g m high beside a %g m alley is outside what is planted", r.Height, r.Alley)
	case r.Bearing < 0 || r.Bearing >= 180:
		return Light{}, fmt.Errorf("a row bearing of %g is outside 0 to 180 degrees", r.Bearing)
	}
	const step = 1.0 / 30 // two minutes
	// the faces' outward normals: the right face looks a quarter turn clockwise of the row
	normals := [2]float64{r.Bearing - 90, r.Bearing + 90}
	var l Light
	var am, pm float64
	for hour := step / 2; hour < 24; hour += step {
		alt, az := Position(latitude, day, hour)
		beam := Beam(alt)
		if beam == 0 {
			continue
		}
		l.Top += beam * math.Sin(alt*rad) * step / 1000
		for i, n := range normals {
			gamma := (az - n) * rad
			cosInc := math.Cos(alt*rad) * math.Cos(gamma)
			if cosInc <= 0 {
				continue
			}
			// the profile angle across the row sets how far down the face the next row's
			// shadow reaches
			profile := math.Atan(math.Tan(alt*rad) / math.Cos(gamma))
			shaded := math.Max(0, r.Height-r.Alley*math.Tan(profile))
			lit := 1 - math.Min(1, shaded/r.Height)
			e := beam * cosInc * lit * step / 1000
			if i == 0 {
				l.Left += e
			} else {
				l.Right += e
			}
			if hour < 12 {
				am += e
			} else {
				pm += e
			}
		}
	}
	if am+pm > 0 {
		l.Morning, l.Afternoon = am/(am+pm), pm/(am+pm)
	}
	return l, nil
}
