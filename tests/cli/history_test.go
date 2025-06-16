package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestHistoryOfABlock(t *testing.T) {
	r := run("history", "--block", "B2", record)
	code(t, r, cli.OK)
	contains(t, r, "B2 Long Pinot, Carrow Hill", "2009         planted   8159 vines of Pinot noir on 101-14 Mgt, VSP",
		"12 Jun 2024  spray     Myclobutanil at 0.3 l/ha against powdery", "5 Aug 2024   estimate  17.2 t",
		"7 Oct 2024   harvest   7.2 t, 24.1 Brix, 6.1 g/L acid, pH 3.42, to estate")
}

func TestHistoryFiltered(t *testing.T) {
	r := run("history", "--block", "b2", "--only", "harvest", "--from", "2023-01-01", "--until", "2023-12-31", record)
	code(t, r, cli.OK)
	contains(t, r, "2 Oct 2023  harvest  18.8 t, 23.4 Brix, to estate")
	if strings.Contains(r.out, "spray") || strings.Contains(r.out, "2024") {
		t.Fatalf("got %q", r.out)
	}
	r = run("history", "--block", "G1", "--only", "estimate", tarrawin)
	code(t, r, cli.OK)
	contains(t, r, "Nothing is recorded in that span.")
}

func TestHistoryMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"history", record}, cli.Usage, "--block"},
		{[]string{"history", "--block", "B1", "--only", "pruning", record}, cli.Usage, "--only"},
		{[]string{"history", "--block", "B1", "--from", "x", record}, cli.Usage, "--from"},
		{[]string{"history", "--block", "B1", "--until", "x", record}, cli.Usage, "--until"},
		{[]string{"history", "--block", "B1"}, cli.Usage, "name one vineyard record"},
		{[]string{"history", "--block", "B9", record}, cli.Failed, "no block"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
