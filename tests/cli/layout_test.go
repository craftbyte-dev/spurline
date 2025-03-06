package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestLayoutOfARectangle(t *testing.T) {
	r := run("layout", "--rows", "2.5m", "--vines", "1m", "--length", "212m", "--width", "105m")
	code(t, r, cli.OK)
	contains(t, r, "2.50 m by 1.00 m", "41, each 200.0 m long", "8200 m", "vines              8159",
		"3980 vines a hectare", "end posts          82", "line posts         1599", "2.23 ha", "92% of the block")
}

func TestLayoutOfCornersOnABearing(t *testing.T) {
	r := run("layout", "--rows", "2.4m", "--vines", "1.2m", "--corners", "0,0 180,0 195,140 20,160", "--bearing", "10")
	code(t, r, cli.OK)
	contains(t, r, "76, 32.0 m to 149.4 m long", "vines              8418", "3425 vines a hectare", "2.68 ha")
}

func TestLayoutInUSUnitsWithEveryRow(t *testing.T) {
	r := run("layout", "--rows", "8ft", "--vines", "5ft", "--length", "600ft", "--width", "300ft", "--units", "us",
		"--headland", "20ft", "--margin", "8ft", "--end-gap", "4ft", "--post-every", "4", "--each")
	code(t, r, cli.OK)
	contains(t, r, "8.00 ft by 5.00 ft", "vines an acre", "acres", "row  length", "1    560.0 ft")
}

func TestLayoutJSON(t *testing.T) {
	r := run("layout", "--json", "--rows", "2m", "--vines", "1m", "--length", "100m", "--width", "20m",
		"--headland", "0m", "--margin", "0m", "--end-gap", "0m", "--post-every", "4")
	code(t, r, cli.OK)
	var doc struct {
		Rows  int
		Vines int
		Each  []map[string]float64
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Rows != 11 || doc.Vines != 11*101 || doc.Each[0]["line_posts"] != 24 {
		t.Fatalf("got %+v", doc)
	}
}

func TestLayoutMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"layout"}, cli.Usage, "--rows and --vines"},
		{[]string{"layout", "--rows", "x", "--vines", "1m"}, cli.Usage, "--rows"},
		{[]string{"layout", "--rows", "2m", "--vines", "1"}, cli.Usage, "--vines"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m"}, cli.Usage, "--length and --width or by --corners"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--length", "100m"}, cli.Usage, "both --length and --width"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--length", "100m", "--corners", "0,0 1,0 1,1"}, cli.Usage, "not both"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--corners", "0,0 1,1"}, cli.Usage, "--corners"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--length", "x", "--width", "1m"}, cli.Usage, "--length"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--length", "100m", "--width", "x"}, cli.Usage, "--width"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--headland", "x", "--length", "1m", "--width", "1m"}, cli.Usage, "--headland"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--margin", "x", "--length", "1m", "--width", "1m"}, cli.Usage, "--margin"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--end-gap", "x", "--length", "1m", "--width", "1m"}, cli.Usage, "--end-gap"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--length", "20m", "--width", "20m"}, cli.Failed, "leaves no row"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "--length", "200m", "--width", "20m", "--units", "x"}, cli.Usage, "--units"},
		{[]string{"layout", "--rows", "2m", "--vines", "1m", "block.json"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}

func TestLayoutDrawsThePlan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.svg")
	r := run("layout", "--rows", "2.4m", "--vines", "1.2m", "--corners", "0,0 180,0 195,140 20,160", "--bearing", "10", "--svg", path)
	code(t, r, cli.OK)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{"Block plan", "76 rows on a bearing of 10 degrees", "8418 vines, 3425 vines a hectare", "</svg>"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	r = run("layout", "--rows", "2m", "--vines", "1m", "--length", "100m", "--width", "50m", "--svg", filepath.Join(t.TempDir(), "x", "y.svg"))
	if r.code != cli.Failed {
		t.Fatalf("got %d", r.code)
	}
}
