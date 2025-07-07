package cli

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/phenology"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("outlook", command{
		summary: "foretell each block's stages from the record's weather, in the order to pick",
		usage:   "spurline outlook [--weather file] [--year Y] <vineyard.json>",
		run:     outlookCommand,
	})
	examples["outlook"] = `spurline outlook examples/carrow-hill.json`
}

func outlookCommand(e env, args []string) error {
	fs := flags("outlook")
	weather := fs.String("weather", "", "a weather file; the one the record names if not given")
	year := fs.Int("year", 0, "the season, named by the year it ends in")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	v, name, err := readVineyard(files)
	if err != nil {
		return err
	}
	path := *weather
	if path == "" {
		if path = weatherBeside(v, name); path == "" {
			return usagef("the record names no weather file; give one with --weather")
		}
	}
	r, _, err := readWeather([]string{path})
	if err != nil {
		return err
	}
	if *year == 0 {
		*year = seasonYear(r, climate.HemisphereOf(v.Latitude))
	}
	type row struct {
		id string
		f  phenology.Forecast
	}
	var rows []row
	for _, b := range v.Sorted() {
		vr, err := variety.Named(b.Variety)
		if err != nil {
			return err
		}
		f, err := phenology.Predict(r, vr, *year, v.Latitude)
		if err != nil {
			return err
		}
		rows = append(rows, row{b.ID, f})
	}
	ripe := func(x row) phenology.Stage { s, _ := x.f.Stage("ripe"); return s }
	sort.SliceStable(rows, func(i, j int) bool { return ripe(rows[i]).Date.Before(ripe(rows[j]).Date) })
	// written with forward slashes, so the line reads the same on every system
	fmt.Fprintf(e.stdout, "%s, the %d season, from %s\n\n", v.Name, *year, filepath.ToSlash(path))
	t := newTable(e.stdout, "block", "variety", "budburst", "flowering", "veraison", "ripe")
	projected := false
	for _, x := range rows {
		cells := []string{x.id, x.f.Variety.Name}
		for _, s := range x.f.Stages {
			c := "-"
			if s.Reached {
				c = s.Date.Format("2 Jan")
				if s.Projected {
					c += " *"
					projected = true
				}
			}
			cells = append(cells, c)
		}
		t.row(cells...)
	}
	t.flush()
	var order []string
	for _, x := range rows {
		order = append(order, x.id)
	}
	fmt.Fprintf(e.stdout, "\nPick in the order %s.\n", strings.Join(order, ", "))
	if projected {
		fmt.Fprintln(e.stdout, "* projected at the pace of the record's last fortnight.")
	}
	return nil
}
