package cli

import (
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/vineyard"
)

func init() {
	register("yields", command{
		summary: "set each block's crops by season against their estimates",
		usage:   "spurline yields [--block id] [--json] <vineyard.json>",
		run:     yieldsCommand,
	})
	examples["yields"] = `spurline yields examples/carrow-hill.json`
}

func yieldsCommand(e env, args []string) error {
	fs := flags("yields")
	id := fs.String("block", "", "one block; every block if not given")
	asJSON := fs.Bool("json", false, "write the seasons as JSON")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	v, _, err := readVineyard(files)
	if err != nil {
		return err
	}
	blocks := v.Sorted()
	if *id != "" {
		b, ok := v.Block(*id)
		if !ok {
			return fmt.Errorf("no block %q in %s", *id, v.Name)
		}
		blocks = []vineyard.Block{b}
	}
	if *asJSON {
		docs := []map[string]any{}
		for _, b := range blocks {
			for _, s := range b.Seasons() {
				doc := map[string]any{"block": b.ID, "year": s.Year, "picked_t": round(s.Picked, 2), "yield_t_ha": round(s.Yield, 2)}
				if s.Estimate > 0 {
					doc["estimate_t"] = s.Estimate
					doc["accuracy"] = round(s.Accuracy(), 3)
				}
				if !math.IsNaN(s.Brix) {
					doc["brix"] = round(s.Brix, 1)
				}
				docs = append(docs, doc)
			}
		}
		return writeJSON(e, docs)
	}
	totals := map[int]float64{}
	t := newTable(e.stdout, "block", "year", "picked", "yield", "estimate", "picked of it", "brix")
	for _, b := range blocks {
		for _, s := range b.Seasons() {
			est, acc := "-", "-"
			if s.Estimate > 0 {
				est, acc = sys.Tonnage(s.Estimate*1000, 1), number(s.Accuracy()*100, 0)+"%"
			}
			t.row(b.ID, fmt.Sprint(s.Year), sys.Tonnage(s.Picked*1000, 1), sys.Write(s.Yield, units.Yield, 1), est, acc, cell(s.Brix, 1))
			totals[s.Year] += s.Picked
		}
	}
	t.flush()
	if len(totals) == 0 {
		fmt.Fprintln(e.stdout, "\nNo harvests are recorded.")
		return nil
	}
	if len(blocks) > 1 {
		var years []int
		for y := range totals {
			years = append(years, y)
		}
		sort.Ints(years)
		fmt.Fprintln(e.stdout)
		tt := newTable(e.stdout, "year", "the vineyard picked")
		for _, y := range years {
			tt.row(fmt.Sprint(y), sys.Tonnage(totals[y]*1000, 1))
		}
		tt.flush()
	}
	fmt.Fprintln(e.stdout, "\nFor next season's estimate, multiply by each block's record of picked to estimated:")
	ct := newTable(e.stdout, "block", "correction")
	for _, b := range blocks {
		ct.row(b.ID, number(b.Correction(), 2))
	}
	ct.flush()
	return nil
}
