// Package report writes a vineyard's season as a Markdown document: the site and its
// blocks, the crop against the estimates, the sprays, the climate if the weather was kept,
// and what the record should be looked at for.
package report

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/lint"
	"github.com/craftbyte-dev/spurline/variety"
	"github.com/craftbyte-dev/spurline/vineyard"
)

// Options are what a report covers.
type Options struct {
	Year    int             // the season; the latest picked if zero
	Weather *climate.Record // the season's weather, if kept
}

func num(v float64, d int) string {
	s := fmt.Sprintf("%.*f", d, v)
	if strings.Trim(s, "-0.") == "" {
		return strings.TrimPrefix(s, "-")
	}
	return s
}

// Write writes the report.
func Write(v vineyard.Vineyard, o Options) string {
	var b strings.Builder
	year := o.Year
	if year == 0 {
		for _, bl := range v.Blocks {
			for _, h := range bl.Harvests {
				year = max(year, h.Date.Year())
			}
		}
	}
	fmt.Fprintf(&b, "# %s", v.Name)
	if year > 0 {
		fmt.Fprintf(&b, ", the %d season", year)
	}
	b.WriteString("\n\n")
	area, vines := 0.0, 0
	for _, bl := range v.Blocks {
		area += bl.Area
		vines += bl.Vines
	}
	fmt.Fprintf(&b, "%d blocks, %s ha and %d vines at latitude %s", len(v.Blocks), num(area, 2), vines, num(v.Latitude, 2))
	if v.Elevation != 0 {
		fmt.Fprintf(&b, ", %s m above the sea", num(v.Elevation, 0))
	}
	b.WriteString(".\n\n## Blocks\n\n")
	b.WriteString("| block | variety | clone | rootstock | planted | area, ha | vines | trellis |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	for _, bl := range v.Sorted() {
		vr, _ := variety.Named(bl.Variety)
		clone := bl.Clone
		if clone == "" {
			clone = "-"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %d | %s | %d | %s |\n", bl.ID, vr.Name, clone, bl.Rootstock, bl.Planted,
			num(bl.Area, 2), bl.Vines, bl.Trellis)
	}
	writeCrop(&b, v, year)
	writeSprays(&b, v, year)
	if o.Weather != nil {
		writeClimate(&b, v, *o.Weather, year)
	}
	writeFindings(&b, v)
	return b.String()
}

func writeCrop(b *strings.Builder, v vineyard.Vineyard, year int) {
	b.WriteString("\n## Crop\n\n")
	if year == 0 {
		b.WriteString("No harvests are recorded.\n")
		return
	}
	b.WriteString("| block | picked, t | t/ha | estimate, t | picked of the estimate | Brix |\n")
	b.WriteString("|---|---|---|---|---|---|\n")
	total, est := 0.0, 0.0
	for _, bl := range v.Sorted() {
		for _, s := range bl.Seasons() {
			if s.Year != year {
				continue
			}
			e, acc, brix := "-", "-", "-"
			if s.Estimate > 0 {
				e, acc = num(s.Estimate, 1), num(s.Accuracy()*100, 0)+"%"
				est += s.Estimate
			}
			if !math.IsNaN(s.Brix) {
				brix = num(s.Brix, 1)
			}
			fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s |\n", bl.ID, num(s.Picked, 1), num(s.Yield, 1), e, acc, brix)
			total += s.Picked
		}
	}
	fmt.Fprintf(b, "\nThe vineyard picked %s t in %d", num(total, 1), year)
	if est > 0 {
		fmt.Fprintf(b, " against %s t estimated", num(est, 1))
	}
	b.WriteString(".\n")
}

func writeSprays(b *strings.Builder, v vineyard.Vineyard, year int) {
	b.WriteString("\n## Sprays\n\n")
	counts := map[string]int{}
	blocks := map[string]map[string]bool{}
	n := 0
	for _, bl := range v.Blocks {
		for _, s := range bl.Sprays {
			if year != 0 && s.Date.Year() != year && !(v.Latitude < 0 && s.Date.Year() == year-1 && s.Date.Month() >= 7) {
				continue
			}
			p, _ := v.Product(s.Product)
			counts[p.Name]++
			if blocks[p.Name] == nil {
				blocks[p.Name] = map[string]bool{}
			}
			blocks[p.Name][bl.ID] = true
			n++
		}
	}
	if n == 0 {
		b.WriteString("No sprays are recorded for the season.\n")
		return
	}
	names := make([]string, 0, len(counts))
	for k := range counts {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})
	b.WriteString("| product | group | against | sprays | blocks |\n|---|---|---|---|---|\n")
	for _, name := range names {
		p, _ := v.Product(name)
		frac, target := p.FRAC, p.Target
		if frac == "" {
			frac = "-"
		}
		if target == "" {
			target = "-"
		}
		fmt.Fprintf(b, "| %s | %s | %s | %d | %d |\n", name, frac, target, counts[name], len(blocks[name]))
	}
	fmt.Fprintf(b, "\n%d sprays in all.\n", n)
}

func writeClimate(b *strings.Builder, v vineyard.Vineyard, r climate.Record, year int) {
	b.WriteString("\n## Climate\n\n")
	ix, err := r.SeasonIndices(year, v.Latitude, climate.Average)
	if err != nil {
		fmt.Fprintf(b, "The weather record does not cover the season: %v.\n", err)
		return
	}
	fmt.Fprintf(b, "- degree days above 10 C: %s, Winkler region %s\n", num(ix.GDD, 0), ix.Region.Name)
	fmt.Fprintf(b, "- Huglin index: %s, %s\n", num(ix.Huglin, 0), ix.HuglinClass)
	if !math.IsNaN(ix.CoolNight) {
		fmt.Fprintf(b, "- cool night index: %s C, %s\n", num(ix.CoolNight, 1), ix.CoolClass)
	}
	fmt.Fprintf(b, "- season mean: %s C, %s\n", num(ix.GST, 1), ix.GSTClass)
	fmt.Fprintf(b, "- frost days %d, days above 35 C %d, rain %s mm\n", ix.Frosts, ix.Hot, num(ix.Rain, 0))
}

func writeFindings(b *strings.Builder, v vineyard.Vineyard) {
	b.WriteString("\n## Findings\n\n")
	fs := lint.Run(v)
	if len(fs) == 0 {
		b.WriteString("The record is clean.\n")
		return
	}
	for _, f := range fs {
		at := f.Block
		if at == "" {
			at = "vineyard"
		}
		fmt.Fprintf(b, "- **%s** %s: %s\n", f.Severity, at, f.Message)
	}
}
