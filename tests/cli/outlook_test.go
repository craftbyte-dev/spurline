package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestOutlookForTheRecord(t *testing.T) {
	r := run("outlook", record)
	code(t, r, cli.OK)
	contains(t, r, "Carrow Hill, the 2024 season, from ../../examples/carrow-hill-2024.csv",
		"B2     Pinot noir  12 Apr    14 Jun     23 Aug    10 Oct", "B4     Riesling    21 Apr", "Pick in the order B2, B3, B5, B1, B4.")
	r = run("outlook", tarrawin)
	code(t, r, cli.OK)
	contains(t, r, "S1     Syrah      10 Aug    25 Nov     24 Jan    5 Mar", "Pick in the order S1, G1, M1.")
}

func TestOutlookFromAPartSeason(t *testing.T) {
	text := "date,min,max\n"
	for _, mon := range []struct {
		m    string
		n    int
		l, h float64
	}{{"01", 31, 0, 8}, {"02", 29, 1, 10}, {"03", 31, 4, 14}, {"04", 30, 7, 19}, {"05", 31, 10, 23}, {"06", 30, 13, 27}} {
		for d := 1; d <= mon.n; d++ {
			text += "2024-" + mon.m + "-" + two(d) + "," + ftoa(mon.l) + "," + ftoa(mon.h) + "\n"
		}
	}
	path := writeFile(t, "june.csv", text)
	r := run("outlook", "--weather", path, "--year", "2024", record)
	code(t, r, cli.OK)
	contains(t, r, " *", "* projected at the pace of the record's last fortnight.")
}

func TestOutlookMistakes(t *testing.T) {
	bare := writeFile(t, "bare.json", `{"name": "B", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP"}]}`)
	late := writeFile(t, "late.csv", "date,min,max\n2024-06-01,10,24\n")
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"outlook"}, cli.Usage, "name one vineyard record"},
		{[]string{"outlook", bare}, cli.Usage, "names no weather file"},
		{[]string{"outlook", "--weather", "missing.csv", record}, cli.Failed, "missing.csv"},
		{[]string{"outlook", "--weather", late, record}, cli.Failed, "must start by"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
