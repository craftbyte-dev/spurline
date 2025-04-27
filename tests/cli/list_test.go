package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestListTheBlocks(t *testing.T) {
	r := run("list", record)
	code(t, r, cli.OK)
	contains(t, r, "block  name", "crop 2024", "B1     Top Chardonnay", "B2     Long Pinot      Pinot noir  777",
		"16.3 t", "8.0 t/ha", "Scott Henry")
	lines := strings.Split(r.out, "\n")
	if !strings.HasPrefix(strings.TrimSpace(lines[1]), "B1") {
		t.Fatalf("by id: %q", lines[1])
	}
}

func TestListFiltersAndSorts(t *testing.T) {
	r := run("list", "--variety", "spatburgunder", "--sort", "yield", record)
	code(t, r, cli.OK)
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if len(lines) != 3 || !strings.HasPrefix(strings.TrimSpace(lines[1]), "B2") || !strings.HasPrefix(strings.TrimSpace(lines[2]), "B3") {
		t.Fatalf("got %q", r.out)
	}
	r = run("list", "--sort", "age", record)
	if !strings.HasPrefix(strings.TrimSpace(strings.Split(r.out, "\n")[1]), "B1") {
		t.Fatal("oldest first")
	}
	r = run("list", "--sort", "area", record)
	if !strings.HasPrefix(strings.TrimSpace(strings.Split(r.out, "\n")[1]), "B2") {
		t.Fatal("largest first")
	}
	r = run("list", "--rootstock", "3309 Couderc", record)
	if !strings.Contains(r.out, "B3") || strings.Contains(r.out, "B1 ") {
		t.Fatalf("got %q", r.out)
	}
	r = run("list", "--rootstock", "1103P", record)
	contains(t, r, "No block matches.")
	r = run("list", "--year", "2023", "--units", "us", record)
	contains(t, r, "crop 2023", " -", "acres")
}

func TestListJSON(t *testing.T) {
	r := run("list", "--json", "--variety", "riesling", record)
	code(t, r, cli.OK)
	var docs []map[string]any
	if err := json.Unmarshal([]byte(r.out), &docs); err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 || docs[0]["id"] != "B4" || docs[0]["picked_t"].(float64) != 11.3 {
		t.Fatalf("got %v", docs)
	}
	r = run("list", "--json", "--rootstock", "1103P", record)
	if strings.TrimSpace(r.out) != "[]" {
		t.Fatalf("got %q", r.out)
	}
}

func TestListMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"list", "--variety", "Concord", record}, cli.Usage, "--variety"},
		{[]string{"list", "--rootstock", "AXR1", record}, cli.Usage, "--rootstock"},
		{[]string{"list", "--sort", "colour", record}, cli.Usage, "--sort"},
		{[]string{"list"}, cli.Usage, "name one vineyard record"},
		{[]string{"list", "--units", "x", record}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
