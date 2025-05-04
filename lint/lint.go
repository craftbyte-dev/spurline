// Package lint looks over a vineyard record that reads cleanly for what a grower would
// question: a vine count the spacing cannot give, a trellis too wide for its rows, a block
// picked before it could bear, a spray too near a harvest.
package lint

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/craftbyte-dev/spurline/trellis"
	"github.com/craftbyte-dev/spurline/vineyard"
)

// Severity is how much a finding matters.
type Severity int

const (
	Note Severity = iota
	Warning
	Error
)

func (s Severity) String() string {
	return [...]string{"note", "warning", "error"}[s]
}

// Finding is one thing the record should be looked at for.
type Finding struct {
	Block    string
	Rule     string
	Severity Severity
	Message  string
}

func (f Finding) String() string {
	at := f.Block
	if at == "" {
		at = "vineyard"
	}
	return fmt.Sprintf("%s: %s: %s [%s]", at, f.Severity, f.Message, f.Rule)
}

// Rule is one check over a record.
type Rule struct {
	Name  string
	About string
	Check func(v vineyard.Vineyard) []Finding
}

// Rules are every check, in the order they run.
var Rules = []Rule{
	{"vine-count", "the vines a block holds against what its area and spacing give", vineCount},
	{"row-width", "a trellis too wide for the rows it is built in", rowWidth},
	{"first-crop", "a harvest before the vines could bear, or before they were planted", firstCrop},
	{"harvest-figures", "a harvest without its sugar reading, or with figures that do not fit", harvestFigures},
	{"pre-harvest", "a pick inside a spray's pre harvest interval", preHarvest},
}

// Run runs every rule and returns the findings, the worst first, then by block.
func Run(v vineyard.Vineyard) []Finding {
	var out []Finding
	for _, r := range Rules {
		out = append(out, r.Check(v)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Severity != out[j].Severity {
			return out[i].Severity > out[j].Severity
		}
		return out[i].Block < out[j].Block
	})
	return out
}

// Worst is the gravest severity among findings, or -1 if there are none.
func Worst(fs []Finding) Severity {
	w := Severity(-1)
	for _, f := range fs {
		if f.Severity > w {
			w = f.Severity
		}
	}
	return w
}

// VineTolerance is how far a block's vine count may stray from what its area and spacing
// give before it is worth a look: headlands and missing vines take some off, but not this.
const VineTolerance = 0.2

func vineCount(v vineyard.Vineyard) []Finding {
	var out []Finding
	for _, b := range v.Blocks {
		expect := b.Area * 1e4 / (b.RowSpace * b.VineSpace)
		ratio := float64(b.Vines) / expect
		switch {
		case ratio > 1+VineTolerance/4:
			out = append(out, Finding{b.ID, "vine-count", Error, fmt.Sprintf(
				"%d vines is more than %.2f ha at %g by %g m can hold (%.0f)", b.Vines, b.Area, b.RowSpace, b.VineSpace, expect)})
		case ratio < 1-VineTolerance:
			out = append(out, Finding{b.ID, "vine-count", Warning, fmt.Sprintf(
				"%d vines is %.0f%% of the %.0f that %.2f ha at %g by %g m gives; are rows missing, or the area wrong?",
				b.Vines, ratio*100, expect, b.Area, b.RowSpace, b.VineSpace)})
		}
	}
	return out
}

func rowWidth(v vineyard.Vineyard) []Finding {
	var out []Finding
	for _, b := range v.Blocks {
		s, err := trellis.Named(b.Trellis)
		if err != nil {
			continue
		}
		if b.RowSpace < s.MinRow {
			out = append(out, Finding{b.ID, "row-width", Warning, fmt.Sprintf(
				"%s needs rows at least %.1f m apart, and these are %.1f m", s.Name, s.MinRow, b.RowSpace)})
		}
	}
	return out
}

// FirstCropYears is the leaf a young vine needs before its first real crop.
const FirstCropYears = 2

func firstCrop(v vineyard.Vineyard) []Finding {
	var out []Finding
	for _, b := range v.Blocks {
		for _, h := range b.Harvests {
			age := h.Date.Year() - b.Planted
			switch {
			case age < 0:
				out = append(out, Finding{b.ID, "first-crop", Error, fmt.Sprintf(
					"picked on %s, before it was planted in %d", h.Date.Format("2006-01-02"), b.Planted)})
			case age < FirstCropYears && h.Tonnes/b.Area > 2:
				out = append(out, Finding{b.ID, "first-crop", Warning, fmt.Sprintf(
					"%.1f t/ha in only its %s leaf; was the crop thinned?", h.Tonnes/b.Area, ordinal(age+1))})
			}
		}
	}
	return out
}

func ordinal(n int) string {
	return [...]string{"", "first", "second", "third"}[min(n, 3)]
}

// MaxYield is a crop past which a record is worth a second look, t/ha.
const MaxYield = 25.0

func harvestFigures(v vineyard.Vineyard) []Finding {
	var out []Finding
	for _, b := range v.Blocks {
		years := map[int]float64{}
		for _, h := range b.Harvests {
			years[h.Date.Year()] += h.Tonnes
			if h.Brix == 0 {
				out = append(out, Finding{b.ID, "harvest-figures", Note, fmt.Sprintf(
					"the pick on %s has no Brix", h.Date.Format("2006-01-02"))})
			} else if h.Brix < 14 {
				out = append(out, Finding{b.ID, "harvest-figures", Warning, fmt.Sprintf(
					"picked on %s at %.1f Brix, too green for wine", h.Date.Format("2006-01-02"), h.Brix)})
			}
			if h.PH != 0 && (h.PH < 2.8 || h.PH > 4.2) {
				out = append(out, Finding{b.ID, "harvest-figures", Warning, fmt.Sprintf(
					"a juice pH of %.2f on %s", h.PH, h.Date.Format("2006-01-02"))})
			}
		}
		var ys []int
		for y := range years {
			ys = append(ys, y)
		}
		sort.Ints(ys)
		for _, y := range ys {
			if per := years[y] / b.Area; per > MaxYield || math.IsInf(per, 0) {
				out = append(out, Finding{b.ID, "harvest-figures", Warning, fmt.Sprintf(
					"%.1f t/ha in %d is more than vines give for wine; check the tonnes and the area", per, y)})
			}
		}
	}
	return out
}

func preHarvest(v vineyard.Vineyard) []Finding {
	var out []Finding
	for _, b := range v.Blocks {
		for _, h := range b.Harvests {
			for _, hold := range v.PickHolds(b, h.Date.Time) {
				gap := int(h.Date.Sub(hold.Spray.Date.Time).Hours() / 24)
				out = append(out, Finding{b.ID, "pre-harvest", Error, fmt.Sprintf(
					"picked on %s, %d days after %s on %s, inside its %d day interval",
					h.Date.Format("2006-01-02"), gap, hold.Product.Name, hold.Spray.Date.Format("2006-01-02"), hold.Product.PHI)})
			}
		}
	}
	return out
}

// RuleNamed finds a rule.
func RuleNamed(name string) (Rule, bool) {
	for _, r := range Rules {
		if r.Name == strings.ToLower(strings.TrimSpace(name)) {
			return r, true
		}
	}
	return Rule{}, false
}
