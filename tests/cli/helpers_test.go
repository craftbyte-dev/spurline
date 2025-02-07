package cli_test

import (
	"bytes"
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
