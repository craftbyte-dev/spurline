package must_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/spurline/must"
)

// FuzzParse holds the sugar reader to its range, and to reading back its own writing.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"23.5 Brix", "1.092", "SG 1.098", "92 Oe", "12.2 Baume", "0.995", "-2 brix", "40 bx", "sweet", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		s, err := must.Parse(text)
		if err != nil {
			return
		}
		if math.IsNaN(s.Brix) || s.Brix < must.MinBrix || s.Brix > must.MaxBrix {
			t.Fatalf("%q read as %v Brix", text, s.Brix)
		}
		for _, sc := range []must.Scale{must.Brix, must.SpecificGravity, must.Oechsle, must.Baume} {
			back, err := must.Parse(s.Write(sc))
			if err != nil {
				t.Fatalf("%q does not read back: %v", s.Write(sc), err)
			}
			if math.Abs(back.Brix-s.Brix) > 0.6 {
				t.Fatalf("%q came back as %v from %v", s.Write(sc), back.Brix, s.Brix)
			}
		}
	})
}
