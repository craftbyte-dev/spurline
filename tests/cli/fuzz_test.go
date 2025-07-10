package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

// FuzzRun takes the help examples, which are known to run, and changes one word of one of
// them, or drops it, or adds one. Whatever comes of it, a command must answer with one of
// its four exit codes and never panic. It works on a copy of the examples, since many of
// them write files.
func FuzzRun(f *testing.F) {
	ex := cli.Examples()
	var names []string
	for n := range ex {
		names = append(names, n)
	}
	sort.Strings(names)
	lines := make([][]string, len(names))
	for i, n := range names {
		lines[i] = splitArgs(strings.TrimPrefix(ex[n], "spurline "))
	}
	for i := range lines {
		f.Add(uint8(i), uint8(1), "x", uint8(0))
		f.Add(uint8(i), uint8(2), "-1", uint8(1))
		f.Add(uint8(i), uint8(3), "", uint8(2))
	}
	// the fuzzer's workers find their corpus by a path from the working directory, so the
	// examples' paths and the files they write are pointed into the copy instead
	dir := copyExamples(f)
	for _, l := range lines {
		for j := 1; j < len(l); j++ {
			switch {
			case strings.HasPrefix(l[j], "examples/"):
				l[j] = filepath.Join(dir, l[j])
			case l[j-1] == "--out" || l[j-1] == "--svg":
				l[j] = filepath.Join(dir, l[j])
			}
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, which, at uint8, word string, how uint8) {
		// a changed word can name a file to write anywhere, so each run works in the copy
		// and comes back before the fuzzer next looks at the working directory
		if err := os.Chdir(dir); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chdir(wd) }()
		args := append([]string(nil), lines[int(which)%len(lines)]...)
		i := 1 + int(at)%max(1, len(args)-1)
		if i >= len(args) {
			i = len(args) - 1
		}
		switch how % 3 {
		case 0:
			args[i] = word
		case 1:
			args = append(args[:i], args[i+1:]...)
		default:
			args = append(args[:i], append([]string{word}, args[i:]...)...)
		}
		var out, errb bytes.Buffer
		code := cli.Run(args, strings.NewReader(""), &out, &errb)
		if code < 0 || code > 3 {
			t.Fatalf("%v: exit %d", args, code)
		}
	})
}
