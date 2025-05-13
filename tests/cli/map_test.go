package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func drawn(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMapByVariety(t *testing.T) {
	path := filepath.Join(t.TempDir(), "map.svg")
	r := run("map", "--svg", path, record)
	code(t, r, cli.OK)
	contains(t, r, "Drew 5 blocks of carrow-hill.json, by variety, into")
	doc := drawn(t, path)
	for _, want := range []string{"Carrow Hill by variety", ">Pinot noir<", ">Chardonnay<", "#7b2d5b", "#d9c25a", "<polygon"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if strings.Contains(doc, "blocks without corners") {
		t.Fatal("every Carrow Hill block has corners")
	}
}

func TestMapByYieldAgeAndRootstock(t *testing.T) {
	dir := t.TempDir()
	r := run("map", "--colour", "yield", "--svg", filepath.Join(dir, "y.svg"), record)
	code(t, r, cli.OK)
	doc := drawn(t, filepath.Join(dir, "y.svg"))
	if !strings.Contains(doc, "by yield, 2024") || !strings.Contains(doc, "6.4 t/ha") || !strings.Contains(doc, "9.4 t/ha") {
		t.Fatal(doc)
	}
	r = run("map", "--colour", "age", "--year", "2025", "--svg", filepath.Join(dir, "a.svg"), tarrawin)
	code(t, r, cli.OK)
	doc = drawn(t, filepath.Join(dir, "a.svg"))
	if !strings.Contains(doc, "63 years") || !strings.Contains(doc, "blocks without corners") {
		t.Fatal(doc)
	}
	r = run("map", "--colour", "rootstock", "--svg", filepath.Join(dir, "r.svg"), record)
	code(t, r, cli.OK)
	if !strings.Contains(drawn(t, filepath.Join(dir, "r.svg")), ">101-14 Mgt<") {
		t.Fatal("rootstocks in the legend")
	}
	one := writeFile(t, "one.json", `{"name": "One", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP"}]}`)
	r = run("map", "--colour", "age", "--svg", filepath.Join(dir, "o.svg"), one)
	code(t, r, cli.OK)
}

func TestMapMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"map", record}, cli.Usage, "--svg"},
		{[]string{"map", "--svg", "m.svg", "--colour", "soil", record}, cli.Usage, "--colour"},
		{[]string{"map", "--svg", "m.svg"}, cli.Usage, "name one vineyard record"},
		{[]string{"map", "--svg", filepath.Join(t.TempDir(), "x", "m.svg"), record}, cli.Failed, "could not write"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
