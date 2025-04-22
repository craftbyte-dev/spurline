package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/spurline/disease"
)

func init() {
	register("mildew", command{
		summary: "follow powdery and downy mildew pressure through a season's weather",
		usage:   "spurline mildew [--shoots date] [--from date] [--to date] [--only powdery|downy] [--daily] <weather.csv>",
		run:     mildewCommand,
	})
	examples["mildew"] = `spurline mildew --shoots 2024-05-05 --from 2024-05-01 --to 2024-08-31 examples/carrow-hill-2024.csv`
}

func mildewCommand(e env, args []string) error {
	fs := flags("mildew")
	shoots := fs.String("shoots", "", "the day shoots reached 10 cm; downy mildew needs them; the first day if not given")
	from := fs.String("from", "", "the first day")
	to := fs.String("to", "", "the last day")
	only := fs.String("only", "", "only powdery or only downy")
	daily := fs.Bool("daily", false, "list the powdery index every day rather than every week")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *only != "" && *only != "powdery" && *only != "downy" {
		return usagef("--only is powdery or downy, not %q", *only)
	}
	r, name, err := readWeather(files)
	if err != nil {
		return err
	}
	date := func(flag, text string, fallback time.Time) (time.Time, error) {
		if text == "" {
			return fallback, nil
		}
		t, err := time.Parse("2006-01-02", text)
		if err != nil {
			return time.Time{}, usagef("--%s: %q is not a date", flag, text)
		}
		return t, nil
	}
	start, err := date("from", *from, r.Days[0].Date)
	if err != nil {
		return err
	}
	end, err := date("to", *to, r.Days[len(r.Days)-1].Date)
	if err != nil {
		return err
	}
	sh, err := date("shoots", *shoots, start)
	if err != nil {
		return err
	}
	days := r.Between(start, end)
	if len(days) == 0 {
		return fmt.Errorf("%s has no days from %s to %s", name, start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
	fmt.Fprintf(e.stdout, "%s, %s to %s\n", name, start.Format("2 Jan"), end.Format("2 Jan 2006"))
	if *only != "downy" {
		idx := disease.Powdery(days)
		fmt.Fprintln(e.stdout, "\nPowdery mildew, the Gubler Thomas index:")
		t := newTable(e.stdout, "day", "warm hours", "index", "risk", "spray every")
		step := 7
		if *daily {
			step = 1
		}
		for i := 0; i < len(idx); i += step {
			d := idx[min(i+step-1, len(idx)-1)]
			n, risk := disease.Interval(d.Index)
			t.row(d.Date.Format("2 Jan"), fmt.Sprint(d.Hours), fmt.Sprint(d.Index), risk, fmt.Sprintf("%d days", n))
		}
		t.flush()
		last := idx[len(idx)-1]
		n, risk := disease.Interval(last.Index)
		fmt.Fprintf(e.stdout, "At %s the risk is %s: spray every %d days.\n", last.Date.Format("2 January"), risk, n)
	}
	if *only != "powdery" {
		inf := disease.Downy(days, sh)
		fmt.Fprintf(e.stdout, "\nDowny mildew, primary infections by the 10 10 24 rule from %s:\n", sh.Format("2 January"))
		if len(inf) == 0 {
			fmt.Fprintln(e.stdout, "  none")
			return nil
		}
		t := newTable(e.stdout, "wet day", "rain", "mean", "oil spots by")
		for _, x := range inf {
			spots := "after the record ends"
			if x.Showing {
				spots = x.Spots.Format("2 Jan")
			}
			t.row(x.Date.Format("2 Jan"), number(x.Rain, 1)+" mm", number(x.Mean, 1)+" C", spots)
		}
		t.flush()
		fmt.Fprintln(e.stdout, "A protectant on before each wet day stops the infection; after it, only a curative can.")
	}
	return nil
}
