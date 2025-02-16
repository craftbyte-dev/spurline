package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const carrow = "../../examples/carrow-hill-2024.csv"

func TestClimateOfTheExampleSeason(t *testing.T) {
	r := run("climate", "--latitude", "45.2", carrow)
	code(t, r, cli.OK)
	contains(t, r, "the 2024 season (1 Apr 2024 to 31 Oct 2024)", "degree days above 10 C  1213 C days  Winkler Ib",
		"Huglin index            1791", "cool", "cool night index        9.9 C", "frost days              5",
		"rain                    237 mm", "Winkler Ib suits pinot noir")
	if strings.Contains(r.out, "month") {
		t.Fatal("months only when asked")
	}
}

func TestClimateMonthlyAndUS(t *testing.T) {
	r := run("climate", "--latitude", "45.2", "--monthly", "--units", "us", carrow)
	code(t, r, cli.OK)
	contains(t, r, "degree days above 50 F  2184 F days", "days above 95 F", "month", "Apr 2024", "Oct 2024", " F ", " in")
	r = run("climate", "--latitude", "45.2", "--method", "sine", carrow)
	code(t, r, cli.OK)
	contains(t, r, "by the sine method")
}

func TestClimateJSON(t *testing.T) {
	r := run("climate", "--json", "--latitude", "45.2", "--year", "2024", carrow)
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["gdd"].(float64) != 1213 || doc["winkler"] != "Ib" || doc["complete"].(float64) != 1 {
		t.Fatalf("got %v", doc)
	}
}

func TestClimateOfAPartSeason(t *testing.T) {
	path := writeFile(t, "june.csv", "date,min,max\n2025-04-01,5,18\n2025-06-30,12,26\n")
	r := run("climate", "--latitude", "44", path)
	code(t, r, cli.OK)
	contains(t, r, "the 2025 season", "The record holds 1% of the season's days")
	south := writeFile(t, "south.csv", "date,min,max\n2024-11-01,12,28\n2024-12-15,14,31\n")
	r = run("climate", "--latitude", "-34.9", "--monthly", south)
	code(t, r, cli.OK)
	contains(t, r, "the 2025 season (1 Oct 2024 to 30 Apr 2025)", "Mar 2025  -")
}

func TestClimateMistakes(t *testing.T) {
	bad := writeFile(t, "bad.csv", "date,min,max\n2025-04-01,25,18\n")
	early := writeFile(t, "early.csv", "date,min,max\n2025-02-01,5,18\n")
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"climate", carrow}, cli.Usage, "--latitude"},
		{[]string{"climate", "--latitude", "45"}, cli.Usage, "name one weather file"},
		{[]string{"climate", "--latitude", "45", carrow, carrow}, cli.Usage, "name one weather file"},
		{[]string{"climate", "--latitude", "45", "--method", "x", carrow}, cli.Usage, "--method"},
		{[]string{"climate", "--latitude", "45", "--units", "x", carrow}, cli.Usage, "--units"},
		{[]string{"climate", "--latitude", "45", "missing.csv"}, cli.Failed, "missing.csv"},
		{[]string{"climate", "--latitude", "45", bad}, cli.Failed, "above the greatest"},
		{[]string{"climate", "--latitude", "45", "--year", "2019", carrow}, cli.Failed, "no days in the 2019 season"},
		{[]string{"climate", "--latitude", "45", early}, cli.Failed, "no days in the 2024 season"},
		{[]string{"climate", "--latitude", "80", carrow}, cli.Failed, "outside where vines grow"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}

func TestClimateDrawsTheSeason(t *testing.T) {
	path := filepath.Join(t.TempDir(), "heat.svg")
	r := run("climate", "--latitude", "45.2", "--svg", path, carrow)
	code(t, r, cli.OK)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{"carrow-hill-2024.csv: degree days above 10 C, 2024", "Winkler Ib", "Winkler II",
		"degree days, average", "</svg>"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if strings.Contains(doc, "Winkler V") {
		t.Fatal("region V is far past this season")
	}
	r = run("climate", "--latitude", "45.2", "--svg", filepath.Join(t.TempDir(), "no", "such", "dir.svg"), carrow)
	if r.code != cli.Failed || !strings.Contains(r.err, "could not write") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
