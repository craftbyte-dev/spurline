package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const tarrawin = "../../examples/tarrawin.json"

func TestLintTheExamples(t *testing.T) {
	r := run("lint", record, tarrawin)
	code(t, r, cli.Findings)
	contains(t, r, "carrow-hill.json: clean",
		"tarrawin.json: S1: error: picked on 2024-03-04, 23 days after Trifloxystrobin on 2024-02-10, inside its 35 day interval [pre-harvest]",
		"tarrawin.json: G1: note: the pick on 2024-03-20 has no Brix [harvest-figures]",
		"tarrawin.json: 1 error, 0 warnings, 1 note")
	r = run("lint", record)
	code(t, r, cli.OK)
	notes := writeFile(t, "notes.json", `{"name": "N", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP", "harvests": [{"date": "2024-10-01", "tonnes": 8}]}]}`)
	r = run("lint", notes)
	code(t, r, cli.OK)
	r = run("lint", "--strict", notes)
	code(t, r, cli.Findings)
}

func TestLintFindsAWarning(t *testing.T) {
	bad := writeFile(t, "bad.json", `{"name": "Thin", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 500, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP"}]}`)
	r := run("lint", bad)
	code(t, r, cli.Findings)
	contains(t, r, "A: warning: 500 vines is 12% of the 4000", "0 errors, 1 warning, 0 notes")
}

func TestLintRules(t *testing.T) {
	r := run("lint", "--rules")
	code(t, r, cli.OK)
	contains(t, r, "vine-count", "row-width", "first-crop", "harvest-figures", "pre-harvest")
}

func TestLintMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"lint"}, cli.Usage, "name the vineyard records"},
		{[]string{"lint", "missing.json"}, cli.Failed, "missing.json"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
