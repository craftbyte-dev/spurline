package cli

import (
	"fmt"
	"sort"
	"strings"
)

// groups sorts the commands for the overview by the work they serve.
var groups = []struct {
	name     string
	commands []string
}{
	{"planting", []string{"varieties", "rootstocks", "soil", "layout", "rows", "trellis", "bill", "budget"}},
	{"the season", []string{"climate", "compare", "stages", "frost", "protect", "irrigate", "balance"}},
	{"the vines", []string{"replant", "prune", "canopy", "quadrat", "petiole", "feed", "sample", "estimate", "ripeness"}},
	{"spraying", []string{"mildew", "calibrate", "dose", "sprays"}},
	{"the winery", []string{"pick", "crush", "must", "adjust"}},
	{"the record", []string{"info", "list", "history", "record", "lint", "yields", "outlook", "labour", "map", "report"}},
	{"files and help", []string{"new", "schema", "explain", "completion"}},
}

// Groups lists the overview's groups and their commands, so tests can hold every command
// to a group.
func Groups() map[string][]string {
	out := map[string][]string{}
	for _, g := range groups {
		out[g.name] = append([]string(nil), g.commands...)
	}
	return out
}

// groupedOverview writes the commands group by group, with any command no group names at
// the end so a new one is never hidden.
func groupedOverview(b *strings.Builder) {
	placed := map[string]bool{}
	for _, g := range groups {
		fmt.Fprintf(b, "%s:\n", g.name)
		for _, n := range g.commands {
			if c, ok := commands[n]; ok {
				fmt.Fprintf(b, "  %-12s %s\n", n, c.summary)
				placed[n] = true
			}
		}
		b.WriteString("\n")
	}
	var rest []string
	for n := range commands {
		if !placed[n] {
			rest = append(rest, n)
		}
	}
	sort.Strings(rest)
	if len(rest) > 0 {
		b.WriteString("other:\n")
		for _, n := range rest {
			fmt.Fprintf(b, "  %-12s %s\n", n, commands[n].summary)
		}
		b.WriteString("\n")
	}
}

// seeAlso is the explain topic behind each command's figures.
var seeAlso = map[string]string{
	"varieties": "phenology", "rootstocks": "rootstocks", "soil": "soil", "layout": "layout", "rows": "sun",
	"trellis": "trellis", "bill": "layout", "budget": "labour", "climate": "degree-days", "compare": "degree-days", "stages": "phenology", "frost": "frost", "protect": "frost",
	"irrigate": "water", "balance": "balance", "prune": "pruning", "replant": "replanting", "canopy": "canopy", "quadrat": "quadrat",
	"sample": "estimate", "estimate": "estimate", "ripeness": "ripeness", "mildew": "mildew", "calibrate": "sprayer",
	"dose": "dose", "sprays": "intervals", "must": "must", "petiole": "nutrition", "feed": "nutrition", "adjust": "corrections", "pick": "harvest", "crush": "harvest", "info": "lint", "list": "lint",
	"lint": "lint", "history": "intervals", "record": "intervals", "yields": "estimate", "labour": "labour", "outlook": "phenology", "report": "lint",
}

// SeeAlso is the explain topic behind each command, so tests can hold every one to a real
// topic.
func SeeAlso() map[string]string {
	out := map[string]string{}
	for k, v := range seeAlso {
		out[k] = v
	}
	return out
}
