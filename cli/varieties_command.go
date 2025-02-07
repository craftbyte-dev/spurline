package cli

import (
	"sort"
	"strings"

	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("varieties", command{
		summary: "list the grape varieties, or show one",
		usage:   "spurline varieties [--colour red|white] [--sort name|ripe|yield] [--json] [variety]",
		run:     varietiesCommand,
	})
	examples["varieties"] = `spurline varieties --colour red --sort ripe`
}

func varietiesCommand(e env, args []string) error {
	fs := flags("varieties")
	colour := fs.String("colour", "", "only red or white varieties")
	by := fs.String("sort", "name", "order by name, ripe (the heat to ripen) or yield")
	asJSON := fs.Bool("json", false, "write the catalogue as JSON")
	us := unitsFlag(fs)
	names, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		v, err := variety.Named(strings.Join(names, " "))
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(e, varietyDoc(v))
		}
		showVariety(e, v, sys)
		return nil
	}
	if *colour != "" && *colour != "red" && *colour != "white" {
		return usagef("--colour is red or white, not %q", *colour)
	}
	all := variety.All()
	var list []variety.Variety
	for _, v := range all {
		if *colour == "" || v.Colour == *colour {
			list = append(list, v)
		}
	}
	switch *by {
	case "name":
	case "ripe":
		sort.SliceStable(list, func(i, j int) bool { return list[i].Ripe < list[j].Ripe })
	case "yield":
		sort.SliceStable(list, func(i, j int) bool { return list[i].Yield > list[j].Yield })
	default:
		return usagef("--sort is name, ripe or yield, not %q", *by)
	}
	if *asJSON {
		docs := make([]map[string]any, 0, len(list))
		for _, v := range list {
			docs = append(docs, varietyDoc(v))
		}
		return writeJSON(e, docs)
	}
	t := newTable(e.stdout, "variety", "colour", "budburst", "flowering", "veraison", "ripe", "yield", "vigour")
	for _, v := range list {
		t.row(v.Name, v.Colour, v.Budburst, number(v.Flowering, 0), number(v.Veraison, 0), number(v.Ripe, 0),
			sys.Write(v.Yield, units.Yield, 1), v.Vigour)
	}
	t.flush()
	e.stdout.Write([]byte("\nHeat sums are C days above 0 from 1 March (1 September in the south).\n"))
	return nil
}

func showVariety(e env, v variety.Variety, sys units.System) {
	t := newTable(e.stdout, v.Name, "")
	if len(v.Aliases) > 0 {
		t.row("also called", strings.Join(v.Aliases, ", "))
	}
	t.row("colour", v.Colour)
	t.row("from", v.Origin)
	t.row("budburst", v.Budburst)
	t.row("flowering at", number(v.Flowering, 0)+" C days")
	t.row("veraison at", number(v.Veraison, 0)+" C days")
	t.row("ripe at", number(v.Ripe, 0)+" C days")
	t.row("vigour", v.Vigour)
	// berries and bunches are weighed in grams in American vineyards too
	t.row("berry", number(v.Berry, 1)+" g")
	t.row("bunch", number(v.Cluster, 0)+" g")
	t.row("usual crop", sys.Write(v.Yield, units.Yield, 1))
	t.row("powdery mildew", susceptibility(v.Powdery))
	t.row("downy mildew", susceptibility(v.Downy))
	t.row("botrytis", susceptibility(v.Botrytis))
	t.row("note", v.Notes)
	t.flush()
}

func varietyDoc(v variety.Variety) map[string]any {
	return map[string]any{
		"name": v.Name, "aliases": append([]string{}, v.Aliases...), "colour": v.Colour, "origin": v.Origin,
		"budburst": v.Budburst, "flowering": v.Flowering, "veraison": v.Veraison, "ripe": v.Ripe,
		"vigour": v.Vigour, "berry_g": v.Berry, "bunch_g": v.Cluster, "yield_t_ha": v.Yield,
		"powdery": v.Powdery, "downy": v.Downy, "botrytis": v.Botrytis, "notes": v.Notes,
	}
}
