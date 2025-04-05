package cli

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/water"
)

func init() {
	register("balance", command{
		summary: "run the root zone's water through a season, with drip when it runs low",
		usage: "spurline balance --latitude deg --rows D --vines D --height D --width D [--bearing deg]\n" +
			"       (--soil texture | --available mm) [--roots D] [--readily %] [--start %] [--trigger %] [--refill %] [--max mm]\n" +
			"       [--from date] [--to date] [--weekly] <weather.csv>",
		run: balanceCommand,
	})
	examples["balance"] = `spurline balance --latitude 45.2 --rows 2.4m --vines 1.2m --height 1.1m --width 0.45m --soil "silt loam" --trigger 55% --refill 30% --weekly examples/carrow-hill-2024.csv`
}

func balanceCommand(e env, args []string) error {
	fs := flags("balance")
	lat := fs.Float64("latitude", math.NaN(), "the vineyard's latitude, degrees, south negative")
	rows := fs.String("rows", "", "the distance between rows")
	vines := fs.String("vines", "", "the distance between vines")
	height := fs.String("height", "", "the canopy's height")
	width := fs.String("width", "", "the canopy's width")
	bearing := fs.Float64("bearing", 0, "the rows' bearing, degrees from north")
	texture := fs.String("soil", "", "the soil's texture: sand, loamy sand, sandy loam, loam, silt loam, clay loam, silty clay or clay")
	avail := fs.String("available", "", "the water the soil holds, mm a metre, in place of a texture")
	roots := fs.String("roots", "1m", "the depth the roots draw from")
	readily := fs.String("readily", "45%", "the share of the store the vines draw on without stress")
	start := fs.String("start", "0%", "the share of the store already used on the first day")
	trigger := fs.String("trigger", "0%", "irrigate when this share of the store is used; 0 for none")
	refill := fs.String("refill", "0%", "refill to this share used")
	maxGive := fs.String("max", "", "the most one irrigation gives, as 20mm")
	from := fs.String("from", "", "the first day; the season's start if not given")
	to := fs.String("to", "", "the last day; the season's end or the record's if not given")
	weekly := fs.Bool("weekly", false, "add a table of each week")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	if math.IsNaN(*lat) {
		return usagef("give the vineyard's --latitude")
	}
	var rs, vs, h, w float64
	for _, l := range []struct {
		name, text string
		to         *float64
	}{{"rows", *rows, &rs}, {"vines", *vines, &vs}, {"height", *height, &h}, {"width", *width, &w}} {
		if l.text == "" {
			return usagef("give the --%s", l.name)
		}
		if *l.to, err = units.Positive(l.text, units.Length); err != nil {
			return usagef("--%s: %v", l.name, err)
		}
	}
	var soil water.Soil
	switch {
	case *texture != "" && *avail != "":
		return usagef("give a --soil texture or the --available water, not both")
	case *texture != "":
		v, ok := water.Textures[strings.ToLower(strings.TrimSpace(*texture))]
		if !ok {
			var keys []string
			for k := range water.Textures {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			return usagef("--soil: no texture %q; use one of %s", *texture, strings.Join(keys, ", "))
		}
		soil.Available = v
	case *avail != "":
		mm, err := units.Positive(*avail, units.Length)
		if err != nil {
			return usagef("--available: %v", err)
		}
		soil.Available = mm * 1000
	default:
		return usagef("give the --soil texture or the --available water it holds")
	}
	if soil.Roots, err = units.Positive(*roots, units.Length); err != nil {
		return usagef("--roots: %v", err)
	}
	if soil.Readily, err = percent("readily", *readily); err != nil {
		return err
	}
	if soil.Start, err = percent("start", *start); err != nil {
		return err
	}
	var p water.Policy
	if p.Trigger, err = percent("trigger", *trigger); err != nil {
		return err
	}
	if p.Refill, err = percent("refill", *refill); err != nil {
		return err
	}
	if *maxGive != "" {
		mm, err := units.Positive(*maxGive, units.Length)
		if err != nil {
			return usagef("--max: %v", err)
		}
		p.Max = mm * 1000
	}
	r, name, err := readWeather(files)
	if err != nil {
		return err
	}
	h0 := climate.HemisphereOf(*lat)
	sFrom, sTo := climate.Season(h0, seasonYear(r, h0))
	if *from != "" {
		if sFrom, err = time.Parse("2006-01-02", *from); err != nil {
			return usagef("--from: %q is not a date", *from)
		}
	}
	if *to != "" {
		if sTo, err = time.Parse("2006-01-02", *to); err != nil {
			return usagef("--to: %q is not a date", *to)
		}
	}
	days := r.Between(sFrom, sTo)
	kc := func(d climate.Day) float64 {
		return water.Coefficient(water.Shade(*lat, d.Date.YearDay(), *bearing, h, w, rs))
	}
	b, err := water.Run(days, *lat, 0, kc, soil, p)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	first, last := b.Days[0].Date, b.Days[len(b.Days)-1].Date
	fmt.Fprintf(e.stdout, "%s, %s to %s, a root zone holding %s, %s of it readily\n\n", name, first.Format("2 Jan"),
		last.Format("2 Jan 2006"), depth(sys, b.Store), depth(sys, b.Readily))
	t := newTable(e.stdout, "the season", "")
	t.row("rain the roots used", depth(sys, b.Rain))
	t.row("irrigation", fmt.Sprintf("%s in %s, %s a vine", depth(sys, b.Irrigated), plural(b.Events, "watering"),
		sys.Write(b.Irrigated*rs*vs, units.Volume, 0)))
	t.row("drained past the roots", depth(sys, b.Drained))
	t.row("days under stress", fmt.Sprint(b.StressDays))
	t.row("least stress factor", number(b.Lowest, 2))
	t.row("store used at the end", number(b.Days[len(b.Days)-1].Depletion/b.Store*100, 0)+"%")
	t.flush()
	if *weekly {
		fmt.Fprintln(e.stdout)
		wt := newTable(e.stdout, "week of", "ET0", "vines used", "rain", "irrigated", "store used", "least stress")
		for i := 0; i < len(b.Days); i += 7 {
			j := min(i+7, len(b.Days))
			var et0, use, rain, irr float64
			low := 1.0
			for _, d := range b.Days[i:j] {
				et0 += d.ET0
				use += d.Use
				rain += d.Rain
				irr += d.Irrigated
				low = math.Min(low, d.Stress)
			}
			wt.row(b.Days[i].Date.Format("2 Jan"), depth(sys, et0), depth(sys, use), depth(sys, rain), depth(sys, irr),
				number(b.Days[j-1].Depletion/b.Store*100, 0)+"%", number(low, 2))
		}
		wt.flush()
	}
	return nil
}
