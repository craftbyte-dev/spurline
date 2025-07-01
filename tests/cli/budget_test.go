package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const prices = "../../examples/prices.json"

func TestBudgetForABlock(t *testing.T) {
	r := run("budget", "--prices", prices, "--system", "VSP", "--rows", "2.5m", "--vines", "1m", "--length", "212m", "--width", "105m",
		"--machine", "harvest")
	code(t, r, cli.OK)
	contains(t, r, "Planting 2.23 ha of VSP with 8159 vines:", "grafted vines            8567      4.60     39408 USD",
		"trellis building         2.23 ha   5200.00  11575 USD", "To plant: 104472 USD, 46933 USD a hectare.",
		"Not priced, so left out: wire coils.", "A year's work once bearing: 673 hours, 16481 USD at 24.50 an hour")
}

func TestBudgetInUSUnits(t *testing.T) {
	r := run("budget", "--prices", prices, "--system", "high wire", "--rows", "11ft", "--vines", "6ft", "--length", "900ft",
		"--width", "400ft", "--units", "us", "--south", "--sprays", "6")
	code(t, r, cli.OK)
	contains(t, r, "acres of High wire", "acres", "To plant:")
}

func TestBudgetMistakes(t *testing.T) {
	bad := writeFile(t, "bad.json", `{"items": {}}`)
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"budget", "--system", "VSP"}, cli.Usage, "--prices"},
		{[]string{"budget", "--prices", prices, "--system", "espalier"}, cli.Usage, "--system"},
		{[]string{"budget", "--prices", prices, "--system", "VSP", "--machine", "x"}, cli.Usage, "--machine"},
		{[]string{"budget", "--prices", "missing.json", "--system", "VSP"}, cli.Failed, "missing.json"},
		{[]string{"budget", "--prices", bad, "--system", "VSP"}, cli.Failed, "no currency"},
		{[]string{"budget", "--prices", prices, "--system", "VSP"}, cli.Usage, "--rows and --vines"},
		{[]string{"budget", "--prices", prices, "--system", "VSP", "--rows", "2m", "--vines", "1m", "--length", "200m",
			"--width", "50m", "--sprays", "99"}, cli.Usage, "99 sprays"},
		{[]string{"budget", "--prices", prices, "--system", "VSP", "--units", "x"}, cli.Usage, "--units"},
		{[]string{"budget", "--prices", prices, "--system", "VSP", "f"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
