package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestSoilOfASiltLoam(t *testing.T) {
	r := run("soil", "--sand", "22", "--silt", "56", "--clay", "22", "--organic", "2.8", "--gravel", "10", "--roots", "1.2m", "--lime", "9")
	code(t, r, cli.OK)
	contains(t, r, "silt loam (22% sand, 56% silt, 22% clay)", "field capacity    32.6% by volume", "wilting point     14.9% by volume",
		"available water   160 mm a metre", "191.5 mm over 1.2 m", "Rootstocks that suit it: Gravesac, 161-49C, Fercal.")
}

func TestSoilFillsTheThirdPartAndUS(t *testing.T) {
	r := run("soil", "--sand", "85", "--clay", "5", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "loamy sand (85% sand, 10% silt, 5% clay)", "in a foot", " ft")
	if strings.Contains(r.out, "Rootstocks") {
		t.Fatal("stocks only with lime or salt")
	}
	r = run("soil", "--silt", "20", "--clay", "60")
	contains(t, r, "clay (20% sand")
	r = run("soil", "--sand", "30", "--silt", "30")
	contains(t, r, "clay (30% sand, 30% silt, 40% clay)")
	r = run("soil", "--sand", "30", "--silt", "40", "--clay", "30", "--lime", "50")
	code(t, r, cli.OK)
	contains(t, r, "No rootstock in the catalogue suits it.")
}

func TestSoilJSON(t *testing.T) {
	r := run("soil", "--json", "--sand", "40", "--silt", "40", "--clay", "20", "--salinity", "5")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["texture"] != "loam" || len(doc["rootstocks"].([]any)) != 3 {
		t.Fatalf("got %v", doc)
	}
	r = run("soil", "--json", "--sand", "40", "--silt", "40", "--clay", "20")
	if strings.Contains(r.out, "rootstocks") {
		t.Fatal("none asked for")
	}
}

func TestSoilMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"soil", "--sand", "40"}, cli.Usage, "at least two"},
		{[]string{"soil", "--sand", "40", "--clay", "20", "--roots", "x"}, cli.Usage, "--roots"},
		{[]string{"soil", "--sand", "60", "--silt", "40", "--clay", "20"}, cli.Failed, "make 120.0%"},
		{[]string{"soil", "--sand", "40", "--clay", "20", "--lime", "80"}, cli.Usage, "active lime"},
		{[]string{"soil", "--sand", "40", "--clay", "20", "--units", "x"}, cli.Usage, "--units"},
		{[]string{"soil", "--sand", "40", "--clay", "20", "lab.csv"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
