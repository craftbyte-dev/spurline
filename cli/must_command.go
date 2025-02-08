package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/spurline/must"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("must", command{
		summary: "read a must's sugar on every scale, with the alcohol it will make",
		usage: "spurline must [--temperature T --calibrated T] [--solids g/L] [--per-degree g/L] [--json] <reading>\n" +
			"       spurline must --original <reading> --now <brix>",
		run: mustCommand,
	})
	examples["must"] = `spurline must --temperature 27C 1.096`
}

func mustCommand(e env, args []string) error {
	fs := flags("must")
	temp := fs.String("temperature", "", "the must's temperature when a hydrometer was read")
	cal := fs.String("calibrated", "20C", "the temperature the hydrometer is calibrated at")
	solids := fs.Float64("solids", must.NonSugarSolids, "dissolved solids that will not ferment, g/L")
	perDegree := fs.Float64("per-degree", must.SugarPerDegree, "sugar that makes one percent of alcohol, g/L")
	original := fs.String("original", "", "the must's reading before the ferment, for a refractometer reading now")
	now := fs.String("now", "", "a refractometer's Brix partway through the ferment")
	asJSON := fs.Bool("json", false, "write the figures as JSON")
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *original != "" || *now != "" {
		if len(words) > 0 {
			return usagef("give a refractometer reading with --original and --now, not %s", strings.Join(words, " "))
		}
		return fermentReading(e, *original, *now, *asJSON)
	}
	if len(words) == 0 {
		return usagef("give a reading, such as 23.5brix, 1.098 or 95oe")
	}
	s, err := must.Parse(strings.Join(words, " "))
	if err != nil {
		return usagef("%v", err)
	}
	corrected := false
	if *temp != "" {
		c, err := units.Parse(*temp, units.Temperature)
		if err != nil {
			return usagef("--temperature: %v", err)
		}
		k, err := units.Parse(*cal, units.Temperature)
		if err != nil {
			return usagef("--calibrated: %v", err)
		}
		sg, err := must.CorrectHydrometer(s.In(must.SpecificGravity), c, k)
		if err != nil {
			return err
		}
		s = must.From(sg, must.SpecificGravity)
		corrected = true
	}
	p, err := must.PotentialOf(s, *solids, *perDegree)
	if err != nil {
		return usagef("%v", err)
	}
	if *asJSON {
		return writeJSON(e, map[string]any{
			"brix": round(s.Brix, 2), "sg": round(s.In(must.SpecificGravity), 4),
			"oechsle": round(s.In(must.Oechsle), 1), "baume": round(s.In(must.Baume), 2),
			"sugar_g_l": round(p.Sugar, 1), "potential_abv": round(p.Alcohol, 2), "corrected": corrected,
		})
	}
	t := newTable(e.stdout, "scale", "reading")
	for _, sc := range []must.Scale{must.Brix, must.SpecificGravity, must.Oechsle, must.Baume} {
		t.row(sc.String(), s.Write(sc))
	}
	t.flush()
	fmt.Fprintln(e.stdout)
	if corrected {
		fmt.Fprintf(e.stdout, "Corrected from %s to the hydrometer's %s.\n", *temp, *cal)
	}
	fmt.Fprintf(e.stdout, "Dissolved solids %s g/L, of which %s g/L will ferment.\n", number(p.Solids, 0), number(p.Sugar, 0))
	fmt.Fprintf(e.stdout, "Fermented dry it makes %s%% alcohol by volume, at %s g/L for each degree.\n",
		number(p.Alcohol, 1), number(*perDegree, 2))
	return nil
}

func fermentReading(e env, original, now string, asJSON bool) error {
	if original == "" || now == "" {
		return usagef("a refractometer reading needs both --original and --now")
	}
	o, err := must.Parse(original)
	if err != nil {
		return usagef("--original: %v", err)
	}
	n, err := must.Parse(now)
	if err != nil {
		return usagef("--now: %v", err)
	}
	f, err := must.Refractometer(o.Brix, n.Brix)
	if err != nil {
		return err
	}
	if asJSON {
		return writeJSON(e, map[string]any{
			"sg": round(f.Gravity, 4), "abv": round(f.Alcohol, 2), "sugar_left": round(f.Left, 3),
		})
	}
	fmt.Fprintf(e.stdout, "A must of %s reading %s on a refractometer now:\n", o.Write(must.Brix), n.Write(must.Brix))
	fmt.Fprintf(e.stdout, "  true gravity     SG %s\n", number(f.Gravity, 3))
	fmt.Fprintf(e.stdout, "  alcohol so far   %s%%\n", number(f.Alcohol, 1))
	fmt.Fprintf(e.stdout, "  sugar left       %s%% of the start\n", number(f.Left*100, 0))
	if f.Left < 0.02 {
		fmt.Fprintln(e.stdout, "The ferment is dry or nearly so; confirm with a hydrometer or a sugar test.")
	}
	return nil
}
