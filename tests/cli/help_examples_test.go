package cli_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

// copyExamples copies the examples folder into a fresh directory, so examples that write
// files leave the repository alone.
func copyExamples(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	dst := filepath.Join(dir, "examples")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("../../examples")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		in, err := os.Open(filepath.Join("../../examples", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out, err := os.Create(filepath.Join(dst, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(out, in); err != nil {
			t.Fatal(err)
		}
		in.Close()
		out.Close()
	}
	return dir
}

func TestEveryHelpExampleRuns(t *testing.T) {
	ex := cli.Examples()
	for _, n := range cli.Commands() {
		if _, ok := ex[n]; !ok {
			t.Fatalf("%s has no example", n)
		}
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(copyExamples(t)); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	for name, line := range ex {
		args := splitArgs(strings.TrimPrefix(line, "spurline "))
		if args[0] != name {
			t.Fatalf("the %s example runs %s", name, args[0])
		}
		r := run(args...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Fatalf("%s: exit %d\n%s", line, r.code, r.err)
		}
		if strings.TrimSpace(r.out) == "" {
			t.Fatalf("%s printed nothing", line)
		}
	}
}
