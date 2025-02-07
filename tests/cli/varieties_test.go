package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestVarietiesListsTheCatalogue(t *testing.T) {
	r := run("varieties")
	code(t, r, cli.OK)
	contains(t, r, "variety", "Albarino", "Chardonnay", "1217", "8.0 t/ha", "Heat sums are C days")
	lines := strings.Split(r.out, "\n")
	if !strings.Contains(lines[1], "Albarino") {
		t.Fatalf("by name first: %q", lines[1])
	}
}

func TestVarietiesFiltersAndSorts(t *testing.T) {
	r := run("varieties", "--colour", "red", "--sort", "ripe")
	code(t, r, cli.OK)
	if strings.Contains(r.out, "Riesling") {
		t.Fatal("riesling is white")
	}
	lines := strings.Split(r.out, "\n")
	if !strings.Contains(lines[1], "Gamay") && !strings.Contains(lines[1], "Pinot noir") {
		t.Fatalf("earliest first: %q", lines[1])
	}
	if !strings.Contains(r.out, "Mourvedre") {
		t.Fatal("mourvedre is red")
	}
	r = run("varieties", "--colour", "white", "--sort", "yield", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "tons/acre")
	lines = strings.Split(r.out, "\n")
	if !strings.Contains(lines[1], "4.5 tons/acre") {
		t.Fatalf("heaviest first: %q", lines[1])
	}
}

func TestVarietiesShowsOne(t *testing.T) {
	r := run("varieties", "Spätburgunder")
	code(t, r, cli.OK)
	contains(t, r, "Pinot noir", "also called", "Pinot nero", "flowering at", "1219 C days", "berry", "1.2 g",
		"botrytis", "very high", "tight bunches")
	r = run("varieties", "pinot", "gris")
	code(t, r, cli.OK)
	contains(t, r, "Pinot gris")
	r = run("varieties", "--units", "us", "Grenache")
	code(t, r, cli.OK)
	contains(t, r, "3.1 tons/acre", "powdery mildew", "low")
}

func TestVarietiesJSON(t *testing.T) {
	r := run("varieties", "--json", "--colour", "white")
	code(t, r, cli.OK)
	var rows []map[string]any
	if err := json.Unmarshal([]byte(r.out), &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row["colour"] != "white" {
			t.Fatalf("got %v", row)
		}
	}
	r = run("varieties", "--json", "Syrah")
	code(t, r, cli.OK)
	var one map[string]any
	if err := json.Unmarshal([]byte(r.out), &one); err != nil {
		t.Fatal(err)
	}
	if one["name"] != "Syrah" || one["ripe"].(float64) != 3500 {
		t.Fatalf("got %v", one)
	}
}

func TestVarietiesMistakes(t *testing.T) {
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"varieties", "--colour", "pink"}, cli.Usage, "--colour"},
		{[]string{"varieties", "--sort", "colour"}, cli.Usage, "--sort"},
		{[]string{"varieties", "--units", "cubits"}, cli.Usage, "--units"},
		{[]string{"varieties", "--nonsense"}, cli.Usage, "not defined"},
		{[]string{"varieties", "Concord"}, cli.Failed, "no variety"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
