package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestReportWithTheRecordsWeather(t *testing.T) {
	r := run("report", record)
	code(t, r, cli.OK)
	contains(t, r, "# Carrow Hill, the 2024 season", "## Climate", "Winkler region Ib", "The record is clean.")
}

func TestReportToAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "season.md")
	r := run("report", "--year", "2023", "--no-weather", "--out", path, record)
	code(t, r, cli.OK)
	contains(t, r, "Wrote the report of Carrow Hill to")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "the 2023 season") || strings.Contains(string(b), "## Climate") {
		t.Fatal(string(b))
	}
	r = run("report", "--weather", "../../examples/tarrawin-2024.csv", tarrawin)
	code(t, r, cli.OK)
	contains(t, r, "Winkler region IV")
}

func TestReportMistakes(t *testing.T) {
	nowhere := writeFile(t, "nowhere.json", `{"name": "N", "latitude": 44, "weather": "gone.csv", "blocks": [{"id": "A",
		"variety": "Riesling", "rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1,
		"row_spacing_m": 2.5, "vine_spacing_m": 1, "trellis": "VSP"}]}`)
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"report", "--weather", "w.csv", "--no-weather", record}, cli.Usage, "not both"},
		{[]string{"report"}, cli.Usage, "name one vineyard record"},
		{[]string{"report", nowhere}, cli.Failed, "gone.csv"},
		{[]string{"report", "--out", filepath.Join(t.TempDir(), "x", "r.md"), record}, cli.Failed, "could not write"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}

func TestReportFindsAWeatherFileByItsFullPath(t *testing.T) {
	abs, err := filepath.Abs("../../examples/carrow-hill-2024.csv")
	if err != nil {
		t.Fatal(err)
	}
	quoted := strings.ReplaceAll(abs, `\`, `\\`)
	path := writeFile(t, "abs.json", `{"name": "Abs", "latitude": 45.2, "weather": "`+quoted+`", "blocks": [{"id": "A",
		"variety": "Riesling", "rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1,
		"row_spacing_m": 2.5, "vine_spacing_m": 1, "trellis": "VSP", "harvests": [{"date": "2024-10-01", "tonnes": 8, "brix": 21}]}]}`)
	r := run("report", path)
	code(t, r, cli.OK)
	contains(t, r, "## Climate", "Winkler region Ib")
}
