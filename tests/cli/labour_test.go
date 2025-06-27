package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestLabourForTheRecord(t *testing.T) {
	r := run("labour", "--machine", "harvest,pruning", record)
	code(t, r, cli.OK)
	contains(t, r, "B4     Scott Henry  1.20 ha  263              315", "1706 hours in the year; the busiest month is July at 354 hours, a crew of 3.")
	if strings.Contains(r.out, "task") {
		t.Fatal("tasks only for a single area")
	}
	r = run("labour", tarrawin)
	code(t, r, cli.OK)
	contains(t, r, "Bush", "High wire", "the busiest month is March")
}

func TestLabourForAnArea(t *testing.T) {
	r := run("labour", "--system", "VSP", "--area", "2ha")
	code(t, r, cli.OK)
	contains(t, r, "pruning            110.0            hand     Jan Feb Mar", "spraying           15.0             tractor",
		"898 hours in the year; the busiest month is September at 152 hours, a crew of 1.")
	r = run("labour", "--system", "lyre", "--area", "4 acres", "--skip", "crop thinning", "--south", "--units", "us", "--sprays", "8")
	code(t, r, cli.OK)
	contains(t, r, "Lyre", "acres", "Jul Aug Sep")
	if strings.Contains(r.out, "crop thinning") {
		t.Fatal("skipped")
	}
}

func TestLabourMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"labour"}, cli.Usage, "--system and --area, or a vineyard record"},
		{[]string{"labour", "--system", "VSP", record}, cli.Usage, "not both"},
		{[]string{"labour", "--system", "espalier", "--area", "1ha"}, cli.Usage, "--system"},
		{[]string{"labour", "--system", "VSP"}, cli.Usage, "--area"},
		{[]string{"labour", "--system", "VSP", "--area", "x"}, cli.Usage, "--area"},
		{[]string{"labour", "--machine", "crop thinning", record}, cli.Usage, "--machine: no task"},
		{[]string{"labour", "--skip", "dancing", record}, cli.Usage, "--skip: no task"},
		{[]string{"labour", "--sprays", "99", record}, cli.Usage, "99 sprays"},
		{[]string{"labour", "missing.json"}, cli.Failed, "missing.json"},
		{[]string{"labour", "--units", "x", record}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
