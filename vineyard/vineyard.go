// Package vineyard reads and checks a vineyard's record: one JSON file holding the site,
// each block with what is planted in it and how, and the season's record of sprays, crop
// estimates and harvests, with the products used.
package vineyard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/craftbyte-dev/spurline/rootstock"
	"github.com/craftbyte-dev/spurline/trellis"
	"github.com/craftbyte-dev/spurline/variety"
)

// Date is a calendar day written as 2025-04-01.
type Date struct{ time.Time }

// UnmarshalJSON reads a date.
func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("a date is written as \"2025-04-01\"")
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return fmt.Errorf("%q is not a date like 2025-04-01", s)
	}
	d.Time = t
	return nil
}

// MarshalJSON writes a date.
func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.Format("2006-01-02")) }

// Spray is one spray of a block.
type Spray struct {
	Date    Date    `json:"date"`
	Product string  `json:"product"`
	Rate    float64 `json:"rate"` // of the product a hectare, in its label's unit
	Water   float64 `json:"water_l_ha,omitempty"`
	Note    string  `json:"note,omitempty"`
}

// Estimate is a crop estimate made in the season.
type Estimate struct {
	Date   Date    `json:"date"`
	Tonnes float64 `json:"tonnes"`
}

// Harvest is a pick of a block, or part of one.
type Harvest struct {
	Date   Date    `json:"date"`
	Tonnes float64 `json:"tonnes"`
	Brix   float64 `json:"brix,omitempty"`
	Acid   float64 `json:"acid,omitempty"`
	PH     float64 `json:"ph,omitempty"`
	Buyer  string  `json:"buyer,omitempty"`
}

// Block is one block of the vineyard.
type Block struct {
	ID        string       `json:"id"`
	Name      string       `json:"name,omitempty"`
	Variety   string       `json:"variety"`
	Clone     string       `json:"clone,omitempty"`
	Rootstock string       `json:"rootstock"`
	Planted   int          `json:"planted"`
	Rows      int          `json:"rows"`
	Vines     int          `json:"vines"`
	Area      float64      `json:"area_ha"`
	RowSpace  float64      `json:"row_spacing_m"`
	VineSpace float64      `json:"vine_spacing_m"`
	Trellis   string       `json:"trellis"`
	Bearing   float64      `json:"bearing,omitempty"`
	Corners   [][2]float64 `json:"corners,omitempty"`
	Sprays    []Spray      `json:"sprays,omitempty"`
	Estimates []Estimate   `json:"estimates,omitempty"`
	Harvests  []Harvest    `json:"harvests,omitempty"`
	Notes     string       `json:"notes,omitempty"`
}

// Picked is the tonnes picked off the block in a year.
func (b Block) Picked(year int) float64 {
	t := 0.0
	for _, h := range b.Harvests {
		if h.Date.Year() == year {
			t += h.Tonnes
		}
	}
	return t
}

// Product is a spray product the record names.
type Product struct {
	Name   string  `json:"name"`
	FRAC   string  `json:"frac,omitempty"`   // the resistance group of a fungicide
	Target string  `json:"target,omitempty"` // powdery, downy, botrytis, weeds, insects
	PHI    int     `json:"phi_days,omitempty"`
	REI    float64 `json:"rei_hours,omitempty"`
	Unit   string  `json:"unit,omitempty"` // of the rate: kg or l
}

// Vineyard is the whole record.
type Vineyard struct {
	Name      string    `json:"name"`
	Latitude  float64   `json:"latitude"`
	Elevation float64   `json:"elevation_m,omitempty"`
	Weather   string    `json:"weather,omitempty"` // a weather file beside the record
	Blocks    []Block   `json:"blocks"`
	Products  []Product `json:"products,omitempty"`
}

