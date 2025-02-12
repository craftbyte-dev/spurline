package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestRootstocksLists(t *testing.T) {
	r := run("rootstocks")
	code(t, r, cli.OK)
	contains(t, r, "stock", "1103P", "Fercal", "40%", "Riparia Gloire", "Ratings run from 1")
}

func TestRootstocksShowsOne(t *testing.T) {
	r := run("rootstocks", "1103", "Paulsen")
	code(t, r, cli.OK)
	contains(t, r, "1103P", "V. berlandieri x V. rupestris", "4 of 5", "up to 17%", "drought", "very good", "delays")
	r = run("rootstocks", "--json", "own roots")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["phylloxera"].(float64) != 1 {
		t.Fatalf("got %v", doc)
	}
}

func TestRootstocksRecommends(t *testing.T) {
	r := run("rootstocks", "--phylloxera", "--lime", "18", "--dry", "--vigour", "moderate")
	code(t, r, cli.OK)
	contains(t, r, "score", "why", "stocks ruled out; --all lists them")
	lines := strings.Split(r.out, "\n")
	// 1103P and 110R stand only 17% lime, so the drought stock left with moderate vigour wins
	if !strings.Contains(lines[1], "Fercal") || strings.Contains(r.out, "1103P") {
		t.Fatalf("top: %q", lines[1])
	}
	if strings.Contains(r.out, "Riparia Gloire") {
		t.Fatal("riparia gloire is out on 18% lime")
	}
	r = run("rootstocks", "--phylloxera", "--lime", "18", "--all")
	code(t, r, cli.OK)
	contains(t, r, "ruled out:", "Riparia Gloire", "stands 6% active lime")
}

func TestRootstocksWhenNothingSuits(t *testing.T) {
	r := run("rootstocks", "--lime", "45")
	code(t, r, cli.Findings)
	contains(t, r, "No stock in the catalogue suits this site", "Fercal")
}

func TestRootstocksJSON(t *testing.T) {
	r := run("rootstocks", "--json")
	code(t, r, cli.OK)
	var rows []map[string]any
	if err := json.Unmarshal([]byte(r.out), &rows); err != nil || len(rows) < 15 {
		t.Fatalf("got %d rows %v", len(rows), err)
	}
	r = run("rootstocks", "--json", "--nematodes", "--salinity", "5")
	code(t, r, cli.OK)
	var doc struct {
		Choices []struct {
			Name    string
			Score   float64
			Reasons []string
		}
		RuledOut []map[string]string `json:"ruled_out"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Choices) == 0 || len(doc.RuledOut) == 0 || doc.Choices[0].Score < doc.Choices[len(doc.Choices)-1].Score {
		t.Fatalf("got %+v", doc)
	}
}

func TestRootstocksMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"rootstocks", "--vigour", "huge"}, cli.Usage, "vigour"},
		{[]string{"rootstocks", "--lime", "80"}, cli.Usage, "active lime"},
		{[]string{"rootstocks", "AXR1"}, cli.Failed, "no rootstock"},
		{[]string{"rootstocks", "--dry=maybe"}, cli.Usage, "invalid boolean"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
