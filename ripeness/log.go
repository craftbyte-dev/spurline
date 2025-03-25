// Package ripeness follows fruit to harvest from samples taken through the weeks after
// veraison: the sugar, the acid and the pH of the juice, and the weight of the berries.
//
// Sugar in the juice rises as the berry loads it and as the berry loses water late on, so a
// rising Brix alone can mislead. Sugar per berry, the berry's weight times its Brix, stops
// rising when the vine stops loading; after that, any rise in Brix is the berry drying out.
// That plateau marks the fruit's physiological ripeness and starts the count of days to
// pick for the style wanted.
package ripeness

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/spurline/must"
)

// Sample is one sample of fruit. Figures not taken are NaN.
type Sample struct {
	Date  time.Time
	Brix  float64
	Acid  float64 // titratable acidity, g/L as tartaric
	PH    float64
	Berry float64 // a berry's mean weight, g
}

// SugarPerBerry is the sugar in a berry, mg.
func (s Sample) SugarPerBerry() float64 { return s.Berry * s.Brix * 10 }

// Ratio is the sugar to acid ratio, Brix over g/L.
func (s Sample) Ratio() float64 { return s.Brix / s.Acid }

// Index is pH squared times Brix, which grows through ripening; about 200 for whites and
// 260 for reds marks the fruit in balance for table wine.
func (s Sample) Index() float64 { return s.PH * s.PH * s.Brix }

// Log is a block's samples in date order.
type Log struct {
	Block   string
	Samples []Sample
}

// Read reads a ripeness log: a header with date and brix, and acid, ph and berry weight if
// taken. Berry weight may be given for one berry in g, as berry, or for a hundred as
// berries100. Sugar may be read on any scale, as a column named sugar holding "1.098" or
// "92 Oe".
func Read(r io.Reader) (Log, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	cr.Comment = '#'
	head, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return Log{}, fmt.Errorf("the ripeness log is empty")
	}
	if err != nil {
		return Log{}, fmt.Errorf("ripeness log: %v", err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	if _, ok := col["date"]; !ok {
		return Log{}, fmt.Errorf("no date column")
	}
	_, hasBrix := col["brix"]
	_, hasSugar := col["sugar"]
	if !hasBrix && !hasSugar {
		return Log{}, fmt.Errorf("no brix or sugar column")
	}
	var lg Log
	for line := 2; ; line++ {
		cells, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Log{}, fmt.Errorf("ripeness log: %v", err)
		}
		cell := func(name string) string {
			if i, ok := col[name]; ok && i < len(cells) {
				return strings.TrimSpace(cells[i])
			}
			return ""
		}
		num := func(name string) (float64, error) {
			c := cell(name)
			if c == "" {
				return math.NaN(), nil
			}
			v, err := strconv.ParseFloat(c, 64)
			if err != nil || math.IsInf(v, 0) {
				return 0, fmt.Errorf("line %d: %s %q is not a number", line, name, c)
			}
			return v, nil
		}
		s := Sample{}
		if s.Date, err = time.Parse("2006-01-02", cell("date")); err != nil {
			return Log{}, fmt.Errorf("line %d: %q is not a date like 2025-09-01", line, cell("date"))
		}
		if hasBrix {
			if s.Brix, err = num("brix"); err != nil {
				return Log{}, err
			}
		} else {
			sug, err := must.Parse(cell("sugar"))
			if err != nil {
				return Log{}, fmt.Errorf("line %d: %v", line, err)
			}
			s.Brix = sug.Brix
		}
		if math.IsNaN(s.Brix) || s.Brix < 0 || s.Brix > must.MaxBrix {
			return Log{}, fmt.Errorf("line %d: a Brix of %g", line, s.Brix)
		}
		if s.Acid, err = num("ta"); err != nil {
			return Log{}, err
		}
		if s.PH, err = num("ph"); err != nil {
			return Log{}, err
		}
		if s.Berry, err = num("berry"); err != nil {
			return Log{}, err
		}
		if hundred, err := num("berries100"); err != nil {
			return Log{}, err
		} else if !math.IsNaN(hundred) {
			s.Berry = hundred / 100
		}
		switch {
		case s.Acid <= 0 || s.Acid > 30:
			return Log{}, fmt.Errorf("line %d: an acidity of %g g/L", line, s.Acid)
		case s.PH < 2.5 || s.PH > 4.5:
			return Log{}, fmt.Errorf("line %d: a pH of %g", line, s.PH)
		case s.Berry <= 0 || s.Berry > 10:
			return Log{}, fmt.Errorf("line %d: a berry of %g g", line, s.Berry)
		}
		if n := len(lg.Samples); n > 0 && !s.Date.After(lg.Samples[n-1].Date) {
			return Log{}, fmt.Errorf("line %d: %s does not follow %s", line, s.Date.Format("2006-01-02"),
				lg.Samples[n-1].Date.Format("2006-01-02"))
		}
		lg.Samples = append(lg.Samples, s)
	}
	if len(lg.Samples) == 0 {
		return Log{}, fmt.Errorf("the ripeness log has no samples")
	}
	return lg, nil
}

// Plateau finds when sugar loading stopped: the first sample after which sugar per berry
// rose by less than the share given across each of the next two samples. It needs berry
// weights.
func (lg Log) Plateau(share float64) (Sample, bool) {
	var with []Sample
	for _, s := range lg.Samples {
		if !math.IsNaN(s.Berry) {
			with = append(with, s)
		}
	}
	for i := 0; i+2 < len(with); i++ {
		a, b, c := with[i].SugarPerBerry(), with[i+1].SugarPerBerry(), with[i+2].SugarPerBerry()
		if b-a < share*a && c-b < share*b {
			return with[i], true
		}
	}
	return Sample{}, false
}

// Last is the latest sample.
func (lg Log) Last() Sample { return lg.Samples[len(lg.Samples)-1] }
