package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestYieldsOfTheExample(t *testing.T) {
	r := run("yields", record)
	code(t, r, cli.OK)
	contains(t, r, "B2     2022  13.4 t  6.5 t/ha   14.8 t    91%           22.9", "B2     2024  16.3 t  8.0 t/ha   17.2 t    95%           23.9",
		"2023  67.5 t", "2024  58.3 t", "multiply by each block's record", "B2     0.98", "B4     1.05")
}

func TestYieldsOfOneBlock(t *testing.T) {
	r := run("yields", "--block", "g1", "--units", "us", tarrawin)
	code(t, r, cli.OK)
	contains(t, r, "G1     2024  10.8 short tons", "  -   ", "G1     1.00")
	if strings.Contains(r.out, "the vineyard picked") {
		t.Fatal("no totals for one block")
	}
	bare := writeFile(t, "bare.json", `{"name": "B", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP"}]}`)
	r = run("yields", bare)
	contains(t, r, "No harvests are recorded.")
}

func TestYieldsJSON(t *testing.T) {
	r := run("yields", "--json", "--block", "B4", record)
	code(t, r, cli.OK)
	var docs []map[string]any
	if err := json.Unmarshal([]byte(r.out), &docs); err != nil {
		t.Fatal(err)
	}
	if len(docs) != 3 || docs[2]["picked_t"].(float64) != 11.3 || docs[2]["estimate_t"].(float64) != 10.5 {
		t.Fatalf("got %v", docs)
	}
	r = run("yields", "--json", "--block", "G1", tarrawin)
	if strings.Contains(r.out, "brix") || strings.Contains(r.out, "estimate") {
		t.Fatalf("got %s", r.out)
	}
}

func TestYieldsMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"yields", "--block", "Z", record}, cli.Failed, "no block"},
		{[]string{"yields"}, cli.Usage, "name one vineyard record"},
		{[]string{"yields", "--units", "x", record}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
