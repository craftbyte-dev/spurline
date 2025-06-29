// Package budget prices a block: the cost of planting it, from the bill of materials and a
// price list, and the cost of a year's work on it.
package budget

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/craftbyte-dev/spurline/establish"
)

// Prices is a price list.
type Prices struct {
	Currency string             `json:"currency"`
	Items    map[string]float64 `json:"items"`  // each item of a bill, by its name, a unit
	PerHa    map[string]float64 `json:"per_ha"` // jobs priced by the hectare, such as ripping
	Wage     float64            `json:"wage"`   // an hour of labour, on costs included
}

// ReadPrices reads a price list, refusing fields it does not know.
func ReadPrices(r io.Reader) (Prices, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return Prices{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var p Prices
	if err := dec.Decode(&p); err != nil {
		return Prices{}, fmt.Errorf("not a price list: %v", err)
	}
	if strings.TrimSpace(p.Currency) == "" {
		return Prices{}, fmt.Errorf("the price list names no currency")
	}
	if p.Wage < 0 {
		return Prices{}, fmt.Errorf("a wage of %g", p.Wage)
	}
	for k, v := range p.Items {
		if v < 0 {
			return Prices{}, fmt.Errorf("%s at %g", k, v)
		}
	}
	for k, v := range p.PerHa {
		if v < 0 {
			return Prices{}, fmt.Errorf("%s at %g a hectare", k, v)
		}
	}
	return p, nil
}

// Line is one line of a costing.
type Line struct {
	Name     string
	Quantity float64
	Unit     string
	Price    float64
	Cost     float64
}

// Costing is what something costs.
type Costing struct {
	Lines   []Line
	Total   float64
	Missing []string // items the list has no price for, left out of the total
}

// Establish prices planting a block from its bill of materials, area in m2, adding the
// list's jobs priced by the hectare.
func Establish(items []establish.Item, area float64, p Prices) (Costing, error) {
	if area <= 0 {
		return Costing{}, fmt.Errorf("an area of %g m2", area)
	}
	var c Costing
	for _, it := range items {
		price, ok := p.Items[it.Name]
		if !ok {
			c.Missing = append(c.Missing, it.Name)
			continue
		}
		l := Line{it.Name, it.Quantity, it.Unit, price, it.Quantity * price}
		c.Lines = append(c.Lines, l)
		c.Total += l.Cost
	}
	var jobs []string
	for k := range p.PerHa {
		jobs = append(jobs, k)
	}
	sort.Strings(jobs)
	for _, k := range jobs {
		l := Line{k, area / 1e4, "ha", p.PerHa[k], p.PerHa[k] * area / 1e4}
		c.Lines = append(c.Lines, l)
		c.Total += l.Cost
	}
	return c, nil
}

// Labour prices a year's work, hours, at the list's wage.
func Labour(hours float64, p Prices) Line {
	return Line{"labour", hours, "hours", p.Wage, hours * p.Wage}
}
