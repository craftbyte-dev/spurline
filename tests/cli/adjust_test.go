package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestAdjustChaptalises(t *testing.T) {
	r := run("adjust", "--volume", "2400l", "--sugar", "19.5brix", "--to", "12.5%", "--zone", "b")
	code(t, r, cli.OK)
	contains(t, r, "To bring 2400 l of must at 19.5 Brix up to 12.5%", "sucrose", "kg", "batch after",
		"sucrose        64.2 kg", "raise          1.46%", "Within zone B's 2.0%")
	r = run("adjust", "--volume", "600gal", "--sugar", "19.5brix", "--to", "12.5 %", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "600 gal", " lb")
}

func TestAdjustFindsARaisePastTheZone(t *testing.T) {
	r := run("adjust", "--volume", "1000l", "--sugar", "16brix", "--to", "12%", "--zone", "c i")
	code(t, r, cli.Findings)
	contains(t, r, "Zone C I allows a raise of 1.5% at most")
}

func TestAdjustWatersBack(t *testing.T) {
	r := run("adjust", "--volume", "5000l", "--sugar", "28brix", "--to", "25brix")
	code(t, r, cli.OK)
	contains(t, r, "from 28.0 Brix down to 25.0 Brix", "water", "acid after     88% of what it was")
}

func TestAdjustAcid(t *testing.T) {
	r := run("adjust", "--volume", "2000l", "--acid", "5", "--to-acid", "6.5", "--ph", "3.7")
	code(t, r, cli.OK)
	contains(t, r, "To raise 2000 l of must from 5.0 to 6.5 g/L as tartaric (3.3 to 4.2 as sulfuric)",
		"tartaric       1.50 g/L, 3.00 kg in all", "pH after       about 3.53", "test again")
	r = run("adjust", "--volume", "1000l", "--acid", "10", "--to-acid", "8", "--ph", "3")
	code(t, r, cli.OK)
	contains(t, r, "To lower", "bicarbonate    2.67 g/L")
	r = run("adjust", "--volume", "1000l", "--acid", "10", "--to-acid", "8", "--ph", "3", "--product", "carbonate")
	code(t, r, cli.OK)
	contains(t, r, "carbonate      1.33 g/L")
}

func TestAdjustMistakes(t *testing.T) {
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"adjust"}, cli.Usage, "--volume"},
		{[]string{"adjust", "--volume", "0l", "--sugar", "20brix", "--to", "12%"}, cli.Usage, "--volume"},
		{[]string{"adjust", "--volume", "10l"}, cli.Usage, "give --sugar and --to"},
		{[]string{"adjust", "--volume", "10l", "--sugar", "20brix"}, cli.Usage, "both --sugar and --to"},
		{[]string{"adjust", "--volume", "10l", "--sugar", "20brix", "--to", "12%", "--acid", "5"}, cli.Usage, "one at a time"},
		{[]string{"adjust", "--volume", "10l", "--sugar", "x", "--to", "12%"}, cli.Usage, "--sugar"},
		{[]string{"adjust", "--volume", "10l", "--sugar", "20brix", "--to", "x%"}, cli.Usage, "not a percentage"},
		{[]string{"adjust", "--volume", "10l", "--sugar", "20brix", "--to", "12%", "--zone", "d"}, cli.Usage, "--zone"},
		{[]string{"adjust", "--volume", "10l", "--sugar", "20brix", "--to", "x"}, cli.Usage, "--to"},
		{[]string{"adjust", "--volume", "10l", "--sugar", "26brix", "--to", "12%"}, cli.Failed, "already make"},
		{[]string{"adjust", "--volume", "10l", "--sugar", "20brix", "--to", "24brix"}, cli.Failed, "water cannot raise"},
		{[]string{"adjust", "--volume", "10l", "--acid", "5"}, cli.Usage, "both --acid and --to-acid"},
		{[]string{"adjust", "--volume", "10l", "--acid", "5", "--to-acid", "6", "--product", "lime"}, cli.Failed, "no product"},
		{[]string{"adjust", "--volume", "10l", "--units", "x"}, cli.Usage, "--units"},
		{[]string{"adjust", "--volume", "10l", "tank.json"}, cli.Usage, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
