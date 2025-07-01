package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/craftbyte-dev/spurline/budget"
	"github.com/craftbyte-dev/spurline/establish"
	"github.com/craftbyte-dev/spurline/labour"
	"github.com/craftbyte-dev/spurline/trellis"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("budget", command{
		summary: "price planting a block and a year's work on it",
		usage: "spurline budget --prices file --system s --rows D --vines D (--length L --width W | --corners ...)\n" +
			"       [--machine tasks] [--sprays N] [--south]",
		run: budgetCommand,
	})
	examples["budget"] = `spurline budget --prices examples/prices.json --system VSP --rows 2.5m --vines 1m --length 212m --width 105m --machine harvest`
}

func budgetCommand(e env, args []string) error {
	fs := flags("budget")
	lf := addLayoutFlags(fs)
	pricesPath := fs.String("prices", "", "the price list")
	sysName := fs.String("system", "", "the training system")
	machine := fs.String("machine", "", "tasks a machine does, separated by commas")
	sprays := fs.Int("sprays", 10, "spray passes a year")
	south := fs.Bool("south", false, "the vineyard is south of the equator")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	if *pricesPath == "" || *sysName == "" {
		return usagef("give the --prices list and the training --system")
	}
	ts, err := trellis.Named(*sysName)
	if err != nil {
		return usagef("--system: %v", err)
	}
	machines, err := taskList("machine", *machine, true)
	if err != nil {
		return err
	}
	f, err := os.Open(*pricesPath)
	if err != nil {
		return err
	}
	p, err := budget.ReadPrices(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", *pricesPath, err)
	}
	l, err := lf.lay()
	if err != nil {
		return err
	}
	items, err := establish.Bill(l, ts, establish.DefaultOptions())
	if err != nil {
		return err
	}
	c, err := budget.Establish(items, l.Gross, p)
	if err != nil {
		return err
	}
	money := func(v float64) string { return number(v, 0) + " " + p.Currency }
	fmt.Fprintf(e.stdout, "Planting %s of %s with %d vines:\n\n", sys.Write(l.Gross, units.Area, 2), ts.Name, l.Vines)
	t := newTable(e.stdout, "item", "quantity", "price", "cost")
	for _, ln := range c.Lines {
		qty := number(ln.Quantity, 0)
		if ln.Unit == "ha" {
			qty = sys.Write(ln.Quantity*1e4, units.Area, 2)
		}
		t.row(ln.Name, qty, number(ln.Price, 2), money(ln.Cost))
	}
	t.flush()
	ha := l.Gross / 1e4
	fmt.Fprintf(e.stdout, "\nTo plant: %s, %s a hectare.\n", money(c.Total), money(c.Total/ha))
	if len(c.Missing) > 0 {
		fmt.Fprintf(e.stdout, "Not priced, so left out: %s.\n", strings.Join(c.Missing, ", "))
	}
	y, err := labour.Work(labour.Plan{System: ts.Name, Machine: machines, Sprays: *sprays, Mowings: 6, South: *south,
		HoursPerDay: 8, DaysPerMonth: 21})
	if err != nil {
		return usagef("%v", err)
	}
	lab := budget.Labour(y.PerHa*ha, p)
	fmt.Fprintf(e.stdout, "A year's work once bearing: %s hours, %s at %s an hour, %s a hectare.\n", number(lab.Quantity, 0),
		money(lab.Cost), number(p.Wage, 2), money(lab.Cost/ha))
	return nil
}
