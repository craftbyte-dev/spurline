package cli

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/spurline/spray"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("dose", command{
		summary: "scale a product's dose and water to the canopy there is to spray",
		usage:   "spurline dose --height D --width D --rows D --label \"2 kg\" [--area A] [--tank V]",
		run:     doseCommand,
	})
	examples["dose"] = `spurline dose --height 0.6m --width 0.35m --rows 2.4m --label "2.5 kg" --area 2.05ha`
}

var labelDose = regexp.MustCompile(`^\s*(\d+\.?\d*|\.\d+)\s*([a-zA-Z]*)\s*(?:/\s*ha)?\s*$`)

func doseCommand(e env, args []string) error {
	fs := flags("dose")
	height := fs.String("height", "", "the canopy's height")
	width := fs.String("width", "", "the canopy's width")
	rows := fs.String("rows", "", "the distance between rows")
	label := fs.String("label", "", "the label's dose a hectare, as \"2 kg\" or \"1.5 l\"")
	area := fs.String("area", "", "the block's area, for the product it takes")
	tank := fs.String("tank", "", "the tank's volume, for the product in each tankful")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	var c spray.Canopy
	for _, l := range []struct {
		name, text string
		to         *float64
	}{{"height", *height, &c.Height}, {"width", *width, &c.Width}, {"rows", *rows, &c.Rows}} {
		if l.text == "" {
			return usagef("give the canopy's --%s", l.name)
		}
		if *l.to, err = units.Positive(l.text, units.Length); err != nil {
			return usagef("--%s: %v", l.name, err)
		}
	}
	m := labelDose.FindStringSubmatch(*label)
	if m == nil {
		return usagef("--label: write the dose a hectare as \"2 kg\" or \"1.5 l\"")
	}
	amount, _ := strconv.ParseFloat(m[1], 64)
	unit := strings.ToLower(m[2])
	d, err := spray.Dose(c, amount)
	if err != nil {
		return err
	}
	withUnit := func(v float64) string {
		if unit == "" {
			return number(v, 2)
		}
		return number(v, 2) + " " + unit
	}
	t := newTable(e.stdout, "the canopy", "")
	if sys.Name == "us" {
		t.row("leaf wall", number(d.Wall/units.Foot/units.Foot*units.Acre/units.Hectare, 0)+" sq ft an acre")
		t.row("row volume", number(d.Volume/units.Foot/units.Foot/units.Foot*units.Acre/units.Hectare, 0)+" cu ft an acre")
	} else {
		t.row("leaf wall", number(d.Wall, 0)+" m2 a hectare")
		t.row("row volume", number(d.Volume, 0)+" m3 a hectare")
	}
	t.row("of a full canopy", number(d.Share*100, 0)+"%")
	t.row("dose", withUnit(d.Dose)+" a hectare, of the label's "+withUnit(amount))
	t.row("water", rateText(sys, d.Water))
	t.flush()
	if *area != "" {
		a, err := units.Positive(*area, units.Area)
		if err != nil {
			return usagef("--area: %v", err)
		}
		fmt.Fprintf(e.stdout, "\nThe block of %s takes %s in %s of water.\n", sys.Write(a, units.Area, 2), withUnit(d.Dose*a/1e4),
			sys.Write(d.Water*a/1e4, units.Volume, 0))
	}
	if *tank != "" {
		v, err := units.Positive(*tank, units.Volume)
		if err != nil {
			return usagef("--tank: %v", err)
		}
		tk, err := spray.Fill(v, d.Water, d.Dose, 1e4)
		if err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Each tank of %s takes %s and covers %s.\n", sys.Write(v, units.Volume, 0), withUnit(tk.Product),
			sys.Write(tk.Area, units.Area, 2))
	}
	return nil
}
