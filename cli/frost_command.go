package cli

import (
	"fmt"
	"math"
	"time"

	"github.com/craftbyte-dev/spurline/frost"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("frost", command{
		summary: "judge a spring frost's danger to the buds, and when to start sprinklers",
		usage: "spurline frost [--stage s] [--low T] [--dew T | --air T --humidity %] [--margin T]\n" +
			"       spurline frost --stage s [--from date] [--to date] <weather.csv>",
		run: frostCommand,
	})
	examples["frost"] = `spurline frost --stage budburst --low -2.5C --dew -7C`
}

func frostCommand(e env, args []string) error {
	fs := flags("frost")
	stageName := fs.String("stage", "", "the buds' stage")
	low := fs.String("low", "", "the night's forecast least temperature")
	dew := fs.String("dew", "", "the evening's dew point")
	air := fs.String("air", "", "the evening's air temperature, with --humidity for its dew point")
	hum := fs.String("humidity", "", "the evening's relative humidity")
	margin := fs.String("margin", "0.5C", "how far above the danger point to keep the wet bulb")
	from := fs.String("from", "", "the first night to scan")
	to := fs.String("to", "", "the last night to scan")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	if *stageName == "" {
		if len(files) > 0 || *low != "" || *dew != "" || *air != "" {
			return usagef("name the buds' --stage")
		}
		t := newTable(e.stdout, "stage", "10% killed", "90% killed", "")
		for _, s := range frost.ByOrder() {
			t.row(s.Name, sys.Write(s.Ten, units.Temperature, 1), sys.Write(s.Ninety, units.Temperature, 1), s.Describe)
		}
		t.flush()
		return nil
	}
	st, err := frost.StageNamed(*stageName)
	if err != nil {
		return usagef("--stage: %v", err)
	}
	temp := func(name, text string) (float64, error) {
		v, err := units.Parse(text, units.Temperature)
		if err != nil {
			return 0, usagef("--%s: %v", name, err)
		}
		return v, nil
	}
	if len(files) > 0 {
		return frostScan(e, sys, st, files, *from, *to)
	}
	fmt.Fprintf(e.stdout, "Buds at %s (%s): a tenth are killed at %s, nine tenths at %s.\n", st.Name, st.Describe,
		sys.Write(st.Ten, units.Temperature, 1), sys.Write(st.Ninety, units.Temperature, 1))
	findings := false
	if *low != "" {
		l, err := temp("low", *low)
		if err != nil {
			return err
		}
		k := st.Kill(l)
		fmt.Fprintf(e.stdout, "At %s about %s%% of buds would be lost.\n", sys.Write(l, units.Temperature, 1), number(k*100, 0))
		findings = k > 0
	}
	d := math.NaN()
	switch {
	case *dew != "" && (*air != "" || *hum != ""):
		return usagef("give the --dew point, or the --air temperature and --humidity, not both")
	case *dew != "":
		if d, err = temp("dew", *dew); err != nil {
			return err
		}
	case *air != "" || *hum != "":
		if *air == "" || *hum == "" {
			return usagef("a dew point from the air needs both --air and --humidity")
		}
		a, err := temp("air", *air)
		if err != nil {
			return err
		}
		h, err := percent("humidity", *hum)
		if err != nil {
			return err
		}
		if h <= 0 || h > 1 {
			return usagef("--humidity of %s is outside 0 to 100%%", *hum)
		}
		d = frost.DewPoint(a, h*100)
		fmt.Fprintf(e.stdout, "Air at %s and %s%% humidity has a dew point of %s.\n", sys.Write(a, units.Temperature, 1),
			number(h*100, 0), sys.Write(d, units.Temperature, 1))
	}
	if !math.IsNaN(d) {
		m, err := difference("margin", *margin)
		if err != nil {
			return err
		}
		start, err := frost.StartSprinklers(st, d, m)
		if err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Start sprinklers when the air falls to %s, before the wet bulb reaches the danger point;\n", sys.Write(start, units.Temperature, 1))
		fmt.Fprintln(e.stdout, "keep them running until the ice is melting off by itself after sunrise.")
	}
	if findings {
		return errFindings
	}
	return nil
}

func frostScan(e env, sys units.System, st frost.Stage, files []string, from, to string) error {
	r, name, err := readWeather(files)
	if err != nil {
		return err
	}
	start, end := r.Days[0].Date, r.Days[len(r.Days)-1].Date
	if from != "" {
		if start, err = time.Parse("2006-01-02", from); err != nil {
			return usagef("--from: %q is not a date", from)
		}
	}
	if to != "" {
		if end, err = time.Parse("2006-01-02", to); err != nil {
			return usagef("--to: %q is not a date", to)
		}
	}
	var hits int
	t := newTable(e.stdout, "night", "least", "buds lost")
	for _, d := range r.Between(start, end) {
		if k := st.Kill(d.Min); k > 0 {
			t.row(d.Date.Format("2 Jan 2006"), sys.Write(d.Min, units.Temperature, 1), number(k*100, 0)+"%")
			hits++
		}
	}
	fmt.Fprintf(e.stdout, "%s, %s to %s, buds at %s\n\n", name, start.Format("2 Jan"), end.Format("2 Jan 2006"), st.Name)
	if hits == 0 {
		fmt.Fprintln(e.stdout, "No night was cold enough to harm them.")
		return nil
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\n%s would have cost buds at that stage.\n", plural(hits, "night"))
	return errFindings
}
