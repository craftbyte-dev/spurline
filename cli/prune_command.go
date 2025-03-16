package cli

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/spurline/prune"
	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("prune", command{
		summary: "judge a vine's balance at pruning, or set the buds for a target crop",
		usage: "spurline prune --wood kg [--canes N] [--crop kg] --vines D [--formula f]\n" +
			"       spurline prune --vines D [--formula f] <samples.csv>\n" +
			"       spurline prune --target kg (--bunch g | --variety name) [--per-shoot N] [--burst %]",
		run: pruneCommand,
	})
	examples["prune"] = `spurline prune --wood 0.62kg --canes 21 --crop 4.1kg --vines 1.2m`
}

// pruneSample is one vine of a pruning sample file.
type pruneSample struct {
	name string
	vine prune.Vine
}

// readPruneSamples reads a CSV of vines: a name, the pruning weight in kg, and optionally the
// canes and last season's crop in kg.
func readPruneSamples(r io.Reader) ([]pruneSample, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	cr.Comment = '#'
	head, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("no header: %v", err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	if _, ok := col["wood"]; !ok {
		return nil, fmt.Errorf("no wood column; a sample file needs vine and wood, with canes and crop if counted")
	}
	var out []pruneSample
	for line := 2; ; line++ {
		cells, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		get := func(name string) (float64, bool, error) {
			i, ok := col[name]
			if !ok || i >= len(cells) || strings.TrimSpace(cells[i]) == "" {
				return 0, false, nil
			}
			v, err := strconv.ParseFloat(strings.TrimSpace(cells[i]), 64)
			if err != nil {
				return 0, false, fmt.Errorf("line %d: %s %q is not a number", line, name, cells[i])
			}
			return v, true, nil
		}
		s := pruneSample{name: fmt.Sprint(line - 1)}
		if i, ok := col["vine"]; ok && i < len(cells) {
			s.name = strings.TrimSpace(cells[i])
		}
		wood, ok, err := get("wood")
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("line %d: no wood weight", line)
		}
		s.vine.Wood = wood
		canes, _, err := get("canes")
		if err != nil {
			return nil, err
		}
		s.vine.Canes = int(canes)
		if s.vine.Crop, _, err = get("crop"); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the sample file has no vines")
	}
	return out, nil
}

func pruneCommand(e env, args []string) error {
	fs := flags("prune")
	wood := fs.String("wood", "", "the pruning weight of a vine")
	canes := fs.Int("canes", 0, "canes pruned off the vine")
	crop := fs.String("crop", "", "the vine's crop last season")
	vines := fs.String("vines", "", "the distance between vines")
	formula := fs.String("formula", "vinifera", "the balanced pruning formula: vinifera, hybrid, large hybrid or concord")
	target := fs.String("target", "", "a crop to aim at on each vine, to set buds for")
	bunch := fs.String("bunch", "", "a bunch's weight at harvest")
	name := fs.String("variety", "", "a variety, for its bunch weight")
	perShoot := fs.Float64("per-shoot", 1.5, "bunches on each shoot")
	burst := fs.String("burst", "90%", "the share of buds that burst")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *target != "" {
		if len(files) > 0 || *wood != "" {
			return usagef("set buds for a --target on its own")
		}
		return budsForTarget(e, *target, *bunch, *name, *perShoot, *burst)
	}
	f, ok := prune.Formulas[strings.ToLower(*formula)]
	if !ok {
		return usagef("--formula is vinifera, hybrid, large hybrid or concord, not %q", *formula)
	}
	if *vines == "" {
		return usagef("give the distance between --vines")
	}
	spacing, err := units.Positive(*vines, units.Length)
	if err != nil {
		return usagef("--vines: %v", err)
	}
	if len(files) > 1 {
		return usagef("name one sample file")
	}
	if len(files) == 1 {
		if *wood != "" {
			return usagef("give a vine's --wood or a sample file, not both")
		}
		return pruneSamples(e, files[0], spacing, f)
	}
	if *wood == "" {
		return usagef("give the pruning weight with --wood, or a sample file")
	}
	v := prune.Vine{Canes: *canes}
	if v.Wood, err = units.Positive(*wood, units.Mass); err != nil {
		return usagef("--wood: %v", err)
	}
	if *crop != "" {
		if v.Crop, err = units.Parse(*crop, units.Mass); err != nil {
			return usagef("--crop: %v", err)
		}
	}
	a, err := prune.Assess(v, spacing, f)
	if err != nil {
		return err
	}
	t := newTable(e.stdout, "at pruning", "", "target")
	if v.Crop > 0 {
		t.row("Ravaz index", number(a.Ravaz, 1), fmt.Sprintf("%g to %g", prune.MinRavaz, prune.MaxRavaz))
	}
	t.row("wood a metre", number(a.PerMetre, 2)+" kg", fmt.Sprintf("%g to %g kg", prune.MinWood, prune.MaxWood))
	if v.Canes > 0 {
		t.row("mean cane", number(a.Cane*1000, 0)+" g", "20 to 40 g")
	}
	t.row("buds to leave", number(a.Buds, 0), fmt.Sprintf("%s formula, %g + %g", *formula, f.First, f.Each))
	t.flush()
	writeFindings(e, a.Findings, "The vine is in balance.")
	if len(a.Findings) > 0 {
		return errFindings
	}
	return nil
}

