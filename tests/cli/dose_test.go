package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestDoseForASpringCanopy(t *testing.T) {
	r := run("dose", "--height", "0.6m", "--width", "0.35m", "--rows", "2.4m", "--label", "2.5 kg", "--area", "2.05ha", "--tank", "1500l")
	code(t, r, cli.OK)
	contains(t, r, "leaf wall         5000 m2 a hectare", "row volume        875 m3 a hectare", "of a full canopy  50%",
		"dose              1.25 kg a hectare, of the label's 2.50 kg", "water             88 L/ha",
		"The block of 2.05 ha takes 2.56 kg in 179 l of water.", "Each tank of 1500 l takes 21.43 kg and covers 17.14 ha.")
}

func TestDoseUSAndUnitless(t *testing.T) {
	r := run("dose", "--height", "4ft", "--width", "18in", "--rows", "8ft", "--label", "3/ha", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "sq ft an acre", "cu ft an acre", "gal/acre", "of the label's 3.00")
}

func TestDoseMistakes(t *testing.T) {
	base := []string{"dose", "--height", "1m", "--width", "0.4m", "--rows", "2.4m"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"dose"}, cli.Usage, "--height"},
		{[]string{"dose", "--height", "x"}, cli.Usage, "--height"},
		{with(), cli.Usage, "--label"},
		{with("--label", "lots"), cli.Usage, "--label"},
		{with("--label", "0 kg"), cli.Failed, "label dose"},
		{with("--label", "2kg", "--area", "x"), cli.Usage, "--area"},
		{with("--label", "2kg", "--tank", "x"), cli.Usage, "--tank"},
		{[]string{"dose", "--height", "1m", "--width", "3m", "--rows", "2m", "--label", "1kg"}, cli.Failed, "no alley"},
		{with("--units", "x"), cli.Usage, "--units"},
		{with("f"), cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
