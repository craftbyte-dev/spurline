package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

const carrow2023 = "../../examples/carrow-hill-2023.csv"

func TestCompareTwoSeasons(t *testing.T) {
	r := run("compare", "--latitude", "45.2", carrow2023, carrow)
	code(t, r, cli.OK)
	contains(t, r, "The 2024 season against the 2023, degree days by the average method",
		"degree days       1088  1213  +125", "rain              291   237   -54", "days above 35 C   0     0     0",
		"Winkler Ia in 2023, Ib in 2024.", "2024 ran 4 days ahead of 2023 to the middle of its heat.", "Jul    329   282")
}

func TestCompareTheOtherWayAndItself(t *testing.T) {
	r := run("compare", "--latitude", "45.2", "--method", "sine", carrow, carrow2023)
	code(t, r, cli.OK)
	contains(t, r, "The 2023 season against the 2024", "behind 2024")
	r = run("compare", "--latitude", "45.2", carrow, carrow)
	code(t, r, cli.OK)
	contains(t, r, "2024 kept pace with 2024.")
}

func TestCompareMistakes(t *testing.T) {
	winter := writeFile(t, "winter.csv", "date,min,max\n2024-01-10,-2,6\n2024-02-10,0,8\n")
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"compare", carrow, carrow2023}, cli.Usage, "--latitude"},
		{[]string{"compare", "--latitude", "45", "--method", "x", carrow, carrow2023}, cli.Usage, "--method"},
		{[]string{"compare", "--latitude", "45", carrow}, cli.Usage, "two weather files"},
		{[]string{"compare", "--latitude", "45", "missing.csv", carrow}, cli.Failed, "missing.csv"},
		{[]string{"compare", "--latitude", "45", carrow, "missing.csv"}, cli.Failed, "missing.csv"},
		{[]string{"compare", "--latitude", "45", winter, carrow}, cli.Failed, "the earlier season: the record has no days in the 2023 season"},
		{[]string{"compare", "--latitude", "45", carrow, winter}, cli.Failed, "the later season"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
