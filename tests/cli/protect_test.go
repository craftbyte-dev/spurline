package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestProtectAFrostNight(t *testing.T) {
	r := run("protect", "--stage", "budburst", "--low", "-4C", "--inversion", "3C", "--wind", "1m/s", "--area", "2.05ha", "--hours", "7")
	code(t, r, cli.Findings)
	contains(t, r, "A night falling to -4.0 C with buds at budburst, over 2.05 ha:", "wind machines: they win 1.5 C, enough",
		"overhead sprinklers at 3.2 mm an hour", "Sprinklers: 1081 l/min, 454 m3 over 7 hours.",
		"Wind machines: 1 machine, winning 1.5 C, burning 77 l of diesel.")
}

func TestProtectABlockAndWhenNotNeeded(t *testing.T) {
	r := run("protect", "--stage", "first swell", "--low", "-4C", "--block", "B2", "--record", record)
	code(t, r, cli.OK)
	contains(t, r, "over block B2, 2.05 ha", "no protection needed")
	r = run("protect", "--stage", "second leaf", "--low", "25F", "--wind", "8mph", "--area", "5acres", "--units", "us")
	code(t, r, cli.Findings)
	contains(t, r, "gpm", " gal over 8 hours", "Wind machines will not help: a wind of 3.6 m/s")
	r = run("protect", "--stage", "budburst", "--low", "-9C", "--area", "1ha")
	code(t, r, cli.Findings)
	contains(t, r, "not sprinklers: a low of -9.0 C is past what sprinklers can hold")
	if strings.Contains(r.out, "Sprinklers:") {
		t.Fatal("no sprinkler plan past their reach")
	}
}

func TestProtectMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"protect", "--low", "-3C"}, cli.Usage, "--stage"},
		{[]string{"protect", "--stage", "veraison", "--low", "-3C"}, cli.Usage, "--stage"},
		{[]string{"protect", "--stage", "budburst", "--low", "x"}, cli.Usage, "--low"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "--inversion", "x"}, cli.Usage, "--inversion"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "--wind", "x"}, cli.Usage, "--wind"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C"}, cli.Usage, "--area to protect"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "--area", "1ha", "--block", "B1"}, cli.Usage, "not both"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "--area", "x"}, cli.Usage, "--area"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "--block", "B1"}, cli.Usage, "--record"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "--block", "B1", "--record", "missing.json"}, cli.Failed, "missing.json"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "--block", "B9", "--record", record}, cli.Failed, "no block"},
		{[]string{"protect", "--stage", "budburst", "--low", "-4C", "--area", "1ha", "--hours", "30"}, cli.Failed, "hours"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "--units", "x"}, cli.Usage, "--units"},
		{[]string{"protect", "--stage", "budburst", "--low", "-3C", "f"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
