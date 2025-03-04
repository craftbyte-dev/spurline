package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestBillForAVSPBlock(t *testing.T) {
	r := run("bill", "--system", "VSP", "--rows", "2.5m", "--vines", "1m", "--length", "212m", "--width", "105m", "--spares", "4%")
	code(t, r, cli.OK)
	contains(t, r, "To plant 41 rows of 8159 vines on VSP:", "grafted vines    8486", "8159 planted and 4% spare",
		"end posts        82", "2.0 m above ground", "earth anchors    82", "trellis wire     67916 m", "wire coils       105",
		"of 650 m", "wire clips", "drip line        8446 m", "drippers         8159")
}

func TestBillOptionsAndUS(t *testing.T) {
	r := run("bill", "--system", "GDC", "--rows", "12ft", "--vines", "8ft", "--length", "800ft", "--width", "400ft",
		"--end", "brace", "--guards=false", "--emitters", "2", "--spares", "0.1", "--coil", "2000ft", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "brace rails", " ft", "2 for each vine", "of 610 m")
	if strings.Contains(r.out, "vine guards") {
		t.Fatal("guards were not asked for")
	}
}

func TestBillJSON(t *testing.T) {
	r := run("bill", "--json", "--system", "bush", "--rows", "3m", "--vines", "1.5m", "--length", "100m", "--width", "60m")
	code(t, r, cli.OK)
	var docs []map[string]any
	if err := json.Unmarshal([]byte(r.out), &docs); err != nil {
		t.Fatal(err)
	}
	if docs[0]["item"] != "grafted vines" || docs[1]["item"] != "stakes" {
		t.Fatalf("got %v", docs[:2])
	}
}

func TestBillMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"bill", "--rows", "2m", "--vines", "1m"}, cli.Usage, "--system"},
		{[]string{"bill", "--system", "espalier"}, cli.Usage, "--system"},
		{[]string{"bill", "--system", "VSP", "--spares", "lots"}, cli.Usage, "--spares"},
		{[]string{"bill", "--system", "VSP", "--coil", "0m"}, cli.Usage, "--coil"},
		{[]string{"bill", "--system", "VSP"}, cli.Usage, "--rows and --vines"},
		{[]string{"bill", "--system", "VSP", "--rows", "2m", "--vines", "1m", "--length", "100m", "--width", "50m", "--end", "x"}, cli.Failed, "no end assembly"},
		{[]string{"bill", "--system", "VSP", "--rows", "2m", "--vines", "1m", "--length", "100m", "--width", "50m", "--spares", "80%"}, cli.Failed, "allowances"},
		{[]string{"bill", "--system", "VSP", "--units", "x"}, cli.Usage, "--units"},
		{[]string{"bill", "--system", "VSP", "plan.json"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
