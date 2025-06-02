package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const petioles = "../../examples/carrow-petioles-2024.csv"

func TestPetioleOfTheExample(t *testing.T) {
	r := run("petiole", "--stage", "bloom", petioles)
	code(t, r, cli.Findings)
	contains(t, r, "block  N     P     K       Ca", "B4     1.78  0.24  1.22 -  1.96", "K:Mg", "4.8",
		"Ranges at bloom: N 1.6 to 2.8%;", "B 25 to 50 ppm;", "! B4: K low: 1.22%, below 1.5")
}

func TestPetioleAtVeraisonAndClean(t *testing.T) {
	r := run("petiole", "--stage", "veraison", petioles)
	code(t, r, cli.Findings)
	contains(t, r, "N high", "Ranges at veraison")
	clean := writeFile(t, "clean.csv", "block,N,K,Mg\nA,2.0,1.8,0.4\n")
	r = run("petiole", clean)
	code(t, r, cli.OK)
	contains(t, r, "A      2  -  1.8", "Every block is within its ranges.")
	deficient := writeFile(t, "def.csv", "block,N,B\nA,0.9,70\n")
	r = run("petiole", deficient)
	contains(t, r, "0.9 --", "70 +")
}

func TestPetioleMistakes(t *testing.T) {
	bad := writeFile(t, "bad.csv", "block,Se\nA,1\n")
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"petiole", "--stage", "harvest", petioles}, cli.Usage, "--stage"},
		{[]string{"petiole"}, cli.Usage, "one file"},
		{[]string{"petiole", "missing.csv"}, cli.Failed, "missing.csv"},
		{[]string{"petiole", carrow}, cli.Failed, "no block column"},
		{[]string{"petiole", bad}, cli.Failed, `block A: no range for "Se"`},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
