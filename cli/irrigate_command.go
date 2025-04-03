package cli

import (
	"fmt"
	"math"
	"time"

	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/water"
)

func init() {
	register("irrigate", command{
		summary: "work out the water a block needs over a span of its weather, and the drip hours to give it",
		usage: "spurline irrigate --latitude deg [--elevation D] --rows D --vines D --height D --width D [--bearing deg]\n" +
			"       [--from date] [--to date] [--deficit %] [--drippers N] [--flow F] [--efficiency %] <weather.csv>",
		run: irrigateCommand,
	})
	examples["irrigate"] = `spurline irrigate --latitude 45.2 --rows 2.4m --vines 1.2m --height 1.1m --width 0.45m --from 2024-07-15 --to 2024-07-21 --deficit 70% examples/carrow-hill-2024.csv`
}

// effectiveRain is the share of a day's rain over the first few millimetres that reaches
// the roots: light showers wet the leaves and the dust and are gone.
func effectiveRain(mm float64) float64 {
	if math.IsNaN(mm) {
		return 0
	}
	return math.Max(0, mm-2) * 0.8
}

func irrigateCommand(e env, args []string) error {
	fs := flags("irrigate")
	lat := fs.Float64("latitude", math.NaN(), "the vineyard's latitude, degrees, south negative")
	elev := fs.String("elevation", "0m", "the vineyard's height above the sea")
	rows := fs.String("rows", "", "the distance between rows")
	vines := fs.String("vines", "", "the distance between vines")
	height := fs.String("height", "", "the canopy's height")
	width := fs.String("width", "", "the canopy's width")
	bearing := fs.Float64("bearing", 0, "the rows' bearing, degrees from north")
	from := fs.String("from", "", "the first day; a week before the last if not given")
	to := fs.String("to", "", "the last day; the record's last if not given")
	deficit := fs.String("deficit", "100%", "the share of the vines' use to give")
	drippers := fs.Float64("drippers", 1, "drippers on each vine")
	flow := fs.String("flow", "2l/h", "each dripper's flow")
	eff := fs.String("efficiency", "90%", "the share of the water that reaches the roots")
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
	var rs, vs, h, w, el float64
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
	if el, err = units.Parse(*elev, units.Length); err != nil {
		return usagef("--elevation: %v", err)
	}
	share, err := percent("deficit", *deficit)
	if err != nil {
		return err
	}
	d := water.Drip{Emitters: *drippers}
	if d.Flow, err = units.Positive(*flow, units.Flow); err != nil {
		return usagef("--flow: %v", err)
	}
	d.Flow *= 60 // L/min to L/h
	if d.Efficiency, err = percent("efficiency", *eff); err != nil {
		return err
	}
	r, name, err := readWeather(files)
	if err != nil {
		return err
	}
	end := r.Days[len(r.Days)-1].Date
	if *to != "" {
		if end, err = time.Parse("2006-01-02", *to); err != nil {
			return usagef("--to: %q is not a date", *to)
		}
	}
	start := end.AddDate(0, 0, -6)
	if *from != "" {
		if start, err = time.Parse("2006-01-02", *from); err != nil {
			return usagef("--from: %q is not a date", *from)
		}
	}
	days := r.Between(start, end)
	if len(days) == 0 {
		return fmt.Errorf("%s has no days from %s to %s", name, start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
	fmt.Fprintf(e.stdout, "%s, %s to %s, giving %s%% of the vines' use\n\n", name, start.Format("2 Jan"), end.Format("2 Jan 2006"), number(share*100, 0))
	t := newTable(e.stdout, "date", "ET0", "Kc", "vines use", "rain", "to give", "a vine", "drip")
	var sumUse, sumRain, sumGive, sumVine float64
	method := ""
	for _, day := range days {
		et0, how := water.ET0(day, *lat, el)
		method = how
		shade := water.Shade(*lat, day.Date.YearDay(), *bearing, h, w, rs)
		n, err := water.Water(et0, shade, share, rs, vs, d)
		if err != nil {
			return err
		}
		sumUse += n.ETc
		sumRain += effectiveRain(day.Rain)
		sumGive += n.Given
		sumVine += n.PerVine
		t.row(day.Date.Format("2 Jan"), depth(sys, et0), number(n.Kc, 2), depth(sys, n.ETc), depth(sys, day.Rain),
			depth(sys, n.Given), sys.Write(n.PerVine, units.Volume, 1), number(n.Hours, 1)+" h")
	}
	t.flush()
	net := math.Max(0, sumGive-sumRain)
	perVine := net * rs * vs
	hours := perVine / d.Efficiency / (d.Emitters * d.Flow)
	fmt.Fprintf(e.stdout, "\nOver %s the vines used %s; rain gave %s the roots could use.\n", plural(len(days), "day"),
		depth(sys, sumUse), depth(sys, sumRain))
	if net == 0 {
		fmt.Fprintln(e.stdout, "The rain covered it: no irrigation is needed.")
		return nil
	}
	fmt.Fprintf(e.stdout, "Give %s: %s a vine, %s of drip.\n", depth(sys, net), sys.Write(perVine, units.Volume, 1), number(hours, 1)+" hours")
	fmt.Fprintf(e.stdout, "Reference evapotranspiration by %s.\n", method)
	return nil
}

// depth writes a depth of water in mm, or inches in US units.
func depth(sys units.System, mm float64) string {
	if math.IsNaN(mm) {
		return "-"
	}
	if sys.Name == "us" {
		return number(mm/25.4, 2) + " in"
	}
	return number(mm, 1) + " mm"
}
