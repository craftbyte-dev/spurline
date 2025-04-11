package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestFrostListsTheStages(t *testing.T) {
	r := run("frost")
	code(t, r, cli.OK)
	contains(t, r, "stage", "dormant", "-17.0 C", "budburst     -3.3 C", "flowering")
	r = run("frost", "--units", "us")
	contains(t, r, "26.1 F")
}

func TestFrostOneNight(t *testing.T) {
	r := run("frost", "--stage", "budburst", "--low", "-2.5C", "--dew", "-7C")
	code(t, r, cli.OK)
	contains(t, r, "Buds at budburst (green tissue showing): a tenth are killed at -3.3 C, nine tenths at -7.2 C.",
		"At -2.5 C about 0% of buds would be lost.", "Start sprinklers when the air falls to 0.3 C")
	r = run("frost", "--stage", "second leaf", "--low", "25F", "--air", "40F", "--humidity", "45%", "--margin", "1F", "--units", "us")
	code(t, r, cli.Findings)
	contains(t, r, "At 25.0 F about 89% of buds", "dew point of 20.3 F", "falls to 35.4 F", "Start sprinklers when the air falls to")
}

func TestFrostScansASpring(t *testing.T) {
	r := run("frost", "--stage", "first leaf", "--from", "2024-03-15", "--to", "2024-05-15", carrow)
	code(t, r, cli.Findings)
	contains(t, r, "15 Mar to 15 May 2024, buds at first leaf", "7 Apr 2024  -3.4 C  13%", "1 night would have cost buds")
	r = run("frost", "--stage", "first leaf", "--from", "2024-05-01", "--to", "2024-09-30", carrow)
	code(t, r, cli.OK)
	contains(t, r, "No night was cold enough")
}

func TestFrostMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"frost", "--low", "-2C"}, cli.Usage, "--stage"},
		{[]string{"frost", "--stage", "veraison"}, cli.Usage, "--stage"},
		{[]string{"frost", "--stage", "budburst", "--low", "x"}, cli.Usage, "--low"},
		{[]string{"frost", "--stage", "budburst", "--dew", "x"}, cli.Usage, "--dew"},
		{[]string{"frost", "--stage", "budburst", "--dew", "-5C", "--air", "3C"}, cli.Usage, "not both"},
		{[]string{"frost", "--stage", "budburst", "--air", "3C"}, cli.Usage, "both --air and --humidity"},
		{[]string{"frost", "--stage", "budburst", "--air", "x", "--humidity", "50%"}, cli.Usage, "--air"},
		{[]string{"frost", "--stage", "budburst", "--air", "3C", "--humidity", "x"}, cli.Usage, "--humidity"},
		{[]string{"frost", "--stage", "budburst", "--air", "3C", "--humidity", "150%"}, cli.Usage, "outside 0 to 100"},
		{[]string{"frost", "--stage", "budburst", "--dew", "-5C", "--margin", "x"}, cli.Usage, "needs a unit"},
		{[]string{"frost", "--stage", "budburst", "--dew", "-5C", "--margin", "xC"}, cli.Usage, "not a number of degrees"},
		{[]string{"frost", "--stage", "budburst", "--dew", "-5C", "--margin", "9C"}, cli.Failed, "margin"},
		{[]string{"frost", "--stage", "budburst", "--from", "x", carrow}, cli.Usage, "--from"},
		{[]string{"frost", "--stage", "budburst", "--to", "x", carrow}, cli.Usage, "--to"},
		{[]string{"frost", "--stage", "budburst", "missing.csv"}, cli.Failed, "missing.csv"},
		{[]string{"frost", "--units", "x"}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
