package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestMildewThroughTheSummer(t *testing.T) {
	r := run("mildew", "--shoots", "2024-05-05", "--from", "2024-05-01", "--to", "2024-08-31", carrow)
	code(t, r, cli.OK)
	contains(t, r, "1 May to 31 Aug 2024", "Powdery mildew, the Gubler Thomas index:", "14 May  9           60     high      7 days",
		"21 May  0           50     moderate  14 days", "At 31 August the risk is high: spray every 7 days.",
		"primary infections by the 10 10 24 rule from 5 May:", "2 Jun    10.8 mm  17.6 C  9 Jun", "27 Jul   36.5 mm  20.1 C  1 Aug")
}

func TestMildewOnlyOneAndDaily(t *testing.T) {
	r := run("mildew", "--only", "powdery", "--daily", "--from", "2024-05-10", "--to", "2024-05-16", carrow)
	code(t, r, cli.OK)
	contains(t, r, "10 May", "16 May")
	if strings.Contains(r.out, "Downy") {
		t.Fatal("powdery only")
	}
	r = run("mildew", "--only", "downy", "--from", "2024-09-01", "--to", "2024-09-30", carrow)
	code(t, r, cli.OK)
	if strings.Contains(r.out, "Powdery") {
		t.Fatal("downy only")
	}
	dry := writeFile(t, "dry.csv", "date,min,max,rain\n2024-06-01,14,26,0\n2024-06-02,14,26,0\n")
	r = run("mildew", dry)
	contains(t, r, "  none")
	late := writeFile(t, "late.csv", "date,min,max,rain\n2024-06-01,14,26,0\n2024-06-02,14,26,30\n")
	r = run("mildew", late)
	contains(t, r, "after the record ends")
}

func TestMildewMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"mildew", "--only", "botrytis", carrow}, cli.Usage, "--only"},
		{[]string{"mildew"}, cli.Usage, "name one weather file"},
		{[]string{"mildew", "--from", "x", carrow}, cli.Usage, "--from"},
		{[]string{"mildew", "--to", "x", carrow}, cli.Usage, "--to"},
		{[]string{"mildew", "--shoots", "x", carrow}, cli.Usage, "--shoots"},
		{[]string{"mildew", "--from", "2019-01-01", "--to", "2019-02-01", carrow}, cli.Failed, "has no days"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
