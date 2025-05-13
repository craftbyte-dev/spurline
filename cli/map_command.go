package cli

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"

	"github.com/craftbyte-dev/spurline/svg"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("map", command{
		summary: "draw a map of a vineyard's blocks, coloured by variety, age or yield",
		usage:   "spurline map [--colour variety|rootstock|age|yield] [--year Y] --svg file <vineyard.json>",
		run:     mapCommand,
	})
	examples["map"] = `spurline map --colour yield --svg map.svg examples/carrow-hill.json`
}

// redShades and whiteShades colour varieties on a map, reds in purples and whites in
// golds, so the two read apart at a glance.
var (
	redShades   = []string{"#7b2d5b", "#a0476e", "#5c2a4a", "#c27a99", "#8e3b3b", "#b45f5f"}
	whiteShades = []string{"#d9c25a", "#e8d98e", "#b8a23d", "#efe6b0", "#c9b36b", "#a8b85a"}
)

func mapCommand(e env, args []string) error {
	fs := flags("map")
	by := fs.String("colour", "variety", "colour blocks by variety, rootstock, age or yield")
	year := fs.Int("year", 0, "the year whose yield to colour by; the latest picked if not given")
	drawing := fs.String("svg", "", "the file to draw the map into")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *drawing == "" {
		return usagef("name the --svg file to draw the map into")
	}
	switch *by {
	case "variety", "rootstock", "age", "yield":
	default:
		return usagef("--colour is variety, rootstock, age or yield, not %q", *by)
	}
	v, name, err := readVineyard(files)
	if err != nil {
		return err
	}
	if *year == 0 {
		*year = latestYear(v)
	}
	blocks := v.Sorted()
	var mb []svg.MapBlock
	var legend []svg.LegendItem
	colours := map[string]string{}
	reds, whites, others := 0, 0, 0
	keyOf := func(i int) string {
		b := blocks[i]
		if *by == "rootstock" {
			return b.Rootstock
		}
		vr, _ := variety.Named(b.Variety)
		return vr.Name
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	value := func(i int) float64 {
		b := blocks[i]
		if *by == "age" {
			return float64(*year - b.Planted)
		}
		return b.Picked(*year) / b.Area
	}
	for i := range blocks {
		if *by == "age" || *by == "yield" {
			lo, hi = math.Min(lo, value(i)), math.Max(hi, value(i))
		}
	}
	for i, b := range blocks {
		m := svg.MapBlock{ID: b.ID, Area: b.Area * 1e4, Corners: append([][2]float64(nil), b.Corners...)}
		switch *by {
		case "variety", "rootstock":
			k := keyOf(i)
			if _, ok := colours[k]; !ok {
				vr, _ := variety.Named(b.Variety)
				switch {
				case *by == "variety" && vr.Colour == "red":
					colours[k] = redShades[reds%len(redShades)]
					reds++
				case *by == "variety":
					colours[k] = whiteShades[whites%len(whiteShades)]
					whites++
				default:
					colours[k] = svg.Palette[others%len(svg.Palette)]
					others++
				}
				legend = append(legend, svg.LegendItem{Colour: colours[k], Label: k})
			}
			m.Colour, m.Label = colours[k], k
		default:
			share := 0.5
			if hi > lo {
				share = (value(i) - lo) / (hi - lo)
			}
			m.Colour = svg.Ramp(share)
			if *by == "age" {
				m.Label = fmt.Sprintf("%d years", int(value(i)))
			} else {
				m.Label = number(value(i), 1) + " t/ha"
			}
		}
		mb = append(mb, m)
	}
	if *by == "age" || *by == "yield" {
		unit, decimals := " years", 0
		if *by == "yield" {
			unit, decimals = " t/ha", 1
		}
		legend = []svg.LegendItem{{Colour: svg.Ramp(0), Label: number(lo, decimals) + unit},
			{Colour: svg.Ramp(1), Label: number(hi, decimals) + unit}}
	}
	sort.SliceStable(legend, func(i, j int) bool { return legend[i].Label < legend[j].Label })
	title := fmt.Sprintf("%s by %s", v.Name, *by)
	if *by == "yield" || *by == "age" {
		title += fmt.Sprintf(", %d", *year)
	}
	if err := writeFile(*drawing, svg.Map(title, mb, legend)); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "Drew %s of %s, by %s, into %s.\n", plural(len(blocks), "block"), filepath.Base(name), *by, *drawing)
	return nil
}
