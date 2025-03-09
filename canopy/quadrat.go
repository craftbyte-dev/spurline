package canopy

import (
	"fmt"
	"strings"
)

// Point quadrat analysis: a thin rod pushed through the canopy at even spacing along the
// row, each thing it touches called in order from one side to the other. L is a leaf, C a
// cluster, S a shoot, and G an insertion that touches nothing at all.
//
// The first and last contacts of an insertion are exterior, in the light; the rest are
// interior, shaded. Smart's targets for a well exposed canopy: 20 to 40 percent gaps, a
// leaf layer number of 1 to 2, under 10 percent interior leaves and under 40 percent
// interior clusters.

// Quadrat is the outcome of a point quadrat count.
type Quadrat struct {
	Insertions       int
	Gaps             float64 // share of insertions touching nothing
	LeafLayers       float64 // leaf contacts for each insertion
	InteriorLeaves   float64 // share of leaf contacts not on the outside
	InteriorClusters float64 // share of cluster contacts not on the outside
	Clusters         int
	Findings         []string
}

// Quadrat targets.
const (
	MinGaps, MaxGaps   = 0.2, 0.4
	MinLLN, MaxLLN     = 1.0, 2.0
	MaxInteriorLeaves  = 0.10
	MaxInteriorBunches = 0.40
)

// ParseQuadrat reads insertions separated by spaces, commas or new lines, each a run of
// contacts as LLCL, or G for a gap.
func ParseQuadrat(text string) ([]string, error) {
	fields := strings.FieldsFunc(text, func(r rune) bool { return r == ' ' || r == ',' || r == '\n' || r == '\t' || r == '\r' || r == ';' })
	if len(fields) == 0 {
		return nil, fmt.Errorf("no insertions to count")
	}
	out := make([]string, 0, len(fields))
	for i, f := range fields {
		u := strings.ToUpper(f)
		if u == "G" || u == "-" || u == "0" {
			out = append(out, "")
			continue
		}
		for _, r := range u {
			if r != 'L' && r != 'C' && r != 'S' {
				return nil, fmt.Errorf("insertion %d, %q: contacts are L, C or S, and G is a gap", i+1, f)
			}
		}
		out = append(out, u)
	}
	return out, nil
}

// Count works out the quadrat figures from insertions.
func Count(insertions []string) (Quadrat, error) {
	if len(insertions) < 10 {
		return Quadrat{}, fmt.Errorf("%d insertions are too few; count at least 10, and 50 or more along a panel", len(insertions))
	}
	q := Quadrat{Insertions: len(insertions)}
	var gaps, leaves, inLeaves, clusters, inClusters int
	for _, in := range insertions {
		if in == "" {
			gaps++
			continue
		}
		for i, r := range in {
			interior := i > 0 && i < len(in)-1
			switch r {
			case 'L':
				leaves++
				if interior {
					inLeaves++
				}
			case 'C':
				clusters++
				if interior {
					inClusters++
				}
			}
		}
	}
	n := float64(len(insertions))
	q.Gaps = float64(gaps) / n
	q.LeafLayers = float64(leaves) / n
	q.Clusters = clusters
	if leaves > 0 {
		q.InteriorLeaves = float64(inLeaves) / float64(leaves)
	}
	if clusters > 0 {
		q.InteriorClusters = float64(inClusters) / float64(clusters)
	}
	switch {
	case q.Gaps < MinGaps:
		q.Findings = append(q.Findings, fmt.Sprintf("%.0f%% gaps, below %.0f%%: the canopy is dense", q.Gaps*100, MinGaps*100))
	case q.Gaps > MaxGaps:
		q.Findings = append(q.Findings, fmt.Sprintf("%.0f%% gaps, above %.0f%%: the canopy is thin", q.Gaps*100, MaxGaps*100))
	}
	switch {
	case q.LeafLayers > MaxLLN:
		q.Findings = append(q.Findings, fmt.Sprintf("a leaf layer number of %.1f, above %.0f: leaf pluck or shoot thin", q.LeafLayers, MaxLLN))
	case q.LeafLayers < MinLLN:
		q.Findings = append(q.Findings, fmt.Sprintf("a leaf layer number of %.1f, below %.0f: too little leaf", q.LeafLayers, MinLLN))
	}
	if q.InteriorLeaves > MaxInteriorLeaves {
		q.Findings = append(q.Findings, fmt.Sprintf("%.0f%% interior leaves, above %.0f%%: shaded leaves feed nothing", q.InteriorLeaves*100, MaxInteriorLeaves*100))
	}
	if q.InteriorClusters > MaxInteriorBunches {
		q.Findings = append(q.Findings, fmt.Sprintf("%.0f%% interior clusters, above %.0f%%: shaded fruit colours poorly and rots", q.InteriorClusters*100, MaxInteriorBunches*100))
	}
	return q, nil
}
