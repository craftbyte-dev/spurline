// Package nutrition judges a vineyard's nutrition from petiole analyses and plans the
// fertiliser that makes good what the crop takes away.
//
// The petiole, the stalk of a leaf opposite a bunch, is sampled at full bloom or at
// veraison and sent to a laboratory. Its nutrients are set against the sufficiency ranges
// for the stage: below the range the vine is short, well below it deficient, above it in
// excess. Potassium and magnesium compete for uptake, so their ratio is judged too.
package nutrition

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Range is a nutrient's sufficiency range at a stage.
type Range struct {
	Nutrient string
	Low      float64
	High     float64
	Unit     string // % of dry weight, or ppm
}

// Ranges are the sufficiency ranges for petioles at bloom and at veraison.
var Ranges = map[string][]Range{
	"bloom": {
		{"N", 1.6, 2.8, "%"}, {"P", 0.20, 0.50, "%"}, {"K", 1.5, 2.5, "%"}, {"Ca", 1.0, 3.0, "%"}, {"Mg", 0.30, 0.50, "%"},
		{"B", 25, 50, "ppm"}, {"Zn", 30, 50, "ppm"}, {"Mn", 25, 1000, "ppm"}, {"Fe", 30, 100, "ppm"}, {"Cu", 5, 15, "ppm"},
	},
	"veraison": {
		{"N", 0.8, 1.2, "%"}, {"P", 0.14, 0.30, "%"}, {"K", 1.2, 2.0, "%"}, {"Ca", 1.0, 2.0, "%"}, {"Mg", 0.26, 0.45, "%"},
		{"B", 25, 50, "ppm"}, {"Zn", 30, 50, "ppm"}, {"Mn", 25, 1000, "ppm"}, {"Fe", 30, 100, "ppm"}, {"Cu", 5, 15, "ppm"},
	},
}

// amount writes a value in the range's unit: a percentage closed up, parts a million spaced.
func (r Range) amount(v float64) string {
	if r.Unit == "%" {
		return fmt.Sprintf("%g%%", v)
	}
	return fmt.Sprintf("%g %s", v, r.Unit)
}

// Stages lists the stages ranges are given for.
func Stages() []string {
	var out []string
	for k := range Ranges {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Level is a nutrient's standing against its range.
type Level string

const (
	Deficient Level = "deficient"
	Low       Level = "low"
	Adequate  Level = "adequate"
	High      Level = "high"
)

// Judged is one nutrient judged.
type Judged struct {
	Range Range
	Value float64
	Level Level
}

// Judgement is a sample judged.
type Judgement struct {
	Nutrients []Judged
	KMg       float64 // the potassium to magnesium ratio, NaN without both
	Findings  []string
}

// DeficientShare is how far below its range a nutrient must fall to be called deficient.
const DeficientShare = 0.7

// Judge sets a sample's nutrients, by symbol, against the ranges for a stage.
func Judge(stage string, sample map[string]float64) (Judgement, error) {
	ranges, ok := Ranges[strings.ToLower(stage)]
	if !ok {
		return Judgement{}, fmt.Errorf("no ranges for %q; use %s", stage, strings.Join(Stages(), " or "))
	}
	if len(sample) == 0 {
		return Judgement{}, fmt.Errorf("the sample has no nutrients")
	}
	known := map[string]bool{}
	for _, r := range ranges {
		known[r.Nutrient] = true
	}
	for k, v := range sample {
		if !known[k] {
			return Judgement{}, fmt.Errorf("no range for %q", k)
		}
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return Judgement{}, fmt.Errorf("%s of %g", k, v)
		}
	}
	j := Judgement{KMg: math.NaN()}
	for _, r := range ranges {
		v, ok := sample[r.Nutrient]
		if !ok {
			continue
		}
		jd := Judged{Range: r, Value: v, Level: Adequate}
		switch {
		case v < r.Low*DeficientShare:
			jd.Level = Deficient
			j.Findings = append(j.Findings, fmt.Sprintf("%s deficient: %s, well below %g", r.Nutrient, r.amount(v), r.Low))
		case v < r.Low:
			jd.Level = Low
			j.Findings = append(j.Findings, fmt.Sprintf("%s low: %s, below %g", r.Nutrient, r.amount(v), r.Low))
		case v > r.High:
			jd.Level = High
			j.Findings = append(j.Findings, fmt.Sprintf("%s high: %s, above %g", r.Nutrient, r.amount(v), r.High))
		}
		j.Nutrients = append(j.Nutrients, jd)
	}
	k, okK := sample["K"]
	mg, okMg := sample["Mg"]
	if okK && okMg && mg > 0 {
		j.KMg = k / mg
		switch {
		case j.KMg > 7:
			j.Findings = append(j.Findings, fmt.Sprintf("K to Mg of %.1f, above 7: potassium is crowding out magnesium", j.KMg))
		case j.KMg < 3:
			j.Findings = append(j.Findings, fmt.Sprintf("K to Mg of %.1f, below 3: magnesium is crowding out potassium", j.KMg))
		}
	}
	return j, nil
}

// Sample is one row of a laboratory's results.
type Sample struct {
	Block  string
	Values map[string]float64
}

// ReadLab reads a laboratory's petiole results: a header naming block and the nutrients by
// their symbols, and a row for each block.
func ReadLab(r io.Reader) ([]Sample, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	cr.Comment = '#'
	head, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("no header: %v", err)
	}
	blockAt := -1
	for i, h := range head {
		if strings.EqualFold(strings.TrimSpace(h), "block") {
			blockAt = i
		}
	}
	if blockAt < 0 {
		return nil, fmt.Errorf("no block column")
	}
	var out []Sample
	for line := 2; ; line++ {
		cells, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		s := Sample{Values: map[string]float64{}}
		for i, c := range cells {
			c = strings.TrimSpace(c)
			if i == blockAt {
				s.Block = c
				continue
			}
			if i >= len(head) || c == "" {
				continue
			}
			v, err := strconv.ParseFloat(c, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: %s %q is not a number", line, head[i], c)
			}
			s.Values[strings.TrimSpace(head[i])] = v
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the results have no samples")
	}
	return out, nil
}
