// Package climate reads a vineyard's daily weather and sums it the ways viticulture does:
// degree days, the Huglin and cool night indices, and the heat that drives the vine from
// budburst to harvest.
package climate

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Day is one day's weather. Fields a file did not give are NaN.
type Day struct {
	Date     time.Time
	Min, Max float64 // C
	Rain     float64 // mm
	Humidity float64 // mean relative humidity, percent
	Wind     float64 // mean at 2 m, m/s
}

// Mean is the day's mean temperature, the average of its least and greatest.
func (d Day) Mean() float64 { return (d.Min + d.Max) / 2 }

// Record is a run of days in date order.
type Record struct {
	Days []Day
	Gaps []time.Time // days missing from the run
}

// columns lists the names each field may go under, and the units each may be written in
// with their conversion to the base unit.
var columns = []struct {
	field string
	names []string
	units map[string]func(float64) float64
}{
	{"date", []string{"date", "day"}, nil},
	{"min", []string{"min", "tmin", "minimum", "low"}, temps},
	{"max", []string{"max", "tmax", "maximum", "high"}, temps},
	{"rain", []string{"rain", "rainfall", "precip", "precipitation"}, map[string]func(float64) float64{
		"mm": func(v float64) float64 { return v }, "in": func(v float64) float64 { return v * 25.4 },
	}},
	{"humidity", []string{"humidity", "rh"}, map[string]func(float64) float64{
		"%": func(v float64) float64 { return v },
	}},
	{"wind", []string{"wind", "windspeed"}, map[string]func(float64) float64{
		"m/s": func(v float64) float64 { return v }, "km/h": func(v float64) float64 { return v / 3.6 },
		"mph": func(v float64) float64 { return v * 0.44704 },
	}},
}

var temps = map[string]func(float64) float64{
	"c": func(v float64) float64 { return v },
	"f": func(v float64) float64 { return (v - 32) * 5 / 9 },
}

var header = regexp.MustCompile(`^\s*([a-zA-Z ]+?)\s*(?:\(\s*([^)]*?)\s*\))?\s*$`)

type column struct {
	field   string
	index   int
	convert func(float64) float64
}

func readHeader(cells []string) ([]column, error) {
	var out []column
	seen := map[string]bool{}
	for i, cell := range cells {
		m := header.FindStringSubmatch(strings.TrimPrefix(cell, "\uFEFF"))
		if m == nil {
			continue
		}
		name := strings.ReplaceAll(strings.ToLower(m[1]), " ", "")
		unit := strings.ToLower(m[2])
		for _, c := range columns {
			match := false
			for _, n := range c.names {
				if n == name {
					match = true
				}
			}
			if !match {
				continue
			}
			if seen[c.field] {
				return nil, fmt.Errorf("two columns give the %s", c.field)
			}
			seen[c.field] = true
			col := column{field: c.field, index: i}
			if c.units != nil {
				if unit == "" {
					for _, def := range []string{"c", "mm", "%", "m/s"} {
						if f, ok := c.units[def]; ok {
							col.convert = f
						}
					}
				} else if f, ok := c.units[unit]; ok {
					col.convert = f
				} else {
					return nil, fmt.Errorf("column %q: %q is not a unit for the %s", cell, m[2], c.field)
				}
			}
			out = append(out, col)
		}
	}
	for _, need := range []string{"date", "min", "max"} {
		if !seen[need] {
			return nil, fmt.Errorf("no %s column; a weather file needs date, min and max", need)
		}
	}
	return out, nil
}

// Read reads a weather file: a header naming date, min and max, with rain, humidity and wind
// if kept, each with its unit in brackets, as "max (F)" or "rain (in)".
func Read(r io.Reader) (Record, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.Comment = '#'
	cr.TrimLeadingSpace = true
	first, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return Record{}, fmt.Errorf("the weather file is empty")
	}
	if err != nil {
		return Record{}, fmt.Errorf("weather file: %v", err)
	}
	cols, err := readHeader(first)
	if err != nil {
		return Record{}, err
	}
	var rec Record
	for line := 2; ; line++ {
		cells, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Record{}, fmt.Errorf("weather file: %v", err)
		}
		if len(cells) == 1 && strings.TrimSpace(cells[0]) == "" {
			continue
		}
		d := Day{Rain: math.NaN(), Humidity: math.NaN(), Wind: math.NaN()}
		for _, c := range cols {
			if c.index >= len(cells) {
				return Record{}, fmt.Errorf("line %d: no %s", line, c.field)
			}
			cell := strings.TrimSpace(cells[c.index])
			if c.field == "date" {
				t, err := time.Parse("2006-01-02", cell)
				if err != nil {
					return Record{}, fmt.Errorf("line %d: %q is not a date like 2025-04-01", line, cell)
				}
				d.Date = t
				continue
			}
			if cell == "" {
				if c.field == "min" || c.field == "max" {
					return Record{}, fmt.Errorf("line %d: no %s temperature", line, c.field)
				}
				continue
			}
			v, err := strconv.ParseFloat(cell, 64)
			if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
				return Record{}, fmt.Errorf("line %d: %q is not a number", line, cell)
			}
			v = c.convert(v)
			switch c.field {
			case "min":
				d.Min = v
			case "max":
				d.Max = v
			case "rain":
				d.Rain = v
			case "humidity":
				d.Humidity = v
			case "wind":
				d.Wind = v
			}
		}
		if err := check(d, line); err != nil {
			return Record{}, err
		}
		if n := len(rec.Days); n > 0 {
			prev := rec.Days[n-1].Date
			if !d.Date.After(prev) {
				return Record{}, fmt.Errorf("line %d: %s does not follow %s", line, d.Date.Format("2006-01-02"), prev.Format("2006-01-02"))
			}
			for g := prev.AddDate(0, 0, 1); g.Before(d.Date); g = g.AddDate(0, 0, 1) {
				rec.Gaps = append(rec.Gaps, g)
			}
		}
		rec.Days = append(rec.Days, d)
	}
	if len(rec.Days) == 0 {
		return Record{}, fmt.Errorf("the weather file has no days")
	}
	return rec, nil
}

func check(d Day, line int) error {
	switch {
	case d.Min < -45 || d.Max > 55:
		return fmt.Errorf("line %d: %.1f to %.1f C is past any vineyard's weather", line, d.Min, d.Max)
	case d.Min > d.Max:
		return fmt.Errorf("line %d: the least, %.1f C, is above the greatest, %.1f C", line, d.Min, d.Max)
	case d.Rain < 0 || d.Rain > 1000:
		return fmt.Errorf("line %d: %.1f mm of rain", line, d.Rain)
	case d.Humidity < 0 || d.Humidity > 100:
		return fmt.Errorf("line %d: a humidity of %.0f%%", line, d.Humidity)
	case d.Wind < 0 || d.Wind > 60:
		return fmt.Errorf("line %d: a wind of %.1f m/s", line, d.Wind)
	}
	return nil
}

// Between returns the days from one date to another, both included.
func (r Record) Between(from, to time.Time) []Day {
	var out []Day
	for _, d := range r.Days {
		if !d.Date.Before(from) && !d.Date.After(to) {
			out = append(out, d)
		}
	}
	return out
}

// RainTotal is the rain over the days, counting only days that kept it.
func RainTotal(days []Day) float64 {
	total := 0.0
	for _, d := range days {
		if !math.IsNaN(d.Rain) {
			total += d.Rain
		}
	}
	return total
}
