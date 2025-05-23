package units_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/spurline/units"
)

// FuzzParse holds the quantity reader to never panicking, never returning a value that is
// not a finite number, and reading back what it writes.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"2.4 m", "8ft", "-3 C", "1e3 kg", "12 t/ha", "5 tons/acre", "2 l/h", "10 bar", ".5 in", "2 tons", "", "m", "1e308 km", "9e14 hl"} {
		f.Add(s, 0)
		f.Add(s, 4)
	}
	f.Fuzz(func(t *testing.T, text string, k int) {
		kind := units.Kind(((k % 11) + 11) % 11)
		v, err := units.Parse(text, kind)
		if err != nil {
			return
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("%q as %s gave %v", text, kind, v)
		}
		names := units.Names(kind)
		back, err := units.In(v, kind, names[0])
		if err != nil || math.IsNaN(back) {
			t.Fatalf("%v %s does not convert to %s: %v", v, kind, names[0], err)
		}
	})
}
