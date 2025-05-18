package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestNewWritesARecordThatLintsClean(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.json")
	r := run("new", "--name", "Kestrel Bank", "--latitude", "44.8", "--blocks", "3", "--variety", "Riesling", "--area", "1.5ha",
		"--rows", "2.5m", "--vines", "1.2m", "--out", path)
	code(t, r, cli.OK)
	contains(t, r, "Wrote Kestrel Bank with 3 blocks to")
	r = run("lint", path)
	code(t, r, cli.OK)
	contains(t, r, "clean")
	r = run("info", path)
	contains(t, r, "blocks        3", "planted       4.50 ha", "13500, 3000 vines a hectare", "Riesling")
}

func TestNewToTheScreen(t *testing.T) {
	r := run("new", "--name", "Tiny", "--latitude", "-33", "--variety", "shiraz", "--rootstock", "ramsey", "--trellis", "bush",
		"--area", "0.5acres", "--rows", "10ft", "--vines", "6ft", "--planted", "2001")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	b := doc["blocks"].([]any)[0].(map[string]any)
	if b["variety"] != "Syrah" || b["rootstock"] != "Ramsey" || b["trellis"] != "Bush" || b["planted"].(float64) != 2001 {
		t.Fatalf("got %v", b)
	}
}

func TestSchema(t *testing.T) {
	r := run("schema")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["title"] != "spurline vineyard record" {
		t.Fatalf("got %v", doc["title"])
	}
	// every field the reader knows is in the schema
	props := doc["properties"].(map[string]any)
	block := props["blocks"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
	for _, f := range []string{"id", "variety", "clone", "rootstock", "planted", "corners", "sprays", "harvests", "estimates", "bearing"} {
		if _, ok := block[f]; !ok {
			t.Fatalf("no %s in the block schema", f)
		}
	}
	path := filepath.Join(t.TempDir(), "s.json")
	r = run("schema", "--out", path)
	code(t, r, cli.OK)
	if b, err := os.ReadFile(path); err != nil || !strings.HasSuffix(string(b), "}\n") {
		t.Fatalf("got %v", err)
	}
}

func TestNewAndSchemaMistakes(t *testing.T) {
	base := []string{"new", "--name", "N", "--latitude", "44", "--variety", "Riesling", "--area", "1ha", "--rows", "2.5m", "--vines", "1m"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"new", "--latitude", "44"}, cli.Usage, "--name and --latitude"},
		{with("--blocks", "0"), cli.Usage, "--blocks"},
		{with("--variety", "Concord"), cli.Usage, "--variety"},
		{with("--rootstock", "AXR1"), cli.Usage, "--rootstock"},
		{with("--trellis", "espalier"), cli.Usage, "--trellis"},
		{[]string{"new", "--name", "N", "--latitude", "44", "--variety", "Riesling"}, cli.Usage, "give the --area"},
		{with("--area", "x"), cli.Usage, "--area"},
		{with("--planted", "1700"), cli.Failed, "planted in 1700"},
		{with("--out", filepath.Join(t.TempDir(), "x", "n.json")), cli.Failed, "could not write"},
		{with("f.json"), cli.Usage, "takes no file"},
		{[]string{"schema", "--out", filepath.Join(t.TempDir(), "x", "s.json")}, cli.Failed, "could not write"},
		{[]string{"schema", "f"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