// Parse reads a vineyard record, refusing fields it does not know so a misspelt one is not
// silently lost, and checks it.
func Parse(r io.Reader) (Vineyard, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return Vineyard{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var v Vineyard
	if err := dec.Decode(&v); err != nil {
		return Vineyard{}, fmt.Errorf("not a vineyard record: %v", err)
	}
	if dec.More() {
		return Vineyard{}, fmt.Errorf("not a vineyard record: more follows the first document")
	}
	return v, v.Check()
}

// Product finds a product by name, ignoring case.
func (v Vineyard) Product(name string) (Product, bool) {
	for _, p := range v.Products {
		if strings.EqualFold(p.Name, name) {
			return p, true
		}
	}
	return Product{}, false
}

// Block finds a block by its id, ignoring case.
func (v Vineyard) Block(id string) (Block, bool) {
	for _, b := range v.Blocks {
		if strings.EqualFold(b.ID, id) {
			return b, true
		}
	}
	return Block{}, false
}

// Check refuses a record that is not whole: names that are not in the catalogues, figures
// out of range, blocks named twice, sprays of products the record does not list.
func (v Vineyard) Check() error {
	var errs []string
	add := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }
	if strings.TrimSpace(v.Name) == "" {
		add("the vineyard has no name")
	}
	if v.Latitude < -60 || v.Latitude > 60 || v.Latitude == 0 {
		add("a latitude of %g is not where vines grow", v.Latitude)
	}
	if v.Elevation < -500 || v.Elevation > 4000 {
		add("an elevation of %g m", v.Elevation)
	}
	if len(v.Blocks) == 0 {
		add("the vineyard has no blocks")
	}
	products := map[string]bool{}
	for i, p := range v.Products {
		k := strings.ToLower(p.Name)
		switch {
		case p.Name == "":
			add("product %d has no name", i+1)
		case products[k]:
			add("product %q is listed twice", p.Name)
		case p.PHI < 0 || p.PHI > 120 || p.REI < 0 || p.REI > 720:
			add("product %q: a pre harvest interval of %d days and re entry of %g hours", p.Name, p.PHI, p.REI)
		}
		products[k] = true
	}
	ids := map[string]bool{}
	for i, b := range v.Blocks {
		at := fmt.Sprintf("block %d", i+1)
		if b.ID != "" {
			at = "block " + b.ID
		}
		k := strings.ToLower(b.ID)
		switch {
		case b.ID == "":
			add("%s has no id", at)
		case ids[k]:
			add("%s is listed twice", at)
		}
		ids[k] = true
		if _, err := variety.Named(b.Variety); err != nil {
			add("%s: %v", at, err)
		}
		if _, err := rootstock.Named(b.Rootstock); err != nil {
			add("%s: %v", at, err)
		}
		if _, err := trellis.Named(b.Trellis); err != nil {
			add("%s: %v", at, err)
		}
		switch {
		case b.Planted < 1850 || b.Planted > 2100:
			add("%s: planted in %d", at, b.Planted)
		case b.Rows <= 0 || b.Vines <= 0 || b.Vines < b.Rows:
			add("%s: %d rows of %d vines", at, b.Rows, b.Vines)
		case b.Area <= 0 || b.Area > 500:
			add("%s: an area of %g ha", at, b.Area)
		case b.RowSpace < 0.8 || b.RowSpace > 6 || b.VineSpace < 0.5 || b.VineSpace > 4:
			add("%s: a spacing of %g by %g m", at, b.RowSpace, b.VineSpace)
		case b.Bearing < 0 || b.Bearing >= 180:
			add("%s: a row bearing of %g", at, b.Bearing)
		}
		for j, s := range b.Sprays {
			switch {
			case s.Date.IsZero():
				add("%s, spray %d: no date", at, j+1)
			case !products[strings.ToLower(s.Product)]:
				add("%s, spray on %s: %q is not among the products", at, s.Date.Format("2006-01-02"), s.Product)
			case s.Rate < 0 || math.IsNaN(s.Rate):
				add("%s, spray on %s: a rate of %g", at, s.Date.Format("2006-01-02"), s.Rate)
			}
		}
		for _, h := range b.Harvests {
			if h.Date.IsZero() || h.Tonnes < 0 || h.Brix < 0 || h.Brix > 40 {
				add("%s: a harvest of %g t at %g Brix on %s", at, h.Tonnes, h.Brix, h.Date.Format("2006-01-02"))
			}
		}
		for _, e := range b.Estimates {
			if e.Date.IsZero() || e.Tonnes < 0 {
				add("%s: an estimate of %g t on %s", at, e.Tonnes, e.Date.Format("2006-01-02"))
			}
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// Sorted returns the blocks in order of id.
func (v Vineyard) Sorted() []Block {
	out := append([]Block(nil), v.Blocks...)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
