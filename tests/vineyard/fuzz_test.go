package vineyard_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/lint"
	"github.com/craftbyte-dev/spurline/report"
	"github.com/craftbyte-dev/spurline/vineyard"
)

// FuzzParse holds the record reader to never panicking, and every record it accepts to
// lint, report and gather its seasons without panicking either.
func FuzzParse(f *testing.F) {
	for _, path := range []string{"../../examples/carrow-hill.json", "../../examples/tarrawin.json"} {
		b, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(b))
	}
	f.Add(`{"name": "x", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling", "rootstock": "SO4",
		"planted": 2010, "rows": 1, "vines": 1, "area_ha": 0.001, "row_spacing_m": 1, "vine_spacing_m": 1, "trellis": "VSP",
		"harvests": [{"date": "2024-10-01", "tonnes": 0}]}]}`)
	f.Add(`{"name": "x"}`)
	f.Fuzz(func(t *testing.T, text string) {
		v, err := vineyard.Parse(strings.NewReader(text))
		if err != nil {
			return
		}
		_ = lint.Run(v)
		_ = report.Write(v, report.Options{})
		for _, b := range v.Blocks {
			_ = b.Seasons()
			_ = b.Correction()
		}
	})
}
