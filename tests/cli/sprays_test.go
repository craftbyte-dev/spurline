package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestSpraysOfABlock(t *testing.T) {
	r := run("sprays", "--block", "B2", "--on", "2024-09-20", record)
	code(t, r, cli.OK)
	contains(t, r, "B2 Long Pinot, Pinot noir", "12 Jun 2024  Myclobutanil      3      powdery   0.30 l/ha   9 days",
		"As of 20 September: last sprayed 10 September with Fenhexamid; enter from 10 September 12:00; pick from 20 September.")
	if strings.Contains(r.out, "Holding") {
		t.Fatal("nothing holds the pick by then")
	}
}

func TestSpraysHoldThePick(t *testing.T) {
	r := run("sprays", "--block", "s1", "--on", "2024-03-01", tarrawin)
	code(t, r, cli.OK)
	contains(t, r, "pick from 16 March", "Holding the pick: Trifloxystrobin until 16 Mar.")
	r = run("sprays", tarrawin)
	code(t, r, cli.OK)
	contains(t, r, "S1 Creek Shiraz", "G1 Old bush Grenache", "M1 New Mourvedre", "As of 28 December")
	r = run("sprays", "--block", "M1", "--on", "2023-09-01", tarrawin)
	contains(t, r, "No spray yet by 1 September 2023.")
	bare := writeFile(t, "bare.json", `{"name": "B", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP"}]}`)
	r = run("sprays", bare)
	contains(t, r, "no sprays recorded")
}

func TestSpraysMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"sprays", "--on", "x", record}, cli.Usage, "--on"},
		{[]string{"sprays", "--block", "B9", record}, cli.Failed, `no block "B9" in Carrow Hill`},
		{[]string{"sprays"}, cli.Usage, "name one vineyard record"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
