package cli

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/spurline/crop"
	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("estimate", command{
		summary: "estimate a block's crop from bunch counts on sample vines",
		usage: "spurline estimate --vines N [--missing %] (--bunches \"n,n,...\" | <counts.csv>)\n" +
			"       (--bunch g | --lag g | --variety name) [--correction r] [--area A] [--within %] [--json]",
		run: estimateCommand,
	})
	examples["estimate"] = `spurline estimate --vines 8159 --missing 2% --lag 44g --area 2.05ha examples/carrow-bunch-counts.csv`
}

// readCounts reads a column of counts from a CSV with a header naming it.
func readCounts(r io.Reader, column string) ([]float64, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	cr.Comment = '#'
	head, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("no header: %v", err)
	}
	at := -1
	for i, h := range head {
		if strings.EqualFold(strings.TrimSpace(h), column) {
			at = i
		}
	}
	if at < 0 {
		return nil, fmt.Errorf("no %s column", column)
	}
	var out []float64
	for line := 2; ; line++ {
		cells, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if at >= len(cells) {
			return nil, fmt.Errorf("line %d: no %s", line, column)
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(cells[at]), 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a count", line, cells[at])
		}
		out = append(out, v)
	}
}

// numberList reads numbers separated by commas or spaces.
func numberList(name, text string) ([]float64, error) {
	var out []float64
	for _, f := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' }) {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return nil, usagef("--%s: %q is not a number", name, f)
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil, usagef("--%s: give numbers separated by commas", name)
	}
	return out, nil
}

func estimateCommand(e env, args []string) error {
	fs := flags("estimate")
	vines := fs.Int("vines", 0, "vines in the block")
	missing := fs.String("missing", "0%", "the share of vine positions empty or dead")
	list := fs.String("bunches", "", "bunches counted on each sample vine, separated by commas")
	bunch := fs.String("bunch", "", "a bunch's weight at harvest")
	lag := fs.String("lag", "", "a bunch's weight at the lag phase, doubled for harvest")
	name := fs.String("variety", "", "a variety, for its usual bunch weight")
	corr := fs.Float64("correction", 1, "the block's past ratio of crop picked to crop estimated")
	area := fs.String("area", "", "the block's planted area, for a yield")
	within := fs.String("within", "10%", "the margin the estimate should come within")
	asJSON := fs.Bool("json", false, "write the estimate as JSON")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	var counts []float64
	switch {
	case *list != "" && len(files) > 0:
		return usagef("give the counts with --bunches or in a file, not both")
	case len(files) > 1:
		return usagef("name one file of counts")
	case len(files) == 1:
		f, err := os.Open(files[0])
		if err != nil {
			return err
		}
		counts, err = readCounts(f, "bunches")
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", files[0], err)
		}
	case *list != "":
		if counts, err = numberList("bunches", *list); err != nil {
			return err
		}
	default:
		return usagef("give the bunch counts with --bunches or in a file")
	}
	stats, err := crop.Describe(counts)
	if err != nil {
		return err
	}
	in := crop.Inputs{Vines: *vines, Bunches: stats, Correction: *corr}
	if in.Missing, err = percent("missing", *missing); err != nil {
		return err
	}
	given := 0
	for _, s := range []string{*bunch, *lag, *name} {
		if s != "" {
			given++
		}
	}
	if given != 1 {
		return usagef("give one of --bunch, --lag or --variety for the bunch weight")
	}
	weight := "the bunch weight given"
	switch {
	case *bunch != "":
		if in.Bunch, err = units.Positive(*bunch, units.Mass); err != nil {
			return usagef("--bunch: %v", err)
		}
	case *lag != "":
		w, err := units.Positive(*lag, units.Mass)
		if err != nil {
			return usagef("--lag: %v", err)
		}
		in.Bunch, weight = crop.FromLag(w), "twice the lag phase weight"
	default:
		v, err := variety.Named(*name)
		if err != nil {
			return usagef("--variety: %v", err)
		}
		in.Bunch, weight = v.Cluster/1000, v.Name+"'s usual bunch"
	}
	if *area != "" {
		if in.Area, err = units.Positive(*area, units.Area); err != nil {
			return usagef("--area: %v", err)
		}
	}
	want, err := percent("within", *within)
	if err != nil {
		return err
	}
	est, err := crop.Make(in)
	if err != nil {
		return err
	}
	if *asJSON {
		doc := map[string]any{"crop_kg": round(est.Crop, 0), "per_vine_kg": round(est.PerVine, 2),
			"low_kg": round(est.Low, 0), "margin": round(est.Margin, 3), "vines_counted": stats.N,
			"bunches_mean": round(stats.Mean, 2), "bunch_kg": round(in.Bunch, 3)}
		if !math.IsInf(est.High, 1) {
			doc["high_kg"] = round(est.High, 0)
		}
		if in.Area > 0 {
			doc["yield_t_ha"] = round(est.Yield, 2)
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "From %s, a mean of %s bunches a vine, and %s of %s:\n\n", plural(stats.N, "vine"),
		number(stats.Mean, 1), weight, number(in.Bunch*1000, 0)+" g")
	t := newTable(e.stdout, "the estimate", "")
	t.row("crop", sys.Tonnage(est.Crop, 1))
	if math.IsInf(est.High, 1) {
		t.row("range", "none from a single vine")
	} else {
		t.row("range", fmt.Sprintf("%s to %s, within %s%%", sys.Tonnage(est.Low, 1), sys.Tonnage(est.High, 1), number(est.Margin*100, 0)))
	}
	t.row("on each vine", sys.Write(est.PerVine, units.Mass, 2))
	if in.Area > 0 {
		t.row("yield", sys.Write(est.Yield, units.Yield, 1))
	}
	t.row("vines bearing", number(est.Bearing, 0))
	if est.Adjusted {
		t.row("correction", "times "+number(*corr, 2)+" from the block's record")
	}
	t.flush()
	if est.Margin > want && stats.N > 1 {
		n, err := crop.SampleSize(stats.CV(), want)
		if err == nil {
			fmt.Fprintf(e.stdout, "\nThe counts vary by %s%%; count %d vines to come within %s%%.\n", number(stats.CV()*100, 0), n, number(want*100, 0))
		}
	}
	return nil
}
