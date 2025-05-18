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
	{"planting", []string{"varieties", "rootstocks", "soil", "layout", "rows", "trellis", "bill"}},
	{"the season", []string{"climate", "stages", "frost", "irrigate", "balance"}},
	{"the vines", []string{"prune", "canopy", "quadrat", "sample", "estimate", "ripeness"}},
	{"spraying", []string{"mildew", "calibrate", "dose", "sprays"}},
	{"the winery", []string{"must", "adjust"}},
	{"the record", []string{"info", "list", "lint", "yields", "map", "report"}},
	{"files and help", []string{"new", "schema"}},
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
var seeAlso = map[string]string{}
