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

func TestReadmeTableIsTheHelpTable(t *testing.T) {
	r := run("help", "--markdown")
	code(t, r, cli.OK)
	if !strings.HasPrefix(r.out, "| group | commands |\n|---|---|\n| planting | `varieties`") {
		t.Fatalf("got %q", r.out)
	}
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ReplaceAll(string(b), "\r\n", "\n"), r.out) {
		t.Fatalf("the README's table is not the one help --markdown writes:\n%s", r.out)
	}
	for _, n := range cli.Commands() {
		if !strings.Contains(r.out, "`"+n+"`") {
			t.Fatalf("%s is not in the table", n)
		}
	}
}

func TestTheLongReferenceCoversEveryCommand(t *testing.T) {
	r := run("help", "--markdown", "--long")
	code(t, r, cli.OK)
	for _, n := range cli.Commands() {
		if !strings.Contains(r.out, "\n### "+n+"\n") {
			t.Fatalf("no section for %s", n)
		}
	}
	for _, want := range []string{"## planting", "Lay out a block's rows, vines and posts.", "| `--headland` | 6m | turning room",
		"For example:", "See `spurline explain layout`.", "| `--json` | - | write the layout as JSON |"} {
		if !strings.Contains(r.out, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	short := run("help", "--markdown", "--short")
	if strings.Contains(short.out, "###") {
		t.Fatal("only --long writes the reference")
	}
}
