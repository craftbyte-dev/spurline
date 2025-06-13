package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const count = "../../examples/carrow-b3-count.csv"

func TestReplantABlockFromTheRecord(t *testing.T) {
	r := run("replant", "--block", "B3", "--record", record, count)
	code(t, r, cli.OK)
	contains(t, r, "Replanting block B3, 30 rows of about 214 vines:", "missing         79 of 2568 counted, 3.1%",
		"to interplant   18", "rows to pull    9, past 25% missing", "vines to order  244, with 5% spare",
		"crop forgone    0.5 t while they grow, over 3 years")
}

func TestReplantByRowLength(t *testing.T) {
	r := run("replant", "--per-row", "214", "--crop", "6lb", "--pull-at", "50%", "--spares", "10%", "--years", "4", "--units", "us", count)
	code(t, r, cli.OK)
	contains(t, r, "Replanting the rows counted:", "to interplant   79", "short tons")
	if strings.Contains(r.out, "rows to pull") {
		t.Fatal("no row is half gone")
	}
}

func TestReplantMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"replant", count}, cli.Usage, "--per-row, or a --block"},
		{[]string{"replant", "--per-row", "10", "--block", "B3", count}, cli.Usage, "not both"},
		{[]string{"replant", "--block", "B3", count}, cli.Usage, "--record"},
		{[]string{"replant", "--block", "B3", "--record", "missing.json", count}, cli.Failed, "missing.json"},
		{[]string{"replant", "--block", "B9", "--record", record, count}, cli.Failed, "no block"},
		{[]string{"replant", "--per-row", "214", "--crop", "x", count}, cli.Usage, "--crop"},
		{[]string{"replant", "--per-row", "214", "--pull-at", "x", count}, cli.Usage, "--pull-at"},
		{[]string{"replant", "--per-row", "214", "--spares", "x", count}, cli.Usage, "--spares"},
		{[]string{"replant", "--per-row", "214"}, cli.Usage, "one file"},
		{[]string{"replant", "--per-row", "214", "missing.csv"}, cli.Failed, "missing.csv"},
		{[]string{"replant", "--per-row", "214", carrow}, cli.Failed, "no row column"},
		{[]string{"replant", "--per-row", "40", count}, cli.Failed, "row 1 has no vine 151; its rows hold 40"},
		{[]string{"replant", "--per-row", "214", "--units", "x", count}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
