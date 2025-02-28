package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestTrellisListsSystems(t *testing.T) {
	r := run("trellis")
	code(t, r, cli.OK)
	contains(t, r, "system", "VSP", "GDC", "3.3 m", "Scott Henry")
}

func TestTrellisWorksOutAVSP(t *testing.T) {
	r := run("trellis", "--system", "VSP", "--crop", "2.4kg", "--vines", "1.2m", "--span", "6m", "--soil", "loam")
	code(t, r, cli.OK)
	contains(t, r, "VSP on 2.50 mm high tensile galvanised steel wire, line posts 6.0 m apart, strung to 1100 N at 15 C",
		"fruiting         0.85 m  2.30 kg/m  1462 N   71 mm  1662 N       3.5", "top x2",
		"On a 38 C day a bare wire slackens to 840 N", "wires pull     11382 N", "tie            12049 N",
		"200 mm disc holds it in loam ground")
}

func TestTrellisFindsAnOverloadedWire(t *testing.T) {
	r := run("trellis", "--system", "Cordon", "--crop", "9kg", "--vines", "1m", "--wire", "2mm", "--material", "mild",
		"--tension", "500N", "--end", "strut")
	code(t, r, cli.Findings)
	contains(t, r, " !", "keep each wire's breaking load 2.5 times", "End assembly, strut:", "strut")
}

func TestTrellisFindsNoAnchorHolds(t *testing.T) {
	r := run("trellis", "--system", "Lyre", "--crop", "4kg", "--soil", "sand", "--reach", "1m")
	code(t, r, cli.Findings)
	contains(t, r, "no single anchor holds it in sand ground")
}

func TestTrellisBraceAndUSUnits(t *testing.T) {
	r := run("trellis", "--system", "high wire", "--end", "brace", "--tie-height", "1.5m", "--reach", "2.5m", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "brace wire", "lbf", "lb/ft", " in ", " F ")
	r = run("trellis", "--system", "bush")
	code(t, r, cli.OK)
	contains(t, r, "Bush vines stand free and take no wires")
}

func TestTrellisMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"trellis", "--system", "espalier"}, cli.Usage, "--system"},
		{[]string{"trellis", "--system", "VSP", "--material", "copper"}, cli.Usage, "--material"},
		{[]string{"trellis", "--system", "VSP", "--wire", "x"}, cli.Usage, "--wire"},
		{[]string{"trellis", "--system", "VSP", "--span", "x"}, cli.Usage, "--span"},
		{[]string{"trellis", "--system", "VSP", "--tension", "x"}, cli.Usage, "--tension"},
		{[]string{"trellis", "--system", "VSP", "--strung", "x"}, cli.Usage, "--strung"},
		{[]string{"trellis", "--system", "VSP", "--crop", "x"}, cli.Usage, "--crop"},
		{[]string{"trellis", "--system", "VSP", "--vines", "x"}, cli.Usage, "--vines"},
		{[]string{"trellis", "--system", "VSP", "--vines", "0m"}, cli.Usage, "--vines must be"},
		{[]string{"trellis", "--system", "VSP", "--canopy", "x"}, cli.Usage, "--canopy"},
		{[]string{"trellis", "--system", "VSP", "--cold", "x"}, cli.Usage, "--cold"},
		{[]string{"trellis", "--system", "VSP", "--hot", "x"}, cli.Usage, "--hot"},
		{[]string{"trellis", "--system", "VSP", "--tie-height", "x"}, cli.Usage, "--tie-height"},
		{[]string{"trellis", "--system", "VSP", "--reach", "x"}, cli.Usage, "--reach"},
		{[]string{"trellis", "--system", "VSP", "--reach", "9m"}, cli.Usage, "outside what is built"},
		{[]string{"trellis", "--system", "VSP", "--end", "deadman"}, cli.Usage, "no assembly"},
		{[]string{"trellis", "--system", "VSP", "--soil", "peat"}, cli.Usage, "--soil"},
		{[]string{"trellis", "--system", "VSP", "--span", "20m"}, cli.Failed, "2 to 12 m"},
		{[]string{"trellis", "--units", "x"}, cli.Usage, "--units"},
		{[]string{"trellis", "rows.csv"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
