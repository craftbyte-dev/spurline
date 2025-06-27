package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/spurline/labour"
	"github.com/craftbyte-dev/spurline/trellis"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("labour", command{
		summary: "work out the year's labour by task, and the crew the busiest month takes",
		usage: "spurline labour (--system s --area A [--south] | <vineyard.json>) [--machine tasks] [--skip tasks]\n" +
			"       [--sprays N] [--mowings N] [--hours-a-day H]",
		run: labourCommand,
	})
	examples["labour"] = `spurline labour --machine harvest,pruning examples/carrow-hill.json`
}

// taskList reads a comma separated list of task names, checking each is a task.
func taskList(flag, text string, machine bool) (map[string]bool, error) {
	out := map[string]bool{}
	if strings.TrimSpace(text) == "" {
		return out, nil
	}
	known := map[string]bool{}
	var names []string
	for _, t := range labour.Tasks {
		if !machine || t.Machine > 0 {
			known[t.Name] = true
			names = append(names, t.Name)
		}
	}
	for _, n := range strings.Split(text, ",") {
		n = strings.ToLower(strings.TrimSpace(n))
		if !known[n] {
			return nil, usagef("--%s: no task %q; use %s", flag, n, strings.Join(names, ", "))
		}
		out[n] = true
	}
	return out, nil
}

func labourCommand(e env, args []string) error {
	fs := flags("labour")
	sysName := fs.String("system", "", "the training system, for an area on its own")
	areaText := fs.String("area", "", "the area, for a system on its own")
	south := fs.Bool("south", false, "the vineyard is south of the equator")
	machine := fs.String("machine", "", "tasks a machine does, separated by commas")
	skip := fs.String("skip", "", "tasks not done, separated by commas")
	sprays := fs.Int("sprays", 10, "spray passes a year")
	mowings := fs.Int("mowings", 6, "mowing passes a year")
	perDay := fs.Float64("hours-a-day", 8, "a worker's hours a day")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	base := labour.Plan{Sprays: *sprays, Mowings: *mowings, HoursPerDay: *perDay, DaysPerMonth: 21, South: *south}
	if base.Machine, err = taskList("machine", *machine, true); err != nil {
		return err
	}
	if base.Skip, err = taskList("skip", *skip, false); err != nil {
		return err
	}
	type part struct {
		name string
		plan labour.Plan
		area float64 // ha
	}
	var parts []part
	switch {
	case len(files) > 0 && (*sysName != "" || *areaText != ""):
		return usagef("give a --system and --area, or a vineyard record, not both")
	case len(files) > 0:
		v, _, err := readVineyard(files)
		if err != nil {
			return err
		}
		for _, b := range v.Sorted() {
			p := base
			ts, _ := trellis.Named(b.Trellis)
			p.System, p.South = ts.Name, v.Latitude < 0
			parts = append(parts, part{b.ID, p, b.Area})
		}
	case *sysName != "":
		ts, err := trellis.Named(*sysName)
		if err != nil {
			return usagef("--system: %v", err)
		}
		if *areaText == "" {
			return usagef("give the --area")
		}
		a, err := units.Positive(*areaText, units.Area)
		if err != nil {
			return usagef("--area: %v", err)
		}
		p := base
		p.System = ts.Name
		parts = append(parts, part{ts.Name, p, a / 1e4})
	default:
		return usagef("give a --system and --area, or a vineyard record")
	}
	var total float64
	var months [13]float64
	t := newTable(e.stdout, "block", "system", "area", "hours a hectare", "hours")
	var first labour.Year
	for i, pt := range parts {
		y, err := labour.Work(pt.plan)
		if err != nil {
			return usagef("%v", err)
		}
		if i == 0 {
			first = y
		}
		t.row(pt.name, pt.plan.System, sys.Write(pt.area*1e4, units.Area, 2), number(y.PerHa, 0), number(y.PerHa*pt.area, 0))
		total += y.PerHa * pt.area
		for m := 1; m <= 12; m++ {
			months[m] += y.ByMonth[m] * pt.area
		}
	}
	if len(parts) == 1 {
		lt := newTable(e.stdout, "task", "hours a hectare", "by", "when")
		for _, l := range first.Lines {
			by := "hand"
			switch {
			case l.ByMachine:
				by = "machine"
			case l.Task == "spraying" || l.Task == "mowing":
				by = "tractor"
			}
			var names []string
			for _, m := range l.Months {
				names = append(names, time.Month(m).String()[:3])
			}
			lt.row(l.Task, number(l.Hours, 1), by, strings.Join(names, " "))
		}
		lt.flush()
		fmt.Fprintln(e.stdout)
	}
	t.flush()
	peak := 1
	for m := 2; m <= 12; m++ {
		if months[m] > months[peak] {
			peak = m
		}
	}
	crew := int(months[peak]/(*perDay*21) + 0.999)
	fmt.Fprintf(e.stdout, "\n%s hours in the year; the busiest month is %s at %s hours, a crew of %d.\n", number(total, 0),
		time.Month(peak), number(months[peak], 0), crew)
	return nil
}
