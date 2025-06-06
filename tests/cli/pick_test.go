package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestPickABlockFromItsEstimate(t *testing.T) {
	r := run("pick", "--block", "B2", "--pickers", "18", "--rate", "110kg", "--hours", "7", "--intake", "12t", record)
	code(t, r, cli.OK)
	contains(t, r, "Picking block B2, its 5 August 2024 estimate of 17.2 t corrected by its record to 16.9 t with 18 pickers",
		"a day        12.0 t", "days         1.4", "bins in use  30 of 400 kg", "truckloads   4, about 2.5 a day",
		"The winery's 12.0 t a day holds the pace down; the crew could pick 13.9 t.")
}

func TestPickByDaysAndByMachine(t *testing.T) {
	r := run("pick", "--tonnes", "30t", "--days", "2")
	code(t, r, cli.OK)
	contains(t, r, "with 22 pickers", "days         1.9")
	if strings.Contains(r.out, "holds the pace") {
		t.Fatal("no intake given")
	}
	r = run("pick", "--tonnes", "50 short tons", "--machine", "9t", "--hours", "10", "--bin", "1t", "--per-truck", "8",
		"--turnaround", "2", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "a harvester at 9.9 short tons an hour", "short tons", "lb")
}

func TestPickMistakes(t *testing.T) {
	noest := writeFile(t, "noest.json", `{"name": "B", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP"}]}`)
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"pick", "--pickers", "5"}, cli.Usage, "--tonnes to pick"},
		{[]string{"pick", "--tonnes", "5t", "--block", "B1", record}, cli.Usage, "not both"},
		{[]string{"pick", "--tonnes", "x"}, cli.Usage, "--tonnes"},
		{[]string{"pick", "--block", "B9", record}, cli.Failed, "no block"},
		{[]string{"pick", "--block", "A", noest}, cli.Failed, "no estimate"},
		{[]string{"pick", "--block", "B1"}, cli.Usage, "name one vineyard record"},
		{[]string{"pick", "--tonnes", "5t", "--bin", "x", "--pickers", "5"}, cli.Usage, "--bin"},
		{[]string{"pick", "--tonnes", "5t", "--intake", "x", "--pickers", "5"}, cli.Usage, "--intake"},
		{[]string{"pick", "--tonnes", "5t", "--rate", "x", "--pickers", "5"}, cli.Usage, "--rate"},
		{[]string{"pick", "--tonnes", "5t"}, cli.Usage, "one of --pickers, --days or --machine"},
		{[]string{"pick", "--tonnes", "5t", "--pickers", "5", "--days", "2"}, cli.Usage, "one of"},
		{[]string{"pick", "--tonnes", "5t", "--machine", "x"}, cli.Usage, "--machine"},
		{[]string{"pick", "--tonnes", "5t", "--machine", "90t"}, cli.Failed, "harvester"},
		{[]string{"pick", "--tonnes", "5t", "--pickers", "5", "--hours", "20"}, cli.Failed, "pickers"},
		{[]string{"pick", "--tonnes", "5t", "--pickers", "5", "--per-truck", "0"}, cli.Failed, "bins of"},
		{[]string{"pick", "--tonnes", "5t", "--days", "2", "--hours", "-1"}, cli.Failed, "in 2 days"},
		{[]string{"pick", "--tonnes", "5t", "--pickers", "5", "--units", "x"}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
