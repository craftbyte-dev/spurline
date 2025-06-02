package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/craftbyte-dev/spurline/nutrition"
)

func init() {
	register("petiole", command{
		summary: "judge petiole analyses against the sufficiency ranges for the stage",
		usage:   "spurline petiole [--stage bloom|veraison] <results.csv>",
		run:     petioleCommand,
	})
	examples["petiole"] = `spurline petiole --stage bloom examples/carrow-petioles-2024.csv`
}

func petioleCommand(e env, args []string) error {
	fs := flags("petiole")
	stage := fs.String("stage", "bloom", "the stage the petioles were taken at: bloom or veraison")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	ranges, ok := nutrition.Ranges[strings.ToLower(*stage)]
	if !ok {
		return usagef("--stage is bloom or veraison, not %q", *stage)
	}
	if len(files) != 1 {
		return usagef("name one file of results")
	}
	f, err := os.Open(files[0])
	if err != nil {
		return err
	}
	samples, err := nutrition.ReadLab(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", files[0], err)
	}
	header := []string{"block"}
	for _, r := range ranges {
		header = append(header, r.Nutrient)
	}
	header = append(header, "K:Mg")
	t := newTable(e.stdout, header...)
	var findings []string
	for _, s := range samples {
		j, err := nutrition.Judge(*stage, s.Values)
		if err != nil {
			return fmt.Errorf("%s, block %s: %w", files[0], s.Block, err)
		}
		cells := []string{s.Block}
		for _, r := range ranges {
			c := "-"
			for _, n := range j.Nutrients {
				if n.Range.Nutrient == r.Nutrient {
					c = fmt.Sprintf("%g", n.Value) + mark(n.Level)
				}
			}
			cells = append(cells, c)
		}
		cells = append(cells, cell(j.KMg, 1))
		t.row(cells...)
		for _, f := range j.Findings {
			findings = append(findings, s.Block+": "+f)
		}
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\nRanges at %s:", strings.ToLower(*stage))
	for _, r := range ranges {
		fmt.Fprintf(e.stdout, " %s %g to %g%s;", r.Nutrient, r.Low, r.High, map[string]string{"%": "%", "ppm": " ppm"}[r.Unit])
	}
	fmt.Fprintln(e.stdout, " - for low, -- deficient, + high.")
	writeFindings(e, findings, "Every block is within its ranges.")
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}

// mark writes a nutrient level as a sign after its value.
func mark(l nutrition.Level) string {
	switch l {
	case nutrition.Deficient:
		return " --"
	case nutrition.Low:
		return " -"
	case nutrition.High:
		return " +"
	}
	return ""
}
