package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/phenology"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("stages", command{
		summary: "foretell budburst, flowering, veraison and ripeness from the weather",
		usage:   "spurline stages --variety name[,name] --latitude deg [--year Y] [--json] <weather.csv>",
		run:     stagesCommand,
	})
	examples["stages"] = `spurline stages --variety "Pinot noir,Chardonnay,Syrah" --latitude 45.2 examples/carrow-hill-2024.csv`
}

// varietyList reads a comma separated list of varieties.
func varietyList(text string) ([]variety.Variety, error) {
	var out []variety.Variety
	for _, name := range strings.Split(text, ",") {
		if strings.TrimSpace(name) == "" {
			continue
		}
		v, err := variety.Named(name)
		if err != nil {
			return nil, usagef("--variety: %v", err)
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil, usagef("name a --variety")
	}
	return out, nil
}

func stagesCommand(e env, args []string) error {
	fs := flags("stages")
	names := fs.String("variety", "", "the varieties, separated by commas")
	lat := fs.Float64("latitude", math.NaN(), "the vineyard's latitude, degrees, south negative")
	year := fs.Int("year", 0, "the season, named by the year it ends in")
	asJSON := fs.Bool("json", false, "write the dates as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	vs, err := varietyList(*names)
	if err != nil {
		return err
	}
	if math.IsNaN(*lat) {
		return usagef("give the vineyard's --latitude")
	}
	r, name, err := readWeather(files)
	if err != nil {
		return err
	}
	if *year == 0 {
		*year = seasonYear(r, climate.HemisphereOf(*lat))
	}
	var forecasts []phenology.Forecast
	for _, v := range vs {
		f, err := phenology.Predict(r, v, *year, *lat)
		if err != nil {
			return err
		}
		forecasts = append(forecasts, f)
	}
	if *asJSON {
		var docs []map[string]any
		for _, f := range forecasts {
			stages := map[string]any{}
			for _, s := range f.Stages {
				if s.Reached {
					stages[s.Name] = map[string]any{"date": s.Date.Format("2006-01-02"), "projected": s.Projected, "sum": s.Sum}
				}
			}
			docs = append(docs, map[string]any{"variety": f.Variety.Name, "season": f.Year, "stages": stages,
				"heat": round(f.Heat, 0), "last": f.Last.Format("2006-01-02")})
		}
		return writeJSON(e, docs)
	}
	fmt.Fprintf(e.stdout, "%s, the %d season\n\n", name, *year)
	t := newTable(e.stdout, "variety", "budburst", "flowering", "veraison", "ripe", "flowering to ripe")
	projected := false
	_, end := climate.Season(climate.HemisphereOf(*lat), *year)
	var late []string
	for _, f := range forecasts {
		cells := []string{f.Variety.Name}
		for _, s := range f.Stages {
			switch {
			case !s.Reached:
				cells = append(cells, "-")
			case s.Name == "ripe" && s.Date.After(end):
				cells = append(cells, s.Date.Format("2 Jan")+" !")
				late = append(late, f.Variety.Name)
				projected = projected || s.Projected
			case s.Projected:
				cells = append(cells, s.Date.Format("2 Jan")+" *")
				projected = true
			default:
				cells = append(cells, s.Date.Format("2 Jan"))
			}
		}
		if n, ok := f.Interval("flowering", "ripe"); ok {
			cells = append(cells, fmt.Sprintf("%d days", n))
		} else {
			cells = append(cells, "-")
		}
		t.row(cells...)
	}
	t.flush()
	last := forecasts[0]
	fmt.Fprintf(e.stdout, "\nHeat since %s: %s C days to %s.\n", startText(*year, *lat), number(last.Heat, 0), last.Last.Format("2 Jan 2006"))
	if projected {
		fmt.Fprintf(e.stdout, "* projected at the last fortnight's %s C days a day.\n", number(last.Pace, 1))
	}
	if len(late) > 0 {
		fmt.Fprintf(e.stdout, "! ripe only after the season ends on %s: too late a variety for this site in a year like this (%s).\n",
			end.Format("2 Jan"), strings.Join(late, ", "))
	}
	return nil
}

func startText(year int, lat float64) string {
	_, g := phenology.Starts(climate.HemisphereOf(lat), year)
	return g.Format("2 Jan")
}
