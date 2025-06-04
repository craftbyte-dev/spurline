package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/craftbyte-dev/spurline/nutrition"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("feed", command{
		summary: "plan the season's fertiliser from the crop and the petioles",
		usage: "spurline feed (--crop t/ha [--area A] | --block id <vineyard.json>) [--prunings] [--petioles file --stage s]\n" +
			"       [--n-with p] [--p-with p] [--k-with p] [--mg-with p]",
		run: feedCommand,
	})
	examples["feed"] = `spurline feed --block B4 --petioles examples/carrow-petioles-2024.csv examples/carrow-hill.json`
}

func feedCommand(e env, args []string) error {
	fs := flags("feed")
	cropText := fs.String("crop", "", "the crop to plan for, as 8t/ha")
	areaText := fs.String("area", "", "the block's area, for the totals")
	id := fs.String("block", "", "a block of the record, to take its last crop and area")
	prunings := fs.Bool("prunings", false, "the prunings are carried off rather than mulched")
	petioles := fs.String("petioles", "", "a laboratory's petiole results")
	stage := fs.String("stage", "bloom", "the stage the petioles were taken at")
	with := map[string]*string{
		"N":  fs.String("n-with", "urea", "the nitrogen fertiliser"),
		"P":  fs.String("p-with", "map", "the phosphate fertiliser"),
		"K":  fs.String("k-with", "potassium sulfate", "the potash fertiliser"),
		"Mg": fs.String("mg-with", "magnesium sulfate", "the magnesium fertiliser"),
	}
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	var crop, area float64
	label := ""
	switch {
	case *id != "" && *cropText != "":
		return usagef("give a --crop, or a --block of a record, not both")
	case *id != "":
		v, _, err := readVineyard(files)
		if err != nil {
			return err
		}
		b, ok := v.Block(*id)
		if !ok {
			return fmt.Errorf("no block %q in %s", *id, v.Name)
		}
		ss := b.Seasons()
		if len(ss) == 0 {
			return fmt.Errorf("block %s has no crop recorded to plan from", b.ID)
		}
		last := ss[len(ss)-1]
		crop, area, label = last.Yield, b.Area*1e4, fmt.Sprintf("block %s, from its %d crop", b.ID, last.Year)
	case *cropText != "":
		if len(files) > 0 {
			return usagef("a --crop takes no record")
		}
		if crop, err = units.Parse(*cropText, units.Yield); err != nil {
			return usagef("--crop: %v", err)
		}
		if *areaText != "" {
			if area, err = units.Positive(*areaText, units.Area); err != nil {
				return usagef("--area: %v", err)
			}
		}
	default:
		return usagef("give the --crop to plan for, or a --block of a record")
	}
	var judged nutrition.Judgement
	if *petioles != "" {
		f, err := os.Open(*petioles)
		if err != nil {
			return err
		}
		samples, err := nutrition.ReadLab(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", *petioles, err)
		}
		var found *nutrition.Sample
		for i := range samples {
			if *id == "" || strings.EqualFold(samples[i].Block, *id) {
				found = &samples[i]
				break
			}
		}
		if found == nil {
			return fmt.Errorf("%s has no results for block %s", *petioles, *id)
		}
		if judged, err = nutrition.Judge(*stage, found.Values); err != nil {
			return err
		}
	}
	needs, err := nutrition.Plan(crop, *prunings, judged)
	if err != nil {
		return err
	}
	if label == "" {
		label = "a crop of " + sys.Write(crop, units.Yield, 1)
	}
	fmt.Fprintf(e.stdout, "Fertiliser for %s:\n\n", label)
	header := []string{"nutrient", "taken off", "petioles", "to apply", "as", "product"}
	if area > 0 {
		header = append(header, "for the block")
	}
	t := newTable(e.stdout, header...)
	for _, n := range needs {
		p, err := nutrition.ProductNamed(*with[n.Nutrient])
		if err != nil {
			return usagef("--%s-with: %v", strings.ToLower(n.Nutrient), err)
		}
		dose, err := nutrition.Dose(p, n.Nutrient, n.Apply)
		if err != nil {
			return usagef("--%s-with: %v", strings.ToLower(n.Nutrient), err)
		}
		call := "-"
		if n.Factor != 1 {
			call = "times " + number(n.Factor, 1)
		}
		cells := []string{n.Nutrient, perHa(sys, n.Removed), call, perHa(sys, n.Apply), p.Name + " " + p.Label, perHa(sys, dose)}
		if area > 0 {
			cells = append(cells, sys.Write(dose*area/1e4, units.Mass, 0))
		}
		t.row(cells...)
	}
	t.flush()
	fmt.Fprintln(e.stdout, "\nSplit nitrogen between budburst and bloom; potash and magnesium can go on after harvest.")
	return nil
}

// perHa writes kg a hectare, or pounds an acre in US units.
func perHa(sys units.System, kg float64) string {
	if sys.Name == "us" {
		return number(kg/units.Pound*units.Acre/units.Hectare, 1) + " lb/acre"
	}
	return number(kg, 1) + " kg/ha"
}
