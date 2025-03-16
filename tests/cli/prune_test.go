package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestPruneOneVine(t *testing.T) {
	r := run("prune", "--wood", "0.62kg", "--canes", "21", "--crop", "4.1kg", "--vines", "1.2m")
	code(t, r, cli.OK)
	contains(t, r, "Ravaz index    6.6", "wood a metre   0.52 kg", "mean cane      30 g", "buds to leave  27",
		"vinifera formula, 20 + 20", "The vine is in balance.")
	r = run("prune", "--wood", "2lb", "--vines", "4ft", "--formula", "hybrid")
	code(t, r, cli.OK)
	contains(t, r, "buds to leave  30", "hybrid formula, 20 + 10")
	if strings.Contains(r.out, "Ravaz") {
		t.Fatal("no crop, no Ravaz index")
	}
}

func TestPruneFindsImbalance(t *testing.T) {
	r := run("prune", "--wood", "0.3kg", "--crop", "4.8kg", "--vines", "1.2m")
	code(t, r, cli.Findings)
	contains(t, r, "! a Ravaz index of 16.0: overcropped", "! 0.25 kg of wood a metre: weak")
}

func TestPruneASampleFile(t *testing.T) {
	r := run("prune", "--vines", "1.2m", "../../examples/carrow-pruning.csv")
	code(t, r, cli.OK)
	contains(t, r, "12-30  0.38 kg  4.2 kg  11.1   17    overcropped for its growth", "20-10  0.82 kg  4.0 kg  4.9    36    vegetative",
		"The mean of 12 vines: 0.61 kg of wood, Ravaz 6.8, 27 buds to leave; 2 vines out of balance.")
	weak := writeFile(t, "weak.csv", "vine,wood\n1,0.2\n2,0.25\n")
	r = run("prune", "--vines", "1.2m", weak)
	code(t, r, cli.Findings)
	contains(t, r, "  1     0.20 kg  0.0 kg  -", "weak; check water", "2 vines out of balance")
	one := writeFile(t, "one.csv", "wood,crop\n0.6,9\n0.6,4\n")
	r = run("prune", "--vines", "1.2m", one)
	contains(t, r, "1 vine out of balance")
}

func TestPruneBudsForATarget(t *testing.T) {
	r := run("prune", "--target", "3.6kg", "--bunch", "120g", "--per-shoot", "1.5", "--burst", "90%")
	code(t, r, cli.OK)
	contains(t, r, "For 3.6 kg a vine from 120 g bunches, 1.5 to a shoot", "shoots wanted   20", "buds to leave   23, with 90% bursting")
	r = run("prune", "--target", "3kg", "--variety", "Pinot noir")
	code(t, r, cli.OK)
	contains(t, r, "95 g bunches", "buds to leave   24")
}

func TestPruneMistakes(t *testing.T) {
	badCol := writeFile(t, "bad.csv", "vine,weight\n1,0.5\n")
	badNum := writeFile(t, "num.csv", "vine,wood,canes\n1,x,3\n")
	badCanes := writeFile(t, "canes.csv", "vine,wood,canes\n1,0.5,x\n")
	badCrop := writeFile(t, "crop.csv", "vine,wood,crop\n1,0.5,x\n")
	noWood := writeFile(t, "nowood.csv", "vine,wood\n1,\n")
	empty := writeFile(t, "empty.csv", "vine,wood\n")
	blank := writeFile(t, "blank.csv", "")
	silly := writeFile(t, "silly.csv", "vine,wood\n1,50\n")
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"prune", "--wood", "1kg"}, cli.Usage, "--vines"},
		{[]string{"prune", "--vines", "1m"}, cli.Usage, "--wood, or a sample file"},
		{[]string{"prune", "--vines", "x", "--wood", "1kg"}, cli.Usage, "--vines"},
		{[]string{"prune", "--vines", "1m", "--wood", "x"}, cli.Usage, "--wood"},
		{[]string{"prune", "--vines", "1m", "--wood", "1kg", "--crop", "x"}, cli.Usage, "--crop"},
		{[]string{"prune", "--vines", "1m", "--formula", "guyot", "--wood", "1kg"}, cli.Usage, "--formula"},
		{[]string{"prune", "--vines", "1m", "a.csv", "b.csv"}, cli.Usage, "one sample file"},
		{[]string{"prune", "--vines", "1m", "--wood", "1kg", "a.csv"}, cli.Usage, "not both"},
		{[]string{"prune", "--vines", "1m", "missing.csv"}, cli.Failed, "missing.csv"},
		{[]string{"prune", "--vines", "1m", badCol}, cli.Failed, "no wood column"},
		{[]string{"prune", "--vines", "1m", badNum}, cli.Failed, "not a number"},
		{[]string{"prune", "--vines", "1m", badCanes}, cli.Failed, "canes"},
		{[]string{"prune", "--vines", "1m", badCrop}, cli.Failed, "crop"},
		{[]string{"prune", "--vines", "1m", noWood}, cli.Failed, "no wood weight"},
		{[]string{"prune", "--vines", "1m", empty}, cli.Failed, "no vines"},
		{[]string{"prune", "--vines", "1m", blank}, cli.Failed, "no header"},
		{[]string{"prune", "--vines", "1m", silly}, cli.Failed, "vine 1"},
		{[]string{"prune", "--vines", "1m", "--wood", "30kg"}, cli.Failed, "pruning weight"},
		{[]string{"prune", "--target", "3kg", "--wood", "1kg"}, cli.Usage, "on its own"},
		{[]string{"prune", "--target", "x", "--bunch", "1g"}, cli.Usage, "--target"},
		{[]string{"prune", "--target", "3kg"}, cli.Usage, "--bunch weight or a --variety to take"},
		{[]string{"prune", "--target", "3kg", "--bunch", "100g", "--variety", "Syrah"}, cli.Usage, "not both"},
		{[]string{"prune", "--target", "3kg", "--bunch", "x"}, cli.Usage, "--bunch"},
		{[]string{"prune", "--target", "3kg", "--variety", "Concord"}, cli.Usage, "--variety"},
		{[]string{"prune", "--target", "3kg", "--bunch", "100g", "--burst", "x"}, cli.Usage, "--burst"},
		{[]string{"prune", "--target", "3kg", "--bunch", "100g", "--per-shoot", "9"}, cli.Failed, "bunches a shoot"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
