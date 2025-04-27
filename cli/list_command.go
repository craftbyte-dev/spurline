package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/spurline/rootstock"
	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/variety"
	"github.com/craftbyte-dev/spurline/vineyard"
)

func init() {
	register("list", command{
		summary: "list a vineyard's blocks, with filters and an order",
		usage:   "spurline list [--variety v] [--rootstock r] [--sort id|age|area|yield] [--year Y] [--json] <vineyard.json>",
		run:     listCommand,
	})
	examples["list"] = `spurline list --variety "pinot noir" --sort yield examples/carrow-hill.json`
}

func listCommand(e env, args []string) error {
	fs := flags("list")
	vName := fs.String("variety", "", "only blocks of this variety")
	rName := fs.String("rootstock", "", "only blocks on this rootstock")
	by := fs.String("sort", "id", "order by id, age, area or yield")
	year := fs.Int("year", 0, "the year whose crop to show; the latest picked if not given")
	asJSON := fs.Bool("json", false, "write the blocks as JSON")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	var want variety.Variety
	if *vName != "" {
		if want, err = variety.Named(*vName); err != nil {
			return usagef("--variety: %v", err)
		}
	}
	var stock rootstock.Stock
	if *rName != "" {
		if stock, err = rootstock.Named(*rName); err != nil {
			return usagef("--rootstock: %v", err)
		}
	}
	if *by != "id" && *by != "age" && *by != "area" && *by != "yield" {
		return usagef("--sort is id, age, area or yield, not %q", *by)
	}
	v, _, err := readVineyard(files)
	if err != nil {
		return err
	}
	if *year == 0 {
		*year = latestYear(v)
	}
	var blocks []vineyard.Block
	for _, b := range v.Sorted() {
		bv, _ := variety.Named(b.Variety)
		bs, _ := rootstock.Named(b.Rootstock)
		if (want.Name == "" || bv.Name == want.Name) && (stock.Name == "" || bs.Name == stock.Name) {
			blocks = append(blocks, b)
		}
	}
	yield := func(b vineyard.Block) float64 { return b.Picked(*year) / b.Area }
	switch *by {
	case "age":
		sort.SliceStable(blocks, func(i, j int) bool { return blocks[i].Planted < blocks[j].Planted })
	case "area":
		sort.SliceStable(blocks, func(i, j int) bool { return blocks[i].Area > blocks[j].Area })
	case "yield":
		sort.SliceStable(blocks, func(i, j int) bool { return yield(blocks[i]) > yield(blocks[j]) })
	}
	if *asJSON {
		docs := []map[string]any{}
		for _, b := range blocks {
			docs = append(docs, map[string]any{"id": b.ID, "variety": b.Variety, "rootstock": b.Rootstock, "planted": b.Planted,
				"area_ha": b.Area, "vines": b.Vines, "picked_t": round(b.Picked(*year), 2), "yield_t_ha": round(yield(b), 2)})
		}
		return writeJSON(e, docs)
	}
	if len(blocks) == 0 {
		fmt.Fprintln(e.stdout, "No block matches.")
		return nil
	}
	crop := "crop"
	if *year > 0 {
		crop = fmt.Sprintf("crop %d", *year)
	}
	t := newTable(e.stdout, "block", "name", "variety", "clone", "rootstock", "planted", "area", "vines", "trellis", crop, "yield")
	for _, b := range blocks {
		bv, _ := variety.Named(b.Variety)
		picked, y := "-", "-"
		if t := b.Picked(*year); t > 0 {
			picked, y = sys.Tonnage(t*1000, 1), sys.Write(yield(b), units.Yield, 1)
		}
		t.row(b.ID, b.Name, bv.Name, dash(b.Clone), b.Rootstock, fmt.Sprint(b.Planted), sys.Write(b.Area*1e4, units.Area, 2),
			fmt.Sprint(b.Vines), b.Trellis, picked, y)
	}
	t.flush()
	return nil
}

// dash writes an empty field as a dash.
func dash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
