package cli

// Readers of the option values many commands share, so each reports a mistake the same way.

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/vineyard"
)

// need is a quantity a command cannot run without: the option's name, its text and where
// to put the value read.
type need struct {
	flag, text string
	to         *float64
}

// required reads quantities of one kind that must each be given and above zero, in order,
// stopping at the first missing or wrong.
func required(kind units.Kind, needs ...need) error {
	for _, n := range needs {
		if n.text == "" {
			return usagef("give the --%s", n.flag)
		}
		v, err := units.Positive(n.text, kind)
		if err != nil {
			return usagef("--%s: %v", n.flag, err)
		}
		*n.to = v
	}
	return nil
}

// dateOption reads a date option, or gives the fallback when it is empty.
func dateOption(flag, text string, fallback time.Time) (time.Time, error) {
	if text == "" {
		return fallback, nil
	}
	t, err := time.Parse("2006-01-02", text)
	if err != nil {
		return time.Time{}, usagef("--%s: %q is not a date like 2025-04-01", flag, text)
	}
	return t, nil
}

// blockOf finds a block of a record by its id, saying which record lacks it.
func blockOf(v vineyard.Vineyard, id string) (vineyard.Block, error) {
	b, ok := v.Block(id)
	if !ok {
		return vineyard.Block{}, fmt.Errorf("no block %q in %s", id, v.Name)
	}
	return b, nil
}
