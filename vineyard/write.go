package vineyard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Encode writes the record as indented JSON, as the reader takes it back.
func (v Vineyard) Encode() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// blockAt is the index of a block by its id, ignoring case.
func (v Vineyard) blockAt(id string) (int, error) {
	for i, b := range v.Blocks {
		if strings.EqualFold(b.ID, id) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("no block %q in %s", id, v.Name)
}

// AddSpray adds a spray to a block, keeping its sprays in date order, and checks the record
// still holds together.
func (v *Vineyard) AddSpray(id string, s Spray) error {
	i, err := v.blockAt(id)
	if err != nil {
		return err
	}
	if _, ok := v.Product(s.Product); !ok {
		return fmt.Errorf("%q is not among the record's products; add it to the products first", s.Product)
	}
	p, _ := v.Product(s.Product)
	s.Product = p.Name
	b := &v.Blocks[i]
	b.Sprays = append(b.Sprays, s)
	sort.SliceStable(b.Sprays, func(x, y int) bool { return b.Sprays[x].Date.Before(b.Sprays[y].Date.Time) })
	return v.Check()
}

// AddEstimate adds a crop estimate to a block, in date order, and checks the record.
func (v *Vineyard) AddEstimate(id string, e Estimate) error {
	i, err := v.blockAt(id)
	if err != nil {
		return err
	}
	b := &v.Blocks[i]
	b.Estimates = append(b.Estimates, e)
	sort.SliceStable(b.Estimates, func(x, y int) bool { return b.Estimates[x].Date.Before(b.Estimates[y].Date.Time) })
	return v.Check()
}

// AddHarvest adds a pick to a block, in date order, and checks the record.
func (v *Vineyard) AddHarvest(id string, h Harvest) error {
	i, err := v.blockAt(id)
	if err != nil {
		return err
	}
	b := &v.Blocks[i]
	b.Harvests = append(b.Harvests, h)
	sort.SliceStable(b.Harvests, func(x, y int) bool { return b.Harvests[x].Date.Before(b.Harvests[y].Date.Time) })
	return v.Check()
}
