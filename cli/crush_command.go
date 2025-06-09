package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/spurline/must"
	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("crush", command{
		summary: "work out the juice, wine, bottles and cases a pick makes, or the grapes for so many cases",
		usage: "spurline crush (--tonnes M | --block id [--year Y] <vineyard.json>) [--style s] [--keep fractions] [--bottle V]\n" +
			"       spurline crush --cases N --style s [--bottle V]",
		run: crushCommand,
	})
	examples["crush"] = `spurline crush --block B1 --keep "free run,light press" examples/carrow-hill.json`
}

func crushCommand(e env, args []string) error {
	fs := flags("crush")
	tonnesText := fs.String("tonnes", "", "the grapes picked")
	id := fs.String("block", "", "a block of the record, to take what was picked off it")
	year := fs.Int("year", 0, "the year's pick to take; the latest if not given")
	styleName := fs.String("style", "", "white, red, rose or sparkling; from the block's variety if not given")
	keep := fs.String("keep", "", "the fractions to keep, separated by commas; all of them if not given")
	bottle := fs.String("bottle", "750ml", "the bottle size")
	cases := fs.Int("cases", 0, "cases of twelve wanted, to work out the grapes for them")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	size, err := units.Positive(*bottle, units.Volume)
	if err != nil {
		return usagef("--bottle: %v", err)
	}
	if *cases > 0 {
		if *tonnesText != "" || *id != "" {
			return usagef("give the --cases wanted on their own")
		}
		s, err := must.StyleNamed(*styleName)
		if err != nil {
			return usagef("--style: %v", err)
		}
		t := must.TonnesFor(*cases, s, size)
		fmt.Fprintf(e.stdout, "%d cases of %s %s wine take about %s of grapes, keeping every fraction.\n", *cases,
			sys.Write(size, units.Volume, 2), s.Name, sys.Tonnage(t*1000, 1))
		return nil
	}
	var tonnes float64
	what := ""
	styleFrom := ""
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
		y := *year
		if y == 0 {
			for _, h := range b.Harvests {
				y = max(y, h.Date.Year())
			}
		}
		tonnes = b.Picked(y)
		if tonnes == 0 {
			return fmt.Errorf("block %s has no pick recorded in %d", b.ID, y)
		}
		vr, _ := variety.Named(b.Variety)
		styleFrom = vr.Colour
		what = fmt.Sprintf("block %s's %d pick of %s %s", b.ID, y, sys.Tonnage(tonnes*1000, 1), vr.Name)
	default:
		return usagef("give the --tonnes picked, a --block of a record, or the --cases wanted")
	}
	if *styleName == "" {
		if styleFrom == "" {
			return usagef("name the --style of wine")
		}
		*styleName = styleFrom
	}
	s, err := must.StyleNamed(*styleName)
	if err != nil {
		return usagef("--style: %v", err)
	}
	var kept []string
	if *keep != "" {
		kept = strings.Split(*keep, ",")
	}
	c, err := must.Crush(tonnes, s, kept, size)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "From %s, made %s:\n\n", what, s.Name)
	t := newTable(e.stdout, "fraction", "litres", "kept")
	keepSet := map[string]bool{}
	for _, k := range kept {
		keepSet[strings.ToLower(strings.TrimSpace(k))] = true
	}
	for _, f := range c.Fractions {
		mark := "yes"
		if len(keepSet) > 0 && !keepSet[f.Name] {
			mark = "no"
		}
		t.row(f.Name, sys.Write(f.Litres, units.Volume, 0), mark)
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\n%s of juice kept, %s of wine after %s%% losses: %d bottles of %s, %d cases.\n",
		sys.Write(c.Juice, units.Volume, 0), sys.Write(c.Wine, units.Volume, 0), number(s.Losses*100, 0), c.Bottles,
		sys.Write(size, units.Volume, 2), c.Cases)
	return nil
}
