package cli

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/svg"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("climate", command{
		summary: "sum a season's weather into degree days and the viticultural indices",
		usage:   "spurline climate --latitude deg [--year Y] [--method average|sine] [--monthly] [--json] <weather.csv>",
		run:     climateCommand,
	})
	examples["climate"] = `spurline climate --latitude 45.2 --monthly examples/carrow-hill-2024.csv`
}

// readWeather reads one weather file named on the command line.
func readWeather(files []string) (climate.Record, string, error) {
	if len(files) != 1 {
		return climate.Record{}, "", usagef("name one weather file")
	}
	f, err := os.Open(files[0])
	if err != nil {
		return climate.Record{}, "", err
	}
	defer f.Close()
	r, err := climate.Read(f)
	if err != nil {
		return climate.Record{}, "", fmt.Errorf("%s: %w", files[0], err)
	}
	return r, files[0], nil
}

// seasonYear is the latest season that had begun by the record's last day.
func seasonYear(r climate.Record, h climate.Hemisphere) int {
	last := r.Days[len(r.Days)-1].Date
	y := last.Year() + 1
	for {
		if from, _ := climate.Season(h, y); !last.Before(from) {
			return y
		}
		y--
	}
}

func climateCommand(e env, args []string) error {
	fs := flags("climate")
	lat := fs.Float64("latitude", math.NaN(), "the vineyard's latitude, degrees, south negative")
	year := fs.Int("year", 0, "the season, named by the year it ends in")
	method := fs.String("method", "average", "count degree days by the average or the sine method")
	monthly := fs.Bool("monthly", false, "add a table of each month of the season")
	asJSON := fs.Bool("json", false, "write the indices as JSON")
	drawing := fs.String("svg", "", "draw the season's heat into this file")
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
	m, err := climate.MethodNamed(*method)
	if err != nil {
		return usagef("--method: %v", err)
	}
	r, name, err := readWeather(files)
	if err != nil {
		return err
	}
	h := climate.HemisphereOf(*lat)
	if *year == 0 {
		*year = seasonYear(r, h)
	}
	ix, err := r.SeasonIndices(*year, *lat, m)
	if err != nil {
		return err
	}
	from, to := climate.Season(h, *year)
	if *drawing != "" {
		if err := writeFile(*drawing, heatChart(r, name, *year, from, to, m)); err != nil {
			return err
		}
	}
	if *asJSON {
		return writeJSON(e, map[string]any{
			"file": name, "season": *year, "latitude": *lat, "method": m.String(),
			"from": from.Format("2006-01-02"), "to": to.Format("2006-01-02"),
			"gdd": round(ix.GDD, 0), "winkler": ix.Region.Name, "huglin": round(ix.Huglin, 0),
			"huglin_class": ix.HuglinClass, "bedd": round(ix.BEDD, 0), "cool_night": round(ix.CoolNight, 1),
			"gst": round(ix.GST, 2), "frost_days": ix.Frosts, "hot_days": ix.Hot, "rain_mm": round(ix.Rain, 0),
			"complete": round(ix.Complete, 3),
		})
	}
	fmt.Fprintf(e.stdout, "%s, the %d season (%s to %s), degree days by the %s method\n\n", name, *year,
		from.Format("2 Jan 2006"), to.Format("2 Jan 2006"), m)
	t := newTable(e.stdout, "index", "value", "class")
	gdd := ix.GDD
	gddUnit, base, hot := "C days", "10 C", "35 C"
	if sys.Temperature == "F" {
		gdd, gddUnit, base, hot = gdd*9/5, "F days", "50 F", "95 F"
	}
	t.row("degree days above "+base, number(gdd, 0)+" "+gddUnit, "Winkler "+ix.Region.Name)
	t.row("Huglin index", number(ix.Huglin, 0), ix.HuglinClass)
	t.row("biologically effective", number(ix.BEDD, 0), "")
	cn := "-"
	if !math.IsNaN(ix.CoolNight) {
		cn = sys.Write(ix.CoolNight, units.Temperature, 1)
	}
	t.row("cool night index", cn, ix.CoolClass)
	t.row("season mean", sys.Write(ix.GST, units.Temperature, 1), ix.GSTClass)
	t.row("frost days", fmt.Sprint(ix.Frosts), "")
	t.row("days above "+hot, fmt.Sprint(ix.Hot), "")
	t.row("rain", rainText(sys, ix.Rain), "")
	t.flush()
	fmt.Fprintf(e.stdout, "\nWinkler %s suits %s.\n", ix.Region.Name, ix.Region.Suits)
	if ix.Complete < 1 {
		fmt.Fprintf(e.stdout, "The record holds %s%% of the season's days; sums are of the days kept.\n", number(ix.Complete*100, 0))
	}
	if *monthly {
		fmt.Fprintln(e.stdout)
		mt := newTable(e.stdout, "month", "mean least", "mean greatest", "degree days", "rain")
		for start := from; !start.After(to); start = start.AddDate(0, 1, 0) {
			end := start.AddDate(0, 1, -1)
			days := r.Between(start, end)
			if len(days) == 0 {
				mt.row(start.Format("Jan 2006"), "-", "-", "-", "-")
				continue
			}
			var lo, hi float64
			for _, d := range days {
				lo += d.Min
				hi += d.Max
			}
			n := float64(len(days))
			s := r.SumBetween(start, end, 10, 0, m)
			dd := s.Total
			if sys.Temperature == "F" {
				dd *= 9.0 / 5
			}
			mt.row(start.Format("Jan 2006"), sys.Write(lo/n, units.Temperature, 1), sys.Write(hi/n, units.Temperature, 1),
				number(dd, 0), rainText(sys, climate.RainTotal(days)))
		}
		mt.flush()
	}
	return nil
}

// heatChart draws a season's degree days as they gather, against the Winkler bounds.
func heatChart(r climate.Record, name string, year int, from, to time.Time, m climate.Method) string {
	var dates []time.Time
	var sums []float64
	total := 0.0
	for _, d := range r.Between(from, to) {
		total += climate.DegreeDays(d, 10, 0, m)
		dates = append(dates, d.Date)
		sums = append(sums, total)
	}
	var bands []svg.Band
	for _, reg := range climate.Regions[1:] {
		bands = append(bands, svg.Band{Y: reg.From, Label: "Winkler " + reg.Name})
	}
	title := fmt.Sprintf("%s: degree days above 10 C, %d", filepath.Base(name), year)
	return svg.Season(title, "C days", dates, []svg.Series{{Name: "degree days, " + m.String(), Y: sums}}, nil, bands)
}

// rainText writes a depth of rain in mm, or inches in US units.
func rainText(sys units.System, mm float64) string {
	if sys.Name == "us" {
		return number(mm/25.4, 1) + " in"
	}
	return number(mm, 0) + " mm"
}
