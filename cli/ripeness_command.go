package cli

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/craftbyte-dev/spurline/must"
	"github.com/craftbyte-dev/spurline/ripeness"
	"github.com/craftbyte-dev/spurline/svg"
)

func init() {
	register("ripeness", command{
		summary: "follow fruit to harvest from a log of samples",
		usage:   "spurline ripeness [--target <reading>] [--acid g/L] [--style s] [--fit N] [--json] <log.csv>",
		run:     ripenessCommand,
	})
	examples["ripeness"] = `spurline ripeness --target 24brix --style neutral examples/carrow-ripeness-2024.csv`
}

// readRipeness reads one ripeness log named on the command line.
func readRipeness(files []string) (ripeness.Log, string, error) {
	if len(files) != 1 {
		return ripeness.Log{}, "", usagef("name one ripeness log")
	}
	f, err := os.Open(files[0])
	if err != nil {
		return ripeness.Log{}, "", err
	}
	defer f.Close()
	lg, err := ripeness.Read(f)
	if err != nil {
		return ripeness.Log{}, "", fmt.Errorf("%s: %w", files[0], err)
	}
	return lg, files[0], nil
}

// cell writes a figure that may not have been taken.
func cell(v float64, decimals int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "-"
	}
	return number(v, decimals)
}

// ripenessDrawing draws a log's sugar and acid above its sugar a berry.
func ripenessDrawing(lg ripeness.Log, name string, goal must.Sugar, marks []svg.Mark) string {
	var dates []time.Time
	var bx, ta, spb []float64
	for _, s := range lg.Samples {
		dates = append(dates, s.Date)
		bx = append(bx, s.Brix)
		ta = append(ta, s.Acid)
		spb = append(spb, s.SugarPerBerry())
	}
	panels := []svg.SeasonPanel{
		{YLabel: "Brix and acid, g/L", Series: []svg.Series{{Name: "Brix", Y: bx}, {Name: "acid", Y: ta}},
			Bands: []svg.Band{{Y: goal.Brix, Label: "target " + goal.Write(must.Brix)}}},
		{YLabel: "sugar a berry, mg", Series: []svg.Series{{Name: "sugar a berry", Y: spb}}},
	}
	return svg.Stack(filepath.Base(name)+": ripening", dates, panels, marks)
}

// cellUnit writes a figure with its unit, or a dash when it was not taken.
func cellUnit(v float64, decimals int, unit string) string {
	if c := cell(v, decimals); c != "-" {
		return c + " " + unit
	}
	return "-"
}

func ripenessCommand(e env, args []string) error {
	fs := flags("ripeness")
	target := fs.String("target", "23.5brix", "the sugar to pick at")
	acidTarget := fs.Float64("acid", 0, "an acidity to pick before falling below, g/L")
	style := fs.String("style", "", "a wine style, to set the picking window after sugar loading stops")
	fit := fs.Int("fit", 3, "the latest samples a trend is fitted through")
	asJSON := fs.Bool("json", false, "write the figures as JSON")
	drawing := fs.String("svg", "", "draw the log into this file")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	goal, err := must.Parse(*target)
	if err != nil {
		return usagef("--target: %v", err)
	}
	if *fit < 2 {
		return usagef("--fit needs at least two samples")
	}
	var st ripeness.Style
	if *style != "" {
		if st, err = ripeness.StyleNamed(*style); err != nil {
			return usagef("--style: %v", err)
		}
	}
	lg, name, err := readRipeness(files)
	if err != nil {
		return err
	}
	sugar, sugarErr := lg.Fit(*fit, func(s ripeness.Sample) float64 { return s.Brix })
	plateau, plateaued := lg.Plateau(0.02)
	if *drawing != "" {
		var marks []svg.Mark
		if plateaued {
			marks = append(marks, svg.Mark{Date: plateau.Date, Label: "loading stops"})
			if *style != "" {
				a, b := st.Window(plateau.Date)
				marks = append(marks, svg.Mark{Date: a, Label: st.Name + " from"}, svg.Mark{Date: b, Label: "to"})
			}
		}
		if err := writeFile(*drawing, ripenessDrawing(lg, name, goal, marks)); err != nil {
			return err
		}
	}
	if *asJSON {
		doc := map[string]any{"file": name, "samples": len(lg.Samples), "last_brix": lg.Last().Brix}
		if sugarErr == nil {
			doc["brix_per_day"] = round(sugar.PerDay, 3)
			if d, ok := sugar.When(goal.Brix); ok {
				doc["target_date"] = d.Format("2006-01-02")
			}
		}
		if plateaued {
			doc["plateau"] = plateau.Date.Format("2006-01-02")
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "%s\n\n", name)
	t := newTable(e.stdout, "date", "brix", "acid", "pH", "berry", "sugar a berry", "brix:acid", "pH2 x brix")
	for _, s := range lg.Samples {
		t.row(s.Date.Format("2 Jan"), number(s.Brix, 1), cell(s.Acid, 1), cell(s.PH, 2), cellUnit(s.Berry, 2, "g"),
			cellUnit(s.SugarPerBerry(), 0, "mg"), cell(s.Ratio(), 1), cell(s.Index(), 0))
	}
	t.flush()
	fmt.Fprintln(e.stdout)
	if sugarErr != nil {
		fmt.Fprintf(e.stdout, "Sugar: %v.\n", sugarErr)
	} else {
		d, ok := sugar.When(goal.Brix)
		switch {
		case ok && !d.After(sugar.Last):
			fmt.Fprintf(e.stdout, "Sugar is at %s, the target.\n", goal.Write(must.Brix))
		case ok:
			fmt.Fprintf(e.stdout, "Sugar is rising %s Brix a day; at that pace it reaches %s about %s.\n",
				number(sugar.PerDay, 2), goal.Write(must.Brix), d.Format("2 January"))
		case sugar.At > goal.Brix:
			fmt.Fprintf(e.stdout, "Sugar is past the target of %s.\n", goal.Write(must.Brix))
		default:
			fmt.Fprintf(e.stdout, "Sugar is not rising; it will not reach %s at this pace.\n", goal.Write(must.Brix))
		}
	}
	if *acidTarget > 0 {
		if acid, err := lg.Fit(*fit, func(s ripeness.Sample) float64 { return s.Acid }); err == nil {
			if d, ok := acid.When(*acidTarget); ok {
				fmt.Fprintf(e.stdout, "Acid falls %s g/L a day and reaches %s g/L about %s.\n", number(-acid.PerDay, 2),
					number(*acidTarget, 1), d.Format("2 January"))
			} else if acid.At <= *acidTarget {
				fmt.Fprintf(e.stdout, "Acid is already at or below %s g/L.\n", number(*acidTarget, 1))
			}
		} else {
			fmt.Fprintf(e.stdout, "Acid: %v.\n", err)
		}
	}
	if plateaued {
		fmt.Fprintf(e.stdout, "Sugar loading stopped about %s, at %s mg a berry.\n", plateau.Date.Format("2 January"),
			number(plateau.SugarPerBerry(), 0))
		if *style != "" {
			a, b := st.Window(plateau.Date)
			fmt.Fprintf(e.stdout, "For %s wines (%s) pick from %s to %s.\n", st.Name, st.Note, a.Format("2 January"), b.Format("2 January"))
		}
	} else {
		fmt.Fprintln(e.stdout, "Sugar is still loading into the berries.")
	}
	return nil
}
