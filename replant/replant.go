// Package replant reads a crew's count of missing and dead vines, row by row, and plans
// what to plant back: the vines to order, the rows so gappy they are worth pulling and
// planting whole, and the crop lost while the young vines come into bearing.
package replant

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Row is one row as counted.
type Row struct {
	Row     int
	Missing int   // positions empty or holding a dead vine
	At      []int // the positions, where the crew wrote them down
}

// Read reads a count: a header naming row, and either missing, a count, or vines, the
// positions separated by semicolons, or both.
func Read(r io.Reader) ([]Row, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	cr.Comment = '#'
	head, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("no header: %v", err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	if _, ok := col["row"]; !ok {
		return nil, fmt.Errorf("no row column")
	}
	_, hasMissing := col["missing"]
	_, hasVines := col["vines"]
	if !hasMissing && !hasVines {
		return nil, fmt.Errorf("no missing or vines column")
	}
	seen := map[int]bool{}
	var out []Row
	for line := 2; ; line++ {
		cells, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		get := func(name string) string {
			if i, ok := col[name]; ok && i < len(cells) {
				return strings.TrimSpace(cells[i])
			}
			return ""
		}
		n, err := strconv.Atoi(get("row"))
		if err != nil || n < 1 {
			return nil, fmt.Errorf("line %d: row %q is not a row number", line, get("row"))
		}
		if seen[n] {
			return nil, fmt.Errorf("line %d: row %d is counted twice", line, n)
		}
		seen[n] = true
		row := Row{Row: n}
		if v := get("vines"); v != "" {
			for _, p := range strings.Split(v, ";") {
				pos, err := strconv.Atoi(strings.TrimSpace(p))
				if err != nil || pos < 1 {
					return nil, fmt.Errorf("line %d: vine %q is not a position", line, p)
				}
				row.At = append(row.At, pos)
			}
			sort.Ints(row.At)
			for i := 1; i < len(row.At); i++ {
				if row.At[i] == row.At[i-1] {
					return nil, fmt.Errorf("line %d: vine %d is written twice", line, row.At[i])
				}
			}
			row.Missing = len(row.At)
		}
		if m := get("missing"); m != "" {
			c, err := strconv.Atoi(m)
			if err != nil || c < 0 {
				return nil, fmt.Errorf("line %d: missing %q is not a count", line, m)
			}
			if row.At != nil && c != len(row.At) {
				return nil, fmt.Errorf("line %d: %d missing, but %d positions written", line, c, len(row.At))
			}
			row.Missing = c
		}
		out = append(out, row)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the count has no rows")
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Row < out[j].Row })
	return out, nil
}

// Plan is what to plant back.
type Plan struct {
	Missing    int     // in the rows counted
	Counted    int     // vine positions in the rows counted
	Share      float64 // missing as a share of the positions
	Interplant int     // young vines to plant in gaps
	Pull       []int   // rows worth pulling and planting whole
	Order      int     // vines to order, with spares
	LostCrop   float64 // kg a full stand would have carried that the replants forgo while they grow
}

// Options are how a plan is made.
type Options struct {
	PerRow      int     // vine positions in each row
	PullAt      float64 // a row missing more than this share is pulled and planted whole
	Spares      float64 // extra vines to order, a share
	CropPerVine float64 // kg a grown vine carries
	Years       float64 // years before a replant carries a full crop
}

// Make plans the replanting of rows counted.
func Make(rows []Row, o Options) (Plan, error) {
	switch {
	case o.PerRow < 1:
		return Plan{}, fmt.Errorf("rows of %d vines", o.PerRow)
	case o.PullAt <= 0 || o.PullAt > 1:
		return Plan{}, fmt.Errorf("pulling rows at %g missing is outside 0 to 1", o.PullAt)
	case o.Spares < 0 || o.Spares > 0.5 || o.CropPerVine < 0 || o.Years < 0:
		return Plan{}, fmt.Errorf("spares of %g, a crop of %g kg and %g years", o.Spares, o.CropPerVine, o.Years)
	}
	var p Plan
	for _, r := range rows {
		if r.Missing > o.PerRow {
			return Plan{}, fmt.Errorf("row %d is missing %d of its %d vines", r.Row, r.Missing, o.PerRow)
		}
		for _, at := range r.At {
			if at > o.PerRow {
				return Plan{}, fmt.Errorf("row %d has no vine %d; its rows hold %d", r.Row, at, o.PerRow)
			}
		}
		p.Missing += r.Missing
		p.Counted += o.PerRow
		if float64(r.Missing)/float64(o.PerRow) > o.PullAt {
			p.Pull = append(p.Pull, r.Row)
			continue
		}
		p.Interplant += r.Missing
	}
	p.Share = float64(p.Missing) / float64(p.Counted)
	planting := p.Interplant + len(p.Pull)*o.PerRow
	p.Order = planting + int(float64(planting)*o.Spares+0.999)
	// every position planted back comes up to a full crop in a straight line over the years,
	// so it forgoes half a full crop a year until then
	p.LostCrop = float64(planting) * o.CropPerVine * o.Years / 2
	return p, nil
}
