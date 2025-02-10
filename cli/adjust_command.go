package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/spurline/must"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("adjust", command{
		summary: "work out sugar, water or acid to correct a batch of must",
		usage: "spurline adjust --volume V --sugar <reading> --to <percent> [--zone a|b|ci|cii|ciii|none]\n" +
			"       spurline adjust --volume V --sugar <reading> --to <reading>\n" +
			"       spurline adjust --volume V --acid g/L --to-acid g/L --ph pH [--product tartaric]",
		run: adjustCommand,
	})
	examples["adjust"] = `spurline adjust --volume 2400l --sugar 19.5brix --to 12.5% --zone b`
}

func adjustCommand(e env, args []string) error {
	fs := flags("adjust")
	vol := fs.String("volume", "", "the batch of must, as 2400l or 650gal")
	sugar := fs.String("sugar", "", "the must's sugar reading now")
	to := fs.String("to", "", "a strength to chaptalise to, as 12.5%, or a sugar to water back to")
	zone := fs.String("zone", "none", "the European wine zone, which caps the raise")
	acid := fs.Float64("acid", 0, "titratable acidity now, g/L as tartaric")
	toAcid := fs.Float64("to-acid", 0, "titratable acidity wanted, g/L as tartaric")
	pH := fs.Float64("ph", 3.5, "the must's pH now")
	product := fs.String("product", "", "tartaric, malic or citric to raise; bicarbonate or carbonate to lower")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	if *vol == "" {
		return usagef("give the batch's --volume")
	}
	litres, err := units.Positive(*vol, units.Volume)
	if err != nil {
		return usagef("--volume: %v", err)
	}
	acidMode := *acid != 0 || *toAcid != 0
	sugarMode := *sugar != "" || *to != ""
	switch {
	case acidMode && sugarMode:
		return usagef("correct the sugar or the acid, one at a time")
	case acidMode:
		return adjustAcid(e, sys, litres, *acid, *toAcid, *pH, *product)
	case !sugarMode:
		return usagef("give --sugar and --to, or --acid and --to-acid")
	}
	if *sugar == "" || *to == "" {
		return usagef("a sugar correction needs both --sugar and --to")
	}
	s, err := must.Parse(*sugar)
	if err != nil {
		return usagef("--sugar: %v", err)
	}
	if pct, ok := strings.CutSuffix(strings.TrimSpace(*to), "%"); ok {
		abv, err := strconv.ParseFloat(strings.TrimSpace(pct), 64)
		if err != nil {
			return usagef("--to: %q is not a percentage", *to)
		}
		z, err := must.ZoneNamed(*zone)
		if err != nil {
			return usagef("--zone: %v", err)
		}
		c, err := must.Chaptalise(litres, s, abv, z)
		if err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "To bring %s of must at %s up to %s%%:\n", sys.Write(litres, units.Volume, 0), s.Write(must.Brix), number(abv, 1))
		fmt.Fprintf(e.stdout, "  sucrose        %s\n", sys.Write(c.Sucrose, units.Mass, 1))
		fmt.Fprintf(e.stdout, "  batch after    %s\n", sys.Write(c.Volume, units.Volume, 0))
		fmt.Fprintf(e.stdout, "  raise          %s%% by volume\n", number(c.Raise, 2))
		if !c.Allowed {
			fmt.Fprintf(e.stdout, "Zone %s allows a raise of %s%% at most; this is past it.\n", z.Name, number(z.MaxRaise, 1))
			return errFindings
		}
		if z.Name != "none" {
			fmt.Fprintf(e.stdout, "Within zone %s's %s%%.\n", z.Name, number(z.MaxRaise, 1))
		}
		return nil
	}
	target, err := must.Parse(*to)
	if err != nil {
		return usagef("--to: %v", err)
	}
	d, err := must.WaterBack(litres, s, target)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "To bring %s of must from %s down to %s:\n", sys.Write(litres, units.Volume, 0), s.Write(must.Brix), target.Write(must.Brix))
	fmt.Fprintf(e.stdout, "  water          %s\n", sys.Write(d.Water, units.Volume, 0))
	fmt.Fprintf(e.stdout, "  batch after    %s\n", sys.Write(d.Volume, units.Volume, 0))
	fmt.Fprintf(e.stdout, "  acid after     %s%% of what it was\n", number(d.Acid*100, 0))
	return nil
}

func adjustAcid(e env, sys units.System, litres, from, to, pH float64, product string) error {
	if from == 0 || to == 0 {
		return usagef("an acid correction needs both --acid and --to-acid")
	}
	if product == "" {
		product = "tartaric"
		if to < from {
			product = "bicarbonate"
		}
	}
	a, err := must.AdjustAcid(litres, from, to, pH, product)
	if err != nil {
		return err
	}
	way := "raise"
	if to < from {
		way = "lower"
	}
	fmt.Fprintf(e.stdout, "To %s %s of must from %s to %s g/L as tartaric (%s to %s as sulfuric):\n", way,
		sys.Write(litres, units.Volume, 0), number(from, 1), number(to, 1),
		number(from*must.TartaricToSulfuric, 1), number(to*must.TartaricToSulfuric, 1))
	fmt.Fprintf(e.stdout, "  %-14s %s g/L, %s in all\n", a.Product, number(abs(a.Grams), 2), sys.Write(abs(a.Total), units.Mass, 2))
	fmt.Fprintf(e.stdout, "  pH after       about %s\n", number(a.PH, 2))
	fmt.Fprintln(e.stdout, "Add a part, stir, test again: a must's buffer varies with its potassium.")
	return nil
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
