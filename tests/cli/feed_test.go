package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestFeedABlockFromTheRecord(t *testing.T) {
	r := run("feed", "--block", "B4", "--petioles", petioles, record)
	code(t, r, cli.OK)
	contains(t, r, "Fertiliser for block B4, from its 2024 crop:",
		"K         24.5 kg/ha  times 1.2  49.0 kg/ha  potassium sulfate 0-0-50        118.0 kg/ha  142 kg",
		"N         16.0 kg/ha  -          32.0 kg/ha  urea 46-0-0", "Split nitrogen")
}

func TestFeedACropInUSUnits(t *testing.T) {
	r := run("feed", "--crop", "4 tons/acre", "--area", "3 acres", "--prunings", "--units", "us", "--n-with", "calcium nitrate",
		"--k-with", "potassium chloride")
	code(t, r, cli.OK)
	contains(t, r, "a crop of 4.0 tons/acre", "lb/acre", "calcium nitrate 15.5-0-0", "potassium chloride 0-0-60", " lb")
	r = run("feed", "--crop", "8t/ha", "--petioles", petioles)
	code(t, r, cli.OK)
	contains(t, r, "a crop of 8.0 t/ha")
	if strings.Contains(r.out, "for the block") {
		t.Fatal("no area, no totals")
	}
}

func TestFeedMistakes(t *testing.T) {
	bare := writeFile(t, "bare.json", `{"name": "B", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP"}]}`)
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"feed"}, cli.Usage, "--crop to plan for"},
		{[]string{"feed", "--crop", "8t/ha", "--block", "B1", record}, cli.Usage, "not both"},
		{[]string{"feed", "--crop", "8t/ha", record}, cli.Usage, "takes no record"},
		{[]string{"feed", "--crop", "x"}, cli.Usage, "--crop"},
		{[]string{"feed", "--crop", "8t/ha", "--area", "x"}, cli.Usage, "--area"},
		{[]string{"feed", "--crop", "80t/ha"}, cli.Failed, "outside 0 to 40"},
		{[]string{"feed", "--block", "B9", record}, cli.Failed, "no block"},
		{[]string{"feed", "--block", "A", bare}, cli.Failed, "no crop recorded"},
		{[]string{"feed", "--block", "B1"}, cli.Usage, "name one vineyard record"},
		{[]string{"feed", "--block", "B1", "--petioles", "missing.csv", record}, cli.Failed, "missing.csv"},
		{[]string{"feed", "--block", "B1", "--petioles", carrow, record}, cli.Failed, "no block column"},
		{[]string{"feed", "--block", "B1", "--petioles", petioles, "--stage", "harvest", record}, cli.Failed, "bloom or veraison"},
		{[]string{"feed", "--crop", "8t/ha", "--n-with", "compost"}, cli.Usage, "--n-with"},
		{[]string{"feed", "--crop", "8t/ha", "--k-with", "urea"}, cli.Usage, "supplies no K"},
		{[]string{"feed", "--crop", "8t/ha", "--units", "x"}, cli.Usage, "--units"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	nob := writeFile(t, "nob.csv", "block,N\nZ9,2\n")
	r := run("feed", "--block", "B1", "--petioles", nob, record)
	if r.code != cli.Failed || !strings.Contains(r.err, "no results for block B1") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
