package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const record = "../../examples/carrow-hill.json"

func TestInfoOfTheExample(t *testing.T) {
	r := run("info", record)
	code(t, r, cli.OK)
	contains(t, r, "Carrow Hill, ../../examples/carrow-hill.json", "elevation       180 m", "blocks          5",
		"planted         7.32 ha", "vines           28747, 3927 vines a hectare", "planted from    2006 to 2018",
		"picked in 2024  58.3 t, 8.0 t/ha on the blocks picked", "Pinot noir  3.40 ha  46%")
	r = run("info", "--units", "us", record)
	code(t, r, cli.OK)
	contains(t, r, "acres", "short tons", "tons/acre", "vines an acre", "591 ft")
}

func TestInfoOfABareRecord(t *testing.T) {
	bare := writeFile(t, "bare.json", `{"name": "One Row", "latitude": -34.5, "blocks": [{"id": "A", "variety": "Shiraz",
		"rootstock": "own roots", "planted": 1998, "rows": 1, "vines": 100, "area_ha": 0.03, "row_spacing_m": 3,
		"vine_spacing_m": 1, "trellis": "bush"}]}`)
	r := run("info", bare)
	code(t, r, cli.OK)
	contains(t, r, "planted in    1998", "Syrah")
	if strings.Contains(r.out, "picked in") || strings.Contains(r.out, "elevation") {
		t.Fatal("nothing picked and no elevation")
	}
	r = run("info", "--json", bare)
	if strings.Contains(r.out, "picked_t") {
		t.Fatal("nothing picked")
	}
}

func TestInfoJSON(t *testing.T) {
	r := run("info", "--json", record)
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["blocks"].(float64) != 5 || doc["picked_t"].(float64) != 58.3 || doc["varieties_ha"].(map[string]any)["Riesling"].(float64) != 1.2 {
		t.Fatalf("got %v", doc)
	}
}

func TestInfoMistakes(t *testing.T) {
	bad := writeFile(t, "bad.json", `{"name": "x"}`)
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"info"}, cli.Usage, "name one vineyard record"},
		{[]string{"info", record, record}, cli.Usage, "name one vineyard record"},
		{[]string{"info", "missing.json"}, cli.Failed, "missing.json"},
		{[]string{"info", bad}, cli.Failed, "no blocks"},
		{[]string{"info", "--units", "x", record}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
