package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestCrushABlocksPick(t *testing.T) {
	r := run("crush", "--block", "B1", "--keep", "free run,light press", record)
	code(t, r, cli.OK)
	contains(t, r, "From block B1's 2024 pick of 14.6 t Chardonnay, made white:", "free run     7300 l  yes",
		"hard press   876 l   no", "9490 l of juice kept, 8921 l of wine after 6% losses: 11894 bottles of 0.75 l, 991 cases.")
	r = run("crush", "--block", "B2", "--year", "2023", record)
	code(t, r, cli.OK)
	contains(t, r, "2023 pick of 18.8 t Pinot noir, made red:", "press")
}

func TestCrushTonnesAndCases(t *testing.T) {
	r := run("crush", "--tonnes", "5 short tons", "--style", "sparkling", "--bottle", "1.5l", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "made sparkling", "cuvee", "taille", " gal")
	r = run("crush", "--cases", "1000", "--style", "red")
	code(t, r, cli.OK)
	contains(t, r, "1000 cases of 0.75 l red wine take about 13.3 t of grapes")
}

func TestCrushMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"crush"}, cli.Usage, "give the --tonnes"},
		{[]string{"crush", "--bottle", "x", "--tonnes", "1t"}, cli.Usage, "--bottle"},
		{[]string{"crush", "--cases", "10", "--tonnes", "1t", "--style", "red"}, cli.Usage, "on their own"},
		{[]string{"crush", "--cases", "10", "--style", "orange"}, cli.Usage, "--style"},
		{[]string{"crush", "--tonnes", "1t", "--block", "B1", record}, cli.Usage, "not both"},
		{[]string{"crush", "--tonnes", "x"}, cli.Usage, "--tonnes"},
		{[]string{"crush", "--tonnes", "1t"}, cli.Usage, "--style of wine"},
		{[]string{"crush", "--tonnes", "1t", "--style", "orange"}, cli.Usage, "--style"},
		{[]string{"crush", "--tonnes", "1t", "--style", "red", "--keep", "cuvee"}, cli.Failed, "free run, press"},
		{[]string{"crush", "--block", "B9", record}, cli.Failed, "no block"},
		{[]string{"crush", "--block", "B1", "--year", "2019", record}, cli.Failed, "no pick recorded in 2019"},
		{[]string{"crush", "--block", "B1"}, cli.Usage, "name one vineyard record"},
		{[]string{"crush", "--tonnes", "1t", "--style", "red", "--units", "x"}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
