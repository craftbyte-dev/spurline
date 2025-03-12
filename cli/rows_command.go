package cli

import (
	"fmt"
	"math"
	"time"

	"github.com/craftbyte-dev/spurline/sun"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("rows", command{
		summary: "work out the light each face of a row takes, or compare row bearings",
		usage:   "spurline rows --latitude deg --height D --rows D --width D [--bearing deg | --compare] [--date YYYY-MM-DD] [--json]",
		run:     rowsCommand,
	})
	examples["rows"] = `spurline rows --latitude 45.2 --height 1.1m --rows 2.4m --width 0.45m --compare`
}

// seasonDays are the days of the year sampled through a growing season, a week apart.
func seasonDays(latitude float64) []int {
	var out []int
	if latitude >= 0 {
		for d := 91; d <= 304; d += 7 {
			out = append(out, d)
		}
		return out
	}
	for d := 274; d <= 365; d += 7 {
		out = append(out, d)
	}
	for d := 1; d <= 120; d += 7 {
		out = append(out, d)
	}
	return out
}

// meanLight is the light on a row's faces averaged over the days given.
func meanLight(r sun.Rows, latitude float64, days []int) (sun.Light, error) {
	var sum sun.Light
	for _, d := range days {
		l, err := r.Faces(latitude, d)
		if err != nil {
			return sun.Light{}, err
		}
		sum.Left += l.Left
		sum.Right += l.Right
		sum.Top += l.Top
		sum.Morning += l.Morning
		sum.Afternoon += l.Afternoon
	}
	n := float64(len(days))
	return sun.Light{Left: sum.Left / n, Right: sum.Right / n, Top: sum.Top / n, Morning: sum.Morning / n, Afternoon: sum.Afternoon / n}, nil
}

// compass names a bearing by the nearest of sixteen points.
func compass(bearing float64) string {
	points := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE", "S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}
	b := math.Mod(bearing+360, 360)
	return points[int(math.Floor(b/22.5+0.5))%16]
}

func rowsCommand(e env, args []string) error {
	fs := flags("rows")
	lat := fs.Float64("latitude", math.NaN(), "the vineyard's latitude, degrees, south negative")
	height := fs.String("height", "", "the canopy's height")
	rows := fs.String("rows", "", "the distance between rows")
	width := fs.String("width", "0.5m", "the canopy's width")
	bearing := fs.Float64("bearing", 0, "the rows' bearing, degrees clockwise from north")
	compare := fs.Bool("compare", false, "compare bearings every 15 degrees")
	date := fs.String("date", "", "one day to work out, rather than the growing season's mean")
	asJSON := fs.Bool("json", false, "write the light as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if math.IsNaN(*lat) {
		return usagef("give the vineyard's --latitude")
	}
	if *height == "" || *rows == "" {
		return usagef("give the canopy's --height and the --rows spacing")
	}
	h, err := units.Positive(*height, units.Length)
	if err != nil {
		return usagef("--height: %v", err)
	}
	rs, err := units.Positive(*rows, units.Length)
	if err != nil {
		return usagef("--rows: %v", err)
	}
	w, err := units.Positive(*width, units.Length)
	if err != nil {
		return usagef("--width: %v", err)
	}
	if rs <= w {
		return usagef("rows %s apart leave no alley beside a canopy %s wide", *rows, *width)
	}
	days := seasonDays(*lat)
	when := "the growing season's mean day"
	if *date != "" {
		t, err := time.Parse("2006-01-02", *date)
		if err != nil {
			return usagef("--date: %q is not a date like 2025-07-15", *date)
		}
		days, when = []int{t.YearDay()}, t.Format("2 January")
	}
	r := sun.Rows{Bearing: *bearing, Height: h, Alley: rs - w}
	if !*compare {
		l, err := meanLight(r, *lat, days)
		if err != nil {
			return err
		}
		left, right := compass(*bearing-90), compass(*bearing+90)
		if *asJSON {
			return writeJSON(e, map[string]any{"bearing": *bearing, left + "_face_kwh": round(l.Left, 3),
				right + "_face_kwh": round(l.Right, 3), "top_kwh": round(l.Top, 3), "afternoon": round(l.Afternoon, 3)})
		}
		fmt.Fprintf(e.stdout, "Rows on a bearing of %s degrees (%s), %s\n\n", number(*bearing, 0), compass(*bearing), when)
		t := newTable(e.stdout, "face", "direct light", "")
		t.row(left+" face", number(l.Left, 2)+" kWh/m2", "")
		t.row(right+" face", number(l.Right, 2)+" kWh/m2", "")
		t.row("top", number(l.Top, 2)+" kWh/m2", "")
		t.flush()
		fmt.Fprintf(e.stdout, "\n%s%% of the faces' light comes after noon, in the heat of the day.\n", number(l.Afternoon*100, 0))
		return nil
	}
	type row struct {
		b                    float64
		left, right, balance float64
		pm                   float64
	}
	var rowsOut []row
	best := 0
	for b := 0.0; b < 180; b += 15 {
		r.Bearing = b
		l, err := meanLight(r, *lat, days)
		if err != nil {
			return err
		}
		bal := math.Min(l.Left, l.Right) / math.Max(l.Left, l.Right)
		rowsOut = append(rowsOut, row{b, l.Left, l.Right, bal, l.Afternoon})
		if l.Left+l.Right > rowsOut[best].left+rowsOut[best].right {
			best = len(rowsOut) - 1
		}
	}
	if *asJSON {
		var docs []map[string]any
		for _, x := range rowsOut {
			docs = append(docs, map[string]any{"bearing": x.b, "faces_kwh": round(x.left+x.right, 3), "balance": round(x.balance, 3)})
		}
		return writeJSON(e, docs)
	}
	fmt.Fprintf(e.stdout, "Row bearings compared at latitude %s, %s\n\n", number(*lat, 1), when)
	t := newTable(e.stdout, "bearing", "faces", "balance", "after noon")
	for _, x := range rowsOut {
		t.row(fmt.Sprintf("%3s %s", number(x.b, 0), compass(x.b)), number(x.left+x.right, 2)+" kWh/m2",
			number(x.balance*100, 0)+"%", number(x.pm*100, 0)+"%")
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\nThe faces take the most light on a bearing of %s degrees; balance is the dimmer face's share of the brighter's.\n",
		number(rowsOut[best].b, 0))
	return nil
}
