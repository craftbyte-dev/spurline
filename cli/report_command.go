package cli

import (
	"fmt"

	"github.com/craftbyte-dev/spurline/report"
)

func init() {
	register("report", command{
		summary: "write a vineyard's season as a Markdown report",
		usage:   "spurline report [--year Y] [--weather file | --no-weather] [--out file] <vineyard.json>",
		run:     reportCommand,
	})
	examples["report"] = `spurline report --out season.md examples/carrow-hill.json`
}

func reportCommand(e env, args []string) error {
	fs := flags("report")
	year := fs.Int("year", 0, "the season; the latest picked if not given")
	weather := fs.String("weather", "", "a weather file for the climate section; the one the record names if not given")
	none := fs.Bool("no-weather", false, "leave the climate out")
	out := fs.String("out", "", "write the report to this file rather than the screen")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *none && *weather != "" {
		return usagef("give a --weather file or --no-weather, not both")
	}
	v, name, err := readVineyard(files)
	if err != nil {
		return err
	}
	o := report.Options{Year: *year}
	path := *weather
	if path == "" && !*none {
		path = weatherBeside(v, name)
	}
	if path != "" {
		r, _, err := readWeather([]string{path})
		if err != nil {
			return err
		}
		o.Weather = &r
	}
	doc := report.Write(v, o)
	if *out != "" {
		if err := writeFile(*out, doc); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Wrote the report of %s to %s.\n", v.Name, *out)
		return nil
	}
	fmt.Fprint(e.stdout, doc)
	return nil
}
