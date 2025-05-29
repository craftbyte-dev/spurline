package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

// sample is one command shown in the README with the output it shows.
type sample struct {
	args []string
	want string
}

// readmeSamples finds each command line in the README's code blocks, marked with a dollar
// sign, and the lines that follow it up to the end of the block.
func readmeSamples(t *testing.T) []sample {
	t.Helper()
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	var out []sample
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		cmd, ok := strings.CutPrefix(lines[i], "$ spurline ")
		if !ok {
			continue
		}
		var want []string
		j := i + 1
		for ; j < len(lines) && lines[j] != "```"; j++ {
			want = append(want, lines[j])
		}
		out = append(out, sample{args: splitArgs(cmd), want: strings.Join(want, "\n") + "\n"})
		i = j
	}
	return out
}

// splitArgs splits a command line at spaces, keeping double quoted words whole.
func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	quoted := false
	for _, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case r == ' ' && !quoted:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func TestReadmeSamplesPrintWhatTheyShow(t *testing.T) {
	samples := readmeSamples(t)
	if len(samples) < 3 {
		t.Fatalf("only %d samples", len(samples))
	}
	wd, _ := os.Getwd()
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	for _, s := range samples {
		r := run(s.args...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Fatalf("%v: exit %d %q", s.args, r.code, r.err)
		}
		if r.out != s.want {
			t.Fatalf("%v printed\n%s\nbut the README shows\n%s", s.args, r.out, s.want)
		}
	}
}

func TestReadmeNamesEveryCommand(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range cli.Commands() {
		if !strings.Contains(string(b), "`"+n+"`") {
			t.Fatalf("the README does not name %s", n)
		}
	}
}

func TestSplitArgs(t *testing.T) {
	got := splitArgs(`stages --variety "Pinot noir,Chardonnay"  --latitude 45`)
	if strings.Join(got, "|") != "stages|--variety|Pinot noir,Chardonnay|--latitude|45" {
		t.Fatalf("got %q", got)
	}
}
