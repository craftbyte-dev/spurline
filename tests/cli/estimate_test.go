package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const counts = "../../examples/carrow-bunch-counts.csv"

func TestEstimateFromAFileOfCounts(t *testing.T) {
	r := run("estimate", "--vines", "8159", "--missing", "2%", "--lag", "52g", "--area", "2.05ha", counts)
	code(t, r, cli.OK)
	contains(t, r, "From 30 vines, a mean of 34.1 bunches a vine, and twice the lag phase weight of 104 g:",
		"crop           28.4 t", "range          26.2 t to 30.5 t, within 8%", "on each vine   3.55 kg",
		"yield          13.8 t/ha", "vines bearing  7996")
	if strings.Contains(r.out, "count ") {
		t.Fatal("the margin is met")
	}
}

func TestEstimateFromAListAskingForMoreVines(t *testing.T) {
	r := run("estimate", "--vines", "4000", "--bunches", "20,40,25,38,30", "--variety", "Syrah", "--correction", "0.9")
	code(t, r, cli.OK)
	contains(t, r, "From 5 vines", "Syrah's usual bunch of 130 g", "times 0.90 from the block's record",
		"The counts vary by 28%; count 32 vines to come within 10%.")
	r = run("estimate", "--vines", "10", "--bunches", "30", "--bunch", "100g")
	code(t, r, cli.OK)
	contains(t, r, "none from a single vine")
}

func TestEstimateInUSUnitsAndJSON(t *testing.T) {
	r := run("estimate", "--vines", "3000", "--bunches", "30 32 28 31", "--bunch", "0.25lb", "--area", "3acres", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "short tons", "tons/acre", " lb")
	r = run("estimate", "--json", "--vines", "8159", "--lag", "52g", "--area", "2.05ha", counts)
	code(t, r, cli.OK)
	var doc map[string]float64
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["vines_counted"] != 30 || doc["bunch_kg"] != 0.104 || doc["high_kg"] <= doc["crop_kg"] {
		t.Fatalf("got %v", doc)
	}
	r = run("estimate", "--json", "--vines", "8", "--bunches", "30", "--bunch", "100g")
	if strings.Contains(r.out, "high_kg") {
		t.Fatal("no range from one vine")
	}
}

func TestEstimateMistakes(t *testing.T) {
	noCol := writeFile(t, "c.csv", "vine,clusters\n1,30\n")
	bad := writeFile(t, "b.csv", "vine,bunches\n1,lots\n")
	short := writeFile(t, "s.csv", "vine,bunches\n1\n")
	blank := writeFile(t, "e.csv", "")
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"estimate", "--vines", "10"}, cli.Usage, "give the bunch counts"},
		{[]string{"estimate", "--bunches", "1", counts}, cli.Usage, "not both"},
		{[]string{"estimate", "a.csv", "b.csv"}, cli.Usage, "one file"},
		{[]string{"estimate", "missing.csv"}, cli.Failed, "missing.csv"},
		{[]string{"estimate", noCol}, cli.Failed, "no bunches column"},
		{[]string{"estimate", bad}, cli.Failed, "not a count"},
		{[]string{"estimate", short}, cli.Failed, "no bunches"},
		{[]string{"estimate", blank}, cli.Failed, "no header"},
		{[]string{"estimate", "--bunches", "x"}, cli.Usage, "--bunches"},
		{[]string{"estimate", "--bunches", ","}, cli.Usage, "--bunches"},
		{[]string{"estimate", "--bunches", "-3"}, cli.Failed, "a count of -3"},
		{[]string{"estimate", "--vines", "10", "--bunches", "30", "--missing", "x"}, cli.Usage, "--missing"},
		{[]string{"estimate", "--vines", "10", "--bunches", "30"}, cli.Usage, "one of --bunch, --lag or --variety"},
		{[]string{"estimate", "--vines", "10", "--bunches", "30", "--bunch", "1g", "--lag", "1g"}, cli.Usage, "one of"},
		{[]string{"estimate", "--vines", "10", "--bunches", "30", "--bunch", "x"}, cli.Usage, "--bunch"},
		{[]string{"estimate", "--vines", "10", "--bunches", "30", "--lag", "x"}, cli.Usage, "--lag"},
		{[]string{"estimate", "--vines", "10", "--bunches", "30", "--variety", "Concord"}, cli.Usage, "--variety"},
		{[]string{"estimate", "--vines", "10", "--bunches", "30", "--bunch", "1g", "--area", "x"}, cli.Usage, "--area"},
		{[]string{"estimate", "--vines", "10", "--bunches", "30", "--bunch", "1g", "--margin", "x"}, cli.Usage, "--margin"},
		{[]string{"estimate", "--vines", "0", "--bunches", "30", "--bunch", "100g"}, cli.Failed, "a block of 0 vines"},
		{[]string{"estimate", "--units", "x", "--bunches", "1"}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
