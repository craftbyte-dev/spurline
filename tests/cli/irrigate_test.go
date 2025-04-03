package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

var irrigateBase = []string{"irrigate", "--latitude", "45.2", "--rows", "2.4m", "--vines", "1.2m", "--height", "1.1m", "--width", "0.45m"}

func irr(extra ...string) []string { return append(append([]string{}, irrigateBase...), extra...) }

func TestIrrigateAWeekInJuly(t *testing.T) {
	r := run(irr("--from", "2024-07-15", "--to", "2024-07-21", "--deficit", "70%", carrow)...)
	code(t, r, cli.OK)
	contains(t, r, "15 Jul to 21 Jul 2024, giving 70% of the vines' use", "15 Jul  4.8 mm  0.32  1.5 mm     0.0 mm  1.1 mm   3.1 l   1.7 h",
		"Over 7 days the vines used 10.8 mm", "Give 7.6 mm: 21.8 l a vine, 12.1 hours of drip.", "by Penman-Monteith")
}

func TestIrrigateRainCoversIt(t *testing.T) {
	wet := writeFile(t, "wet.csv", "date,min,max,rain\n2024-07-01,12,24,30\n2024-07-02,12,24,0\n")
	r := run(irr("--drippers", "2", "--flow", "1.6l/h", "--efficiency", "95%", wet)...)
	code(t, r, cli.OK)
	contains(t, r, "Over 2 days", "The rain covered it: no irrigation is needed.")
	r = run(irr("--units", "us", "--elevation", "300ft", "--bearing", "90", "--to", "2024-10-31", carrow)...)
	code(t, r, cli.OK)
	contains(t, r, "25 Oct to 31 Oct 2024", " in ", " gal")
}

func TestIrrigateMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"irrigate", carrow}, cli.Usage, "--latitude"},
		{[]string{"irrigate", "--latitude", "45", carrow}, cli.Usage, "give the --rows"},
		{irr("--height", "x", carrow), cli.Usage, "--height"},
		{irr("--elevation", "x", carrow), cli.Usage, "--elevation"},
		{irr("--deficit", "x", carrow), cli.Usage, "--deficit"},
		{irr("--flow", "x", carrow), cli.Usage, "--flow"},
		{irr("--efficiency", "x", carrow), cli.Usage, "--efficiency"},
		{irr("--to", "x", carrow), cli.Usage, "--to"},
		{irr("--from", "x", carrow), cli.Usage, "--from"},
		{irr("--from", "2019-01-01", "--to", "2019-01-07", carrow), cli.Failed, "has no days"},
		{irr("--deficit", "300%", carrow), cli.Failed, "giving 3"},
		{irr(), cli.Usage, "name one weather file"},
		{irr("--units", "x", carrow), cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
