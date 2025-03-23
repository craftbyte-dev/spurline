package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
	"github.com/craftbyte-dev/spurline/version"
)

func TestNoArgumentsShowsTheCommands(t *testing.T) {
	r := run()
	if r.code != cli.Usage || !strings.Contains(r.err, "varieties") || !strings.Contains(r.err, "planting:") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestVersion(t *testing.T) {
	for _, a := range []string{"version", "--version"} {
		r := run(a)
		code(t, r, cli.OK)
		if r.out != "spurline "+version.Number+"\n" {
			t.Fatalf("got %q", r.out)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	r := run("taste")
	if r.code != cli.Usage || !strings.Contains(r.err, `no command "taste"`) {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestHelp(t *testing.T) {
	for _, h := range []string{"help", "--help", "-h"} {
		r := run(h)
		code(t, r, cli.OK)
		contains(t, r, "planting:", "varieties", "spurline help <command>")
	}
	r := run("help", "varieties")
	code(t, r, cli.OK)
	contains(t, r, "usage: spurline varieties", "example: spurline varieties", "--units", "--json",
		"--sort name", "options:")
	r = run("help", "nothing")
	if r.code != cli.Usage || !strings.Contains(r.err, `no command "nothing"`) {
		t.Fatalf("got %d", r.code)
	}
	r = run("varieties", "-h")
	code(t, r, cli.OK)
	contains(t, r, "usage: spurline varieties")
	r = run("help", "--all")
	code(t, r, cli.OK)
	contains(t, r, "# planting", "varieties: list the grape varieties", "  example: spurline varieties")
}

func TestCommandsAreListed(t *testing.T) {
	got := cli.Commands()
	if len(got) == 0 || got[0] > got[len(got)-1] {
		t.Fatalf("got %v", got)
	}
}

func TestEveryCommandHasHelp(t *testing.T) {
	for _, name := range cli.Commands() {
		r := run("help", name)
		if r.code != cli.OK || !strings.Contains(r.out, "usage: spurline "+name) {
			t.Fatalf("%s: got %d %q %q", name, r.code, r.out, r.err)
		}
		r = run(name, "--help")
		if r.code != cli.OK {
			t.Fatalf("%s --help: got %d", name, r.code)
		}
	}
}
