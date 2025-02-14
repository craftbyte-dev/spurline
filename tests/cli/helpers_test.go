package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

type result struct {
	code     int
	out, err string
}

func run(args ...string) result {
	return runWith("", args...)
}

func runWith(stdin string, args ...string) result {
	var out, errb bytes.Buffer
	code := cli.Run(args, strings.NewReader(stdin), &out, &errb)
	return result{code: code, out: out.String(), err: errb.String()}
}

// writeFile writes a file into a fresh directory and returns its path.
func writeFile(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func contains(t *testing.T, r result, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(r.out, w) {
			t.Fatalf("output lacks %q:\n%s\nstderr: %s", w, r.out, r.err)
		}
	}
}

func code(t *testing.T, r result, want int) {
	t.Helper()
	if r.code != want {
		t.Fatalf("exit %d, want %d\nstdout: %s\nstderr: %s", r.code, want, r.out, r.err)
	}
}

// two writes a day of the month with two digits.
func two(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// ftoa writes a number for a test file.
func ftoa(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
