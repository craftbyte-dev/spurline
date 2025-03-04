package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/spurline/establish"
	"github.com/craftbyte-dev/spurline/trellis"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("bill", command{
		summary: "count the vines, posts, wire and drip line a block takes to plant",
		usage: "spurline bill --system name --rows D --vines D (--length L --width W | --corners ...) [--spares %]\n" +
			"       [--coil D] [--emitters N] [--end anchor|strut|brace] [--guards=false] [--json]",
		run: billCommand,
	})
	examples["bill"] = `spurline bill --system VSP --rows 2.5m --vines 1m --length 212m --width 105m --spares 4%`
}

// percent reads a share written as 5% or 0.05.
func percent(name, text string) (float64, error) {
	t := strings.TrimSpace(text)
	scale := 1.0
	if p, ok := strings.CutSuffix(t, "%"); ok {
		t, scale = strings.TrimSpace(p), 0.01
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0, usagef("--%s: %q is not a share, such as 5%%", name, text)
	}
	return v * scale, nil
}

func billCommand(e env, args []string) error {
	fs := flags("bill")
	lf := addLayoutFlags(fs)
	name := fs.String("system", "", "the training system")
	spares := fs.String("spares", "5%", "extra vines for first year losses")
	coil := fs.String("coil", "650m", "the wire on a coil")
	emitters := fs.Int("emitters", 1, "drippers for each vine")
	end := fs.String("end", "anchor", "the end assembly: anchor, strut or brace")
	guards := fs.Bool("guards", true, "a guard around each young vine")
	asJSON := fs.Bool("json", false, "write the bill as JSON")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	if *name == "" {
		return usagef("name the training --system")
	}
	ts, err := trellis.Named(*name)
	if err != nil {
		return usagef("--system: %v", err)
	}
	o := establish.DefaultOptions()
	if o.Spares, err = percent("spares", *spares); err != nil {
		return err
	}
	if o.Coil, err = units.Positive(*coil, units.Length); err != nil {
		return usagef("--coil: %v", err)
	}
	o.Emitters, o.Assemblies, o.Guards = *emitters, strings.ToLower(*end), *guards
	l, err := lf.lay()
	if err != nil {
		return err
	}
	items, err := establish.Bill(l, ts, o)
	if err != nil {
		return err
	}
	if *asJSON {
		var docs []map[string]any
		for _, it := range items {
			docs = append(docs, map[string]any{"item": it.Name, "quantity": it.Quantity, "unit": it.Unit, "note": it.Note})
		}
		return writeJSON(e, docs)
	}
	fmt.Fprintf(e.stdout, "To plant %d rows of %d vines on %s:\n\n", len(l.Rows), l.Vines, ts.Name)
	t := newTable(e.stdout, "item", "quantity", "note")
	for _, it := range items {
		qty := number(it.Quantity, 0)
		if it.Unit == "m" {
			qty = sys.Write(it.Quantity, units.Length, 0)
		}
		t.row(it.Name, qty, it.Note)
	}
	t.flush()
	return nil
}
