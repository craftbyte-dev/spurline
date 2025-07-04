package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

// recordCopy copies a record into a fresh directory to be written over.
func recordCopy(t *testing.T, from string) string {
	t.Helper()
	b, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	return writeFile(t, filepath.Base(from), string(b))
}

func TestRecordASpray(t *testing.T) {
	path := recordCopy(t, record)
	r := run("record", "spray", "--block", "b2", "--date", "2024-10-03", "--product", "sulfur", "--rate", "4", "--water", "300",
		"--note", "ahead of rain", path)
	code(t, r, cli.OK)
	contains(t, r, "Recorded sulfur at 4 on block b2 on 3 October 2024.", "Saved "+path)
	r = run("history", "--block", "B2", "--only", "spray", "--from", "2024-10-01", path)
	contains(t, r, "3 Oct 2024  spray  Sulfur at 4 kg/ha against powdery; ahead of rain")
	// a spray inside a product's interval before a pick is saved, and lint says so
	r = run("record", "spray", "--block", "B2", "--date", "2024-10-01", "--product", "Boscalid", "--rate", "1.2", path)
	code(t, r, cli.OK)
	contains(t, r, "! B2: error: picked on 2024-10-04, 3 days after Boscalid on 2024-10-01, inside its 14 day interval")
}

func TestRecordToAnotherFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.json")
	r := run("record", "spray", "--block", "S1", "--date", "2024-01-30", "--product", "Sulfur", "--rate", "3", "--out", out, tarrawin)
	code(t, r, cli.OK)
	b, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(b), `"2024-01-30"`) {
		t.Fatalf("got %v", err)
	}
	r = run("lint", out)
	code(t, r, cli.Findings)
}

func TestRecordMistakes(t *testing.T) {
	path := recordCopy(t, record)
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"record"}, cli.Usage, "say what to record"},
		{[]string{"record", "--block", "B1", path}, cli.Usage, "say what to record"},
		{[]string{"record", "spray", path}, cli.Usage, "--block and the --date"},
		{[]string{"record", "spray", "--block", "B1", "--date", "x", path}, cli.Usage, "--date"},
		{[]string{"record", "spray", "--block", "B1", "--date", "2024-06-01"}, cli.Usage, "name one vineyard record"},
		{[]string{"record", "spray", "--block", "B1", "--date", "2024-06-01", path}, cli.Usage, "--product and a --rate"},
		{[]string{"record", "spray", "--block", "B9", "--date", "2024-06-01", "--product", "Sulfur", "--rate", "4", path}, cli.Failed, "no block"},
		{[]string{"record", "spray", "--block", "B1", "--date", "2024-06-01", "--product", "DDT", "--rate", "4", path}, cli.Failed, "not among"},
		{[]string{"record", "pruning", "--block", "B1", "--date", "2024-06-01", path}, cli.Usage, "cannot record"},
		{[]string{"record", "spray", "--block", "B1", "--date", "2024-06-01", "--product", "Sulfur", "--rate", "4",
			"--out", filepath.Join(t.TempDir(), "x", "y.json"), path}, cli.Failed, "could not write"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
