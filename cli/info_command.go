package cli

import (
	"fmt"
	"sort"

	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("info", command{
		summary: "summarise a vineyard record: its blocks, plantings and last crop",
		usage:   "spurline info [--json] <vineyard.json>",
		run:     infoCommand,
	})
	examples["info"] = `spurline info examples/carrow-hill.json`
}

func infoCommand(e env, args []string) error {
	fs := flags("info")
	asJSON := fs.Bool("json", false, "write the summary as JSON")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	v, name, err := readVineyard(files)
	if err != nil {
		return err
	}
	var area float64
	var vines int
	byVariety := map[string]float64{}
	year := latestYear(v)
	var picked, pickedArea float64
	oldest, newest := 3000, 0
	for _, b := range v.Blocks {
		area += b.Area
		vines += b.Vines
		vr, _ := variety.Named(b.Variety)
		byVariety[vr.Name] += b.Area
		oldest, newest = min(oldest, b.Planted), max(newest, b.Planted)
		if year > 0 {
			if t := b.Picked(year); t > 0 {
				picked += t
				pickedArea += b.Area
			}
		}
	}
	names := make([]string, 0, len(byVariety))
	for n := range byVariety {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return byVariety[names[i]] > byVariety[names[j]] })
	if *asJSON {
		doc := map[string]any{"name": v.Name, "file": name, "latitude": v.Latitude, "blocks": len(v.Blocks),
			"area_ha": round(area, 2), "vines": vines, "planted_from": oldest, "planted_to": newest}
		shares := map[string]float64{}
		for _, n := range names {
			shares[n] = round(byVariety[n], 2)
		}
		doc["varieties_ha"] = shares
		if year > 0 {
			doc["year"] = year
			doc["picked_t"] = round(picked, 2)
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "%s, %s\n\n", v.Name, name)
	t := newTable(e.stdout, "the vineyard", "")
	t.row("latitude", number(v.Latitude, 2))
	if v.Elevation != 0 {
		t.row("elevation", sys.Write(v.Elevation, units.Length, 0))
	}
	t.row("blocks", fmt.Sprint(len(v.Blocks)))
	t.row("planted", sys.Write(area*1e4, units.Area, 2))
	t.row("vines", fmt.Sprintf("%d, %s", vines, sys.Density(float64(vines)/area, "vines")))
	if oldest == newest {
		t.row("planted in", fmt.Sprint(oldest))
	} else {
		t.row("planted from", fmt.Sprintf("%d to %d", oldest, newest))
	}
	if year > 0 {
		t.row(fmt.Sprintf("picked in %d", year), fmt.Sprintf("%s, %s on the blocks picked", sys.Tonnage(picked*1000, 1),
			sys.Write(picked/pickedArea, units.Yield, 1)))
	}
	t.flush()
	fmt.Fprintln(e.stdout)
	vt := newTable(e.stdout, "variety", "area", "share")
	for _, n := range names {
		vt.row(n, sys.Write(byVariety[n]*1e4, units.Area, 2), number(byVariety[n]/area*100, 0)+"%")
	}
	vt.flush()
	return nil
}
