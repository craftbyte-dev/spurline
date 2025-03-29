package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const ripe = "../../examples/carrow-ripeness-2024.csv"

func TestRipenessOfTheExample(t *testing.T) {
	r := run("ripeness", "--target", "24brix", "--style", "neutral", "--acid", "6", ripe)
	code(t, r, cli.OK)
	contains(t, r, "23 Sep  22.5  6.9   3.30  1.15 g  259 mg         3.3        245",
		"Sugar is rising 0.11 Brix a day; at that pace it reaches 24.0 Brix about 7 October.",
		"Acid falls 0.05 g/L a day and reaches 6.0 g/L about 10 October.",
		"Sugar loading stopped about 23 September, at 259 mg a berry.",
		"pick from 3 October to 13 October")
}

func TestRipenessPastAndShortLogs(t *testing.T) {
	r := run("ripeness", "--target", "22brix", "--acid", "7", ripe)
	code(t, r, cli.OK)
	contains(t, r, "Sugar is past the target of 22.0 Brix.", "Acid is already at or below 7.0 g/L.")
	early := writeFile(t, "early.csv", "date,brix,ta\n2024-09-01,18,9\n2024-09-08,19.6,\n")
	r = run("ripeness", "--acid", "6", early)
	code(t, r, cli.OK)
	contains(t, r, "reaches 23.5 Brix about 26 September", "1 Sep  18.0  9.0   -   -      -              2.0", "Acid: a trend needs two samples", "Sugar is still loading")
	one := writeFile(t, "one.csv", "date,brix\n2024-09-01,18\n")
	r = run("ripeness", one)
	code(t, r, cli.OK)
	contains(t, r, "Sugar: a trend needs two samples")
	flat := writeFile(t, "flat.csv", "date,brix\n2024-09-01,21\n2024-09-08,20.8\n")
	r = run("ripeness", flat)
	contains(t, r, "Sugar is not rising")
	at := writeFile(t, "at.csv", "date,brix\n2024-09-01,23\n2024-09-08,23.5\n")
	r = run("ripeness", at)
	contains(t, r, "Sugar is at 23.5 Brix, the target.")
}

func TestRipenessJSON(t *testing.T) {
	r := run("ripeness", "--json", "--target", "24brix", ripe)
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["target_date"] != "2024-10-07" || doc["plateau"] != "2024-09-23" || doc["samples"].(float64) != 7 {
		t.Fatalf("got %v", doc)
	}
}

func TestRipenessMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"ripeness"}, cli.Usage, "name one ripeness log"},
		{[]string{"ripeness", "--target", "sweet", ripe}, cli.Usage, "--target"},
		{[]string{"ripeness", "--fit", "1", ripe}, cli.Usage, "--fit"},
		{[]string{"ripeness", "--style", "jammy", ripe}, cli.Usage, "--style"},
		{[]string{"ripeness", "missing.csv"}, cli.Failed, "missing.csv"},
		{[]string{"ripeness", carrow}, cli.Failed, "no brix or sugar column"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}

func TestRipenessDrawing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ripe.svg")
	r := run("ripeness", "--style", "neutral", "--svg", path, ripe)
	code(t, r, cli.OK)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{"carrow-ripeness-2024.csv: ripening", "Brix and acid, g/L", "sugar a berry, mg",
		"target 23.5 Brix", "loading stops", "neutral from", "<circle"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	r = run("ripeness", "--svg", filepath.Join(t.TempDir(), "x", "y.svg"), ripe)
	if r.code != cli.Failed {
		t.Fatalf("got %d", r.code)
	}
}
