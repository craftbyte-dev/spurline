package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/spurline/rootstock"
)

func init() {
	register("rootstocks", command{
		summary: "list the rootstocks, or choose among them for a site",
		usage: "spurline rootstocks [--json] [stock]\n" +
			"       spurline rootstocks [--phylloxera] [--nematodes] [--lime %] [--salinity dS/m] [--dry] [--wet] [--vigour low|moderate|high] [--all]",
		run: rootstocksCommand,
	})
	examples["rootstocks"] = `spurline rootstocks --phylloxera --lime 18 --dry --vigour moderate`
}

func rootstocksCommand(e env, args []string) error {
	fs := flags("rootstocks")
	phyl := fs.Bool("phylloxera", false, "the root louse is present, or may come")
	nema := fs.Bool("nematodes", false, "root knot nematodes are in the soil")
	lime := fs.Float64("lime", 0, "the soil's active lime, percent")
	salt := fs.Float64("salinity", 0, "the soil's salinity, dS/m")
	dry := fs.Bool("dry", false, "the block is dry farmed or short of water")
	wet := fs.Bool("wet", false, "the ground lies wet in spring")
	vigour := fs.String("vigour", "", "the vigour the soil wants from a stock: low, moderate or high")
	all := fs.Bool("all", false, "list the stocks the site rules out too, and why")
	asJSON := fs.Bool("json", false, "write the stocks as JSON")
	names, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	site := rootstock.Site{Phylloxera: *phyl, Nematodes: *nema, Lime: *lime, Salinity: *salt, Dry: *dry, Wet: *wet, Vigour: *vigour}
	if len(names) > 0 {
		s, err := rootstock.Named(strings.Join(names, " "))
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(e, stockDoc(s))
		}
		showStock(e, s)
		return nil
	}
	if site == (rootstock.Site{}) {
		if *asJSON {
			var docs []map[string]any
			for _, s := range rootstock.All() {
				docs = append(docs, stockDoc(s))
			}
			return writeJSON(e, docs)
		}
		t := newTable(e.stdout, "stock", "vigour", "phylloxera", "nematodes", "lime", "salt", "drought", "wet", "ripening")
		for _, s := range rootstock.All() {
			t.row(s.Name, fmt.Sprint(s.Vigour), fmt.Sprint(s.Phylloxera), fmt.Sprint(s.Nematodes),
				number(s.Lime, 0)+"%", fmt.Sprint(s.Salt), fmt.Sprint(s.Drought), fmt.Sprint(s.Wet), s.Ripening)
		}
		t.flush()
		fmt.Fprintln(e.stdout, "\nRatings run from 1, poor, to 5, excellent; lime is the active lime a stock stands.")
		return nil
	}
	choices, ruled, err := rootstock.Recommend(site)
	if err != nil {
		return usagef("%v", err)
	}
	if *asJSON {
		var docs []map[string]any
		for _, c := range choices {
			docs = append(docs, map[string]any{"name": c.Stock.Name, "score": c.Score, "reasons": append([]string{}, c.Reasons...)})
		}
		out := map[string]any{"choices": docs}
		var outs []map[string]any
		for _, r := range ruled {
			outs = append(outs, map[string]any{"name": r.Stock.Name, "reason": r.Reason})
		}
		out["ruled_out"] = outs
		return writeJSON(e, out)
	}
	if len(choices) == 0 {
		fmt.Fprintln(e.stdout, "No stock in the catalogue suits this site.")
		for _, r := range ruled {
			fmt.Fprintf(e.stdout, "  %-20s %s\n", r.Stock.Name, r.Reason)
		}
		return errFindings
	}
	t := newTable(e.stdout, "stock", "score", "why")
	for _, c := range choices {
		t.row(c.Stock.Name, number(c.Score, 1), strings.Join(c.Reasons, ", "))
	}
	t.flush()
	if *all && len(ruled) > 0 {
		fmt.Fprintln(e.stdout, "\nruled out:")
		for _, r := range ruled {
			fmt.Fprintf(e.stdout, "  %-20s %s\n", r.Stock.Name, r.Reason)
		}
	} else if len(ruled) > 0 {
		fmt.Fprintf(e.stdout, "\n%d stocks ruled out; --all lists them.\n", len(ruled))
	}
	return nil
}

func showStock(e env, s rootstock.Stock) {
	t := newTable(e.stdout, s.Name, "")
	if len(s.Aliases) > 0 {
		t.row("also called", strings.Join(s.Aliases, ", "))
	}
	t.row("parentage", s.Parentage)
	t.row("vigour", fmt.Sprintf("%d of 5", s.Vigour))
	t.row("phylloxera", rating(s.Phylloxera))
	t.row("nematodes", rating(s.Nematodes))
	t.row("active lime", "up to "+number(s.Lime, 0)+"%")
	t.row("salt", rating(s.Salt))
	t.row("drought", rating(s.Drought))
	t.row("wet ground", rating(s.Wet))
	t.row("ripening", s.Ripening)
	t.row("note", s.Notes)
	t.flush()
}

func stockDoc(s rootstock.Stock) map[string]any {
	return map[string]any{
		"name": s.Name, "aliases": append([]string{}, s.Aliases...), "parentage": s.Parentage, "vigour": s.Vigour,
		"phylloxera": s.Phylloxera, "nematodes": s.Nematodes, "lime_pct": s.Lime, "salt": s.Salt,
		"drought": s.Drought, "wet": s.Wet, "ripening": s.Ripening, "notes": s.Notes,
	}
}