func pruneSamples(e env, path string, spacing float64, f prune.Formula) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	samples, err := readPruneSamples(file)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	t := newTable(e.stdout, "vine", "wood", "crop", "Ravaz", "buds", "finding")
	var mean prune.Vine
	flagged := 0
	for _, s := range samples {
		a, err := prune.Assess(s.vine, spacing, f)
		if err != nil {
			return fmt.Errorf("%s, vine %s: %w", path, s.name, err)
		}
		ravaz := "-"
		if s.vine.Crop > 0 {
			ravaz = number(a.Ravaz, 1)
		}
		first := ""
		if len(a.Findings) > 0 {
			first = a.Findings[0]
			if _, after, ok := strings.Cut(first, ": "); ok {
				first, _, _ = strings.Cut(after, ";")
			}
			flagged++
		}
		t.row(s.name, number(s.vine.Wood, 2)+" kg", number(s.vine.Crop, 1)+" kg", ravaz, number(a.Buds, 0), first)
		mean.Wood += s.vine.Wood
		mean.Crop += s.vine.Crop
		mean.Canes += s.vine.Canes
	}
	t.flush()
	n := float64(len(samples))
	mean.Wood /= n
	mean.Crop /= n
	mean.Canes = int(float64(mean.Canes)/n + 0.5)
	a, err := prune.Assess(mean, spacing, f)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "\nThe mean of %d vines: %s kg of wood, Ravaz %s, %s buds to leave; %s out of balance.\n",
		len(samples), number(mean.Wood, 2), number(a.Ravaz, 1), number(a.Buds, 0), plural(flagged, "vine"))
	writeFindings(e, a.Findings, "The block is in balance on the mean.")
	if len(a.Findings) > 0 {
		return errFindings
	}
	return nil
}

func budsForTarget(e env, target, bunch, name string, perShoot float64, burst string) error {
	kg, err := units.Positive(target, units.Mass)
	if err != nil {
		return usagef("--target: %v", err)
	}
	var b float64
	switch {
	case bunch != "" && name != "":
		return usagef("give a --bunch weight or a --variety, not both")
	case bunch != "":
		if b, err = units.Positive(bunch, units.Mass); err != nil {
			return usagef("--bunch: %v", err)
		}
	case name != "":
		v, err := variety.Named(name)
		if err != nil {
			return usagef("--variety: %v", err)
		}
		b = v.Cluster / 1000
	default:
		return usagef("give a --bunch weight or a --variety to take one from")
	}
	share, err := percent("burst", burst)
	if err != nil {
		return err
	}
	p, err := prune.BudsFor(kg, b, perShoot, share)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "For %s a vine from %s bunches, %s to a shoot:\n", number(kg, 1)+" kg", number(b*1000, 0)+" g", number(perShoot, 1))
	fmt.Fprintf(e.stdout, "  shoots wanted   %s\n", number(p.Shoots, 0))
	fmt.Fprintf(e.stdout, "  buds to leave   %s, with %s%% bursting\n", number(p.Buds, 0), number(share*100, 0))
	return nil
}
