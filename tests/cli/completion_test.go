package cli_test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestCompletionScripts(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		r := run("completion", shell)
		code(t, r, cli.OK)
		for _, n := range cli.Commands() {
			if !strings.Contains(r.out, n) {
				t.Fatalf("%s completion lacks %s", shell, n)
			}
		}
		for _, want := range []string{"Pinot", "budburst", "lilac", "ripeness", "latitude"} {
			if !strings.Contains(r.out, want) {
				t.Fatalf("%s completion lacks %s", shell, want)
			}
		}
	}
}

func TestBashCompletionParses(t *testing.T) {
	if runtime.GOOS == "windows" {
		// the bash on a Windows runner may be the Linux subsystem's, which cannot read the path
		t.Skip("bash on Windows may not see Windows paths")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash here")
	}
	r := run("completion", "bash")
	code(t, r, cli.OK)
	path := writeFile(t, "c.bash", r.out)
	out, err := exec.Command(bash, "-n", filepath.Clean(path)).CombinedOutput()
	if err != nil {
		t.Fatalf("bash -n: %v\n%s", err, out)
	}
}

func TestCompletionMistakes(t *testing.T) {
	for _, args := range [][]string{{"completion"}, {"completion", "tcsh"}, {"completion", "bash", "zsh"}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
