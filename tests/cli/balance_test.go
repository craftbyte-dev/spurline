package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

var balanceBase = []string{"balance", "--latitude", "45.2", "--rows", "2.4m", "--vines", "1.2m", "--height", "1.1m", "--width", "0.45m"}

func bal(extra ...string) []string { return append(append([]string{}, balanceBase...), extra...) }

func TestBalanceThroughTheSeason(t *testing.T) {
	r := run(bal("--soil", "silt loam", "--trigger", "55%", "--refill", "30%", "--weekly", carrow)...)
	code(t, r, cli.OK)
	contains(t, r, "1 Apr to 31 Oct 2024, a root zone holding 200.0 mm, 90.0 mm of it readily",
		"rain the roots used     141.0 mm", "irrigation              51.0 mm in 1 watering, 147 l a vine",
		"days under stress       14", "least stress factor     0.82", "week of", "1 Apr    15.3 mm  4.9 mm")
}

func TestBalanceWithoutIrrigationAndOptions(t *testing.T) {
	r := run(bal("--available", "120mm", "--roots", "0.8m", "--readily", "40%", "--start", "20%", "--from", "2024-06-01",
		"--to", "2024-08-31", "--units", "us", carrow)...)
	code(t, r, cli.OK)
	contains(t, r, "1 Jun to 31 Aug 2024", "0.00 in in 0 waterings", " in")
	if strings.Contains(r.out, "week of") {
		t.Fatal("weeks only when asked")
	}
	r = run(bal("--soil", "sand", "--trigger", "40%", "--max", "15mm", carrow)...)
	code(t, r, cli.OK)
	contains(t, r, "waterings")
}

func TestBalanceMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"balance", carrow}, cli.Usage, "--latitude"},
		{[]string{"balance", "--latitude", "45", carrow}, cli.Usage, "give the --rows"},
		{bal("--width", "x", carrow), cli.Usage, "--width"},
		{bal(carrow), cli.Usage, "--soil texture or the --available"},
		{bal("--soil", "loam", "--available", "100mm", carrow), cli.Usage, "not both"},
		{bal("--soil", "peat", carrow), cli.Usage, "clay, clay loam, loam"},
		{bal("--available", "x", carrow), cli.Usage, "--available"},
		{bal("--soil", "loam", "--roots", "x", carrow), cli.Usage, "--roots"},
		{bal("--soil", "loam", "--readily", "x", carrow), cli.Usage, "--readily"},
		{bal("--soil", "loam", "--start", "x", carrow), cli.Usage, "--start"},
		{bal("--soil", "loam", "--trigger", "x", carrow), cli.Usage, "--trigger"},
		{bal("--soil", "loam", "--refill", "x", carrow), cli.Usage, "--refill"},
		{bal("--soil", "loam", "--max", "x", carrow), cli.Usage, "--max"},
		{bal("--soil", "loam", "--from", "x", carrow), cli.Usage, "--from"},
		{bal("--soil", "loam", "--to", "x", carrow), cli.Usage, "--to"},
		{bal("--soil", "loam", "--trigger", "30%", "--refill", "40%", carrow), cli.Failed, "below the trigger"},
		{bal("--soil", "loam"), cli.Usage, "name one weather file"},
		{bal("--soil", "loam", "--units", "x", carrow), cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
