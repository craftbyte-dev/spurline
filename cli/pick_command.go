package cli

import (
	"fmt"

	"github.com/craftbyte-dev/spurline/harvest"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("pick", command{
		summary: "plan a harvest: the crew or machine, the days, the bins and the loads",
		usage: "spurline pick (--tonnes M | --block id <vineyard.json>) (--pickers N | --days D | --machine M) [--rate kg] [--hours H]\n" +
			"       [--intake M] [--bin kg] [--turnaround days] [--per-truck N]",
		run: pickCommand,
	})
	examples["pick"] = `spurline pick --block B2 --pickers 18 --rate 110kg --hours 7 --intake 12t examples/carrow-hill.json`
}

func pickCommand(e env, args []string) error {
	fs := flags("pick")
	tonnesText := fs.String("tonnes", "", "the crop to pick")
	id := fs.String("block", "", "a block of the record, to take its latest estimate")
	pickers := fs.Int("pickers", 0, "pickers in the crew")
	days := fs.Float64("days", 0, "the days to pick in, to size the crew")
	machine := fs.String("machine", "", "a harvester's rate an hour, as 8t")
	rate := fs.String("rate", "100kg", "what a picker cuts an hour")
	hours := fs.Float64("hours", 7, "picking hours a day")
	intake := fs.String("intake", "", "the most the winery takes in a day")
	bin := fs.String("bin", "400kg", "what a bin holds")
	turn := fs.Float64("turnaround", 1, "days a bin is gone, filled to tipped and back")
	perTruck := fs.Int("per-truck", 12, "bins on a truck")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	var tonnes float64
	what := ""
	switch {
	case *tonnesText != "" && *id != "":
		return usagef("give the --tonnes, or a --block of a record, not both")
	case *tonnesText != "":
		kg, err := units.Positive(*tonnesText, units.Mass)
		if err != nil {
			return usagef("--tonnes: %v", err)
		}
		tonnes, what = kg/1000, sys.Tonnage(kg, 1)
	case *id != "":
		v, _, err := readVineyard(files)
		if err != nil {
			return err
		}
		b, ok := v.Block(*id)
		if !ok {
			return fmt.Errorf("no block %q in %s", *id, v.Name)
		}
		if len(b.Estimates) == 0 {
			return fmt.Errorf("block %s has no estimate to plan from", b.ID)
		}
		est := b.Estimates[len(b.Estimates)-1]
		tonnes = est.Tonnes * b.Correction()
		what = fmt.Sprintf("block %s, its %s estimate of %s corrected by its record to %s", b.ID, est.Date.Format("2 January 2006"),
			sys.Tonnage(est.Tonnes*1000, 1), sys.Tonnage(tonnes*1000, 1))
	default:
		return usagef("give the --tonnes to pick, or a --block of a record")
	}
	b := harvest.Bins{Turnaround: *turn, PerTruck: *perTruck}
	if b.Size, err = units.Positive(*bin, units.Mass); err != nil {
		return usagef("--bin: %v", err)
	}
	limit := 0.0
	if *intake != "" {
		kg, err := units.Positive(*intake, units.Mass)
		if err != nil {
			return usagef("--intake: %v", err)
		}
		limit = kg / 1000
	}
	perHour, err := units.Positive(*rate, units.Mass)
	if err != nil {
		return usagef("--rate: %v", err)
	}
	var pace float64
	crew := ""
	given := 0
	for _, g := range []bool{*pickers > 0, *days > 0, *machine != ""} {
		if g {
			given++
		}
	}
	if given != 1 {
		return usagef("give one of --pickers, --days or --machine")
	}
	switch {
	case *machine != "":
		kg, err := units.Positive(*machine, units.Mass)
		if err != nil {
			return usagef("--machine: %v", err)
		}
		if pace, err = (harvest.Machine{Rate: kg / 1000, Hours: *hours}).Pace(); err != nil {
			return err
		}
		crew = fmt.Sprintf("a harvester at %s an hour for %s hours", sys.Tonnage(kg, 1), number(*hours, 0))
	default:
		n := *pickers
		if *days > 0 {
			if n, err = harvest.PickersFor(tonnes, *days, perHour, *hours); err != nil {
				return err
			}
		}
		if pace, err = (harvest.Crew{Pickers: n, Rate: perHour, Hours: *hours}).Pace(); err != nil {
			return err
		}
		crew = fmt.Sprintf("%d pickers at %s an hour for %s hours", n, sys.Write(perHour, units.Mass, 0), number(*hours, 0))
	}
	p, err := harvest.PickBy(tonnes, pace, limit, b)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "Picking %s with %s:\n\n", what, crew)
	t := newTable(e.stdout, "", "")
	t.row("a day", sys.Tonnage(p.PerDay*1000, 1))
	t.row("days", number(p.Days, 1))
	t.row("bins in use", fmt.Sprintf("%d of %s", p.Bins, sys.Write(b.Size, units.Mass, 0)))
	t.row("truckloads", fmt.Sprintf("%d, about %s a day", p.Loads, number(p.LoadsADay, 1)))
	t.flush()
	if p.Limited {
		fmt.Fprintf(e.stdout, "\nThe winery's %s a day holds the pace down; the crew could pick %s.\n", sys.Tonnage(limit*1000, 1),
			sys.Tonnage(pace*1000, 1))
	}
	return nil
}
