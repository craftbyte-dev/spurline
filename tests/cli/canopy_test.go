package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

var balanced = []string{"canopy", "--shoots", "18", "--leaves", "14", "--vein", "9cm", "--laterals", "30%",
	"--height", "1.1m", "--width", "0.45m", "--gaps", "25%", "--crop", "3.2kg", "--rows", "2.4m", "--vines", "1.2m"}

func TestCanopyInBalance(t *testing.T) {
	r := run(balanced...)
	code(t, r, cli.OK)
	contains(t, r, "leaf area         4.2 m2 a vine", "leaf to fruit     1.32 m2 a kg", "11042 m2 a hectare",
		"shoots            15.0 a metre", "height to alley   0.56", "The canopy is in balance with its crop.")
}

func TestCanopyFindsOvercropping(t *testing.T) {
	args := append([]string{}, balanced...)
	args[len(args)-5] = "9kg"
	r := run(args...)
	code(t, r, cli.Findings)
	contains(t, r, "! overcropped")
}

func TestCanopyLeafAreaAndUS(t *testing.T) {
	r := run("canopy", "--shoots", "24", "--leaves", "15", "--leaf", "150cm2", "--height", "4ft", "--width", "18in",
		"--crop", "8lb", "--rows", "8ft", "--vines", "5ft", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "sq ft an acre", "a foot")
}

func TestCanopyJSON(t *testing.T) {
	r := run(append([]string{"canopy", "--json"}, balanced[1:]...)...)
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["shoots_per_m"].(float64) != 15 || len(doc["findings"].([]any)) != 0 {
		t.Fatalf("got %v", doc)
	}
}

func TestCanopyMistakes(t *testing.T) {
	base := []string{"canopy", "--shoots", "18", "--leaves", "14", "--leaf", "130cm2", "--height", "1.1m", "--width", "0.45m",
		"--crop", "3kg", "--rows", "2.4m", "--vines", "1.2m"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"canopy", "--shoots", "18"}, cli.Usage, "--leaf area or its --vein"},
		{with("--vein", "9cm"), cli.Usage, "not both"},
		{[]string{"canopy", "--leaf", "x"}, cli.Usage, "--leaf"},
		{[]string{"canopy", "--vein", "x"}, cli.Usage, "--vein"},
		{with("--laterals", "x"), cli.Usage, "--laterals"},
		{with("--gaps", "x"), cli.Usage, "--gaps"},
		{[]string{"canopy", "--leaf", "130cm2"}, cli.Usage, "give the --height"},
		{with("--height", "x"), cli.Usage, "--height"},
		{[]string{"canopy", "--leaf", "130cm2", "--height", "1m", "--width", "1m", "--rows", "2m", "--vines", "1m"}, cli.Usage, "--crop"},
		{with("--crop", "x"), cli.Usage, "--crop"},
		{with("--shoots", "0"), cli.Failed, "shoots"},
		{with("--units", "x"), cli.Usage, "--units"},
		{with("vines.csv"), cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}

func TestQuadrat(t *testing.T) {
	r := run("quadrat", "--insertions", "G L LL CL G LC L LL G LCL LL L")
	code(t, r, cli.OK)
	contains(t, r, "12 insertions", "gaps               25%", "leaf layer number  1.08", "under 40%, of 3", "A well exposed canopy.")
	dense := writeFile(t, "dense.txt", "# panel 3, east side\nLLLL LLCLL LLL LCCL\nLLLLL LLCL LLL LLLL LCLL LLL # end\n")
	r = run("quadrat", dense)
	code(t, r, cli.Findings)
	contains(t, r, "! 0% gaps", "! a leaf layer number of 3.4")
	r = runWith("G L LL CL G LC L LL G LCL", "quadrat", "--json", "-")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["insertions"].(float64) != 10 || doc["gaps"].(float64) != 0.3 {
		t.Fatalf("got %v", doc)
	}
	r = run("quadrat", "--json", dense)
	code(t, r, cli.Findings)
}

func TestQuadratMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"quadrat"}, cli.Usage, "standard input"},
		{[]string{"quadrat", "--insertions", "L", "f.txt"}, cli.Usage, "not both"},
		{[]string{"quadrat", "a.txt", "b.txt"}, cli.Usage, "one file"},
		{[]string{"quadrat", "missing.txt"}, cli.Failed, "missing.txt"},
		{[]string{"quadrat", "--insertions", "LXL"}, cli.Failed, "contacts are"},
		{[]string{"quadrat", "--insertions", "L L"}, cli.Failed, "too few"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
