package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestMustOnEveryScale(t *testing.T) {
	r := run("must", "22brix")
	code(t, r, cli.OK)
	contains(t, r, "22.0 Brix", "SG 1.092", "92 Oe", "12.2 Baume", "will ferment",
		"makes 12.8% alcohol", "16.83 g/L for each degree")
	r = run("must", "95", "oe")
	code(t, r, cli.OK)
	contains(t, r, "SG 1.095")
}

func TestMustCorrectsAHydrometer(t *testing.T) {
	r := run("must", "--temperature", "27C", "1.096")
	code(t, r, cli.OK)
	contains(t, r, "SG 1.098", "Corrected from 27C to the hydrometer's 20C")
	r = run("must", "--temperature", "60F", "--calibrated", "60F", "1.096")
	code(t, r, cli.OK)
	contains(t, r, "SG 1.096")
}

func TestMustFactors(t *testing.T) {
	r := run("must", "--per-degree", "18", "--solids", "30", "24 brix")
	code(t, r, cli.OK)
	contains(t, r, "makes 13.0% alcohol", "at 18.00 g/L")
}

func TestMustJSON(t *testing.T) {
	r := run("must", "--json", "24brix")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["brix"].(float64) != 24 || doc["potential_abv"].(float64) != 14.22 || doc["corrected"] != false {
		t.Fatalf("got %v", doc)
	}
}

func TestMustRefractometerMidFerment(t *testing.T) {
	r := run("must", "--original", "24brix", "--now", "12brix")
	code(t, r, cli.OK)
	contains(t, r, "A must of 24.0 Brix reading 12.0 Brix", "true gravity", "alcohol so far", "sugar left")
	r = run("must", "--original", "24brix", "--now", "8brix")
	code(t, r, cli.OK)
	contains(t, r, "dry or nearly so")
	r = run("must", "--json", "--original", "24brix", "--now", "24brix")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["sugar_left"].(float64) != 1 || doc["abv"].(float64) != 0 {
		t.Fatalf("got %v", doc)
	}
}

func TestMustMistakes(t *testing.T) {
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"must"}, cli.Usage, "give a reading"},
		{[]string{"must", "sweet"}, cli.Usage, "not a sugar reading"},
		{[]string{"must", "--temperature", "hot", "22brix"}, cli.Usage, "--temperature"},
		{[]string{"must", "--temperature", "20C", "--calibrated", "x", "22brix"}, cli.Usage, "--calibrated"},
		{[]string{"must", "--temperature", "60C", "22brix"}, cli.Failed, "outside the 0 to 45"},
		{[]string{"must", "--per-degree", "30", "22brix"}, cli.Usage, "14 to 20"},
		{[]string{"must", "--original", "24brix"}, cli.Usage, "both --original and --now"},
		{[]string{"must", "--original", "24brix", "--now", "8brix", "22brix"}, cli.Usage, "not 22brix"},
		{[]string{"must", "--original", "x", "--now", "8brix"}, cli.Usage, "--original"},
		{[]string{"must", "--original", "24brix", "--now", "x"}, cli.Usage, "--now"},
		{[]string{"must", "--original", "20brix", "--now", "22brix"}, cli.Failed, "between 0 and the original"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
