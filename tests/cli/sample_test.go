package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestSampleSizesAndPicks(t *testing.T) {
	r := run("sample", "--cv", "25%", "--within", "10%", "--block", "41x199", "--seed", "2025")
	code(t, r, cli.OK)
	contains(t, r, "27 vines across 41 rows, clear of 3 at each end, seed 2025:", "row  vines", "1    104", "2    6")
	r = run("sample", "--cv", "25%", "--within", "5%")
	code(t, r, cli.OK)
	contains(t, r, "Count 99 vines for the estimate to come within 5% nineteen times in twenty.")
}

func TestSampleSheetFeedsTheEstimate(t *testing.T) {
	r := run("sample", "--count", "4", "--block", "3x20", "--sheet")
	code(t, r, cli.OK)
	contains(t, r, "# 4 vines picked with seed 1", "vine,bunches\n1-6,\n1-11,\n2-4,\n3-13,\n")
	filled := strings.NewReplacer("1-6,", "1-6,30", "1-11,", "1-11,28", "2-4,", "2-4,33", "3-13,", "3-13,31").Replace(r.out)
	path := writeFile(t, "sheet.csv", filled)
	r = run("estimate", "--vines", "60", "--bunch", "100g", path)
	code(t, r, cli.OK)
	contains(t, r, "From 4 vines, a mean of 30.5 bunches")
}

func TestSampleFromALayout(t *testing.T) {
	r := run("sample", "--count", "10", "--rows", "2.4m", "--vines", "1.2m", "--corners", "0,0 180,0 195,140 20,160", "--bearing", "10", "--skip-ends", "2")
	code(t, r, cli.OK)
	contains(t, r, "10 vines across 76 rows, clear of 2 at each end")
}

func TestSampleMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"sample", "--block", "4x10"}, cli.Usage, "give the --count"},
		{[]string{"sample", "--count", "3", "--cv", "20%"}, cli.Usage, "not both"},
		{[]string{"sample", "--cv", "x"}, cli.Usage, "--cv"},
		{[]string{"sample", "--cv", "20%", "--within", "x"}, cli.Usage, "--within"},
		{[]string{"sample", "--cv", "500%"}, cli.Failed, "coefficient"},
		{[]string{"sample", "--count", "3", "--block", "4x10", "--rows", "2m"}, cli.Usage, "not both"},
		{[]string{"sample", "--count", "3", "--block", "four"}, cli.Usage, "--block"},
		{[]string{"sample", "--count", "3", "--block", "0x10"}, cli.Usage, "--block"},
		{[]string{"sample", "--count", "3"}, cli.Usage, "--rows and --vines"},
		{[]string{"sample", "--count", "50", "--block", "2x10"}, cli.Failed, "cannot pick 50"},
		{[]string{"sample", "--count", "3", "--block", "2x10", "f.csv"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
