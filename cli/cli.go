// Package cli is the spurline command line: each command reads its options and files,
// works, and writes to the output it is given, so tests can drive it as a user would.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"

	"github.com/craftbyte-dev/spurline/version"
)

// The exit codes every command uses.
const (
	OK       = 0
	Failed   = 1 // an input could not be read or a result could not be found
	Usage    = 2 // the command line could not be run
	Findings = 3 // the command ran and found something wanting
)

// errFindings is returned by a command that ran and found something to look at.
var errFindings = errors.New("findings")

type env struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

type command struct {
	summary string
	usage   string
	run     func(e env, args []string) error
}

var (
	commands = map[string]command{}
	// examples is a command line for each command, shown by help and run by the tests
	examples = map[string]string{}
)

func register(name string, c command) { commands[name] = c }

// Run runs one command line and returns its exit code.
func Run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	e := env{stdin: stdin, stdout: stdout, stderr: stderr}
	if len(argv) == 0 {
		fmt.Fprint(stderr, overview())
		return Usage
	}
	name, rest := argv[0], argv[1:]
	switch name {
	case "--version", "version":
		fmt.Fprintf(stdout, "spurline %s\n", version.Number)
		return OK
	case "help", "--help", "-h":
		return help(e, rest)
	}
	c, ok := commands[name]
	if !ok {
		fmt.Fprintf(stderr, "spurline: no command %q\n\n%s", name, overview())
		return Usage
	}
	err := c.run(e, rest)
	var ue usageError
	switch {
	case err == nil:
		return OK
	case errors.Is(err, errFindings):
		return Findings
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintf(stdout, "usage: %s\n", c.usage)
		return OK
	case errors.As(err, &ue):
		fmt.Fprintf(stderr, "spurline %s: %s\nusage: %s\n", name, err, c.usage)
		return Usage
	}
	fmt.Fprintf(stderr, "spurline %s: %s\n", name, err)
	return Failed
}

// Examples is each command's example line, shown by help, so tests can run every one.
func Examples() map[string]string {
	out := make(map[string]string, len(examples))
	for k, v := range examples {
		out[k] = v
	}
	return out
}

// Commands lists every command's name, in order.
func Commands() []string { return names() }

func names() []string {
	out := make([]string, 0, len(commands))
	for n := range commands {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func overview() string {
	var b strings.Builder
	b.WriteString("usage: spurline <command> [options] [files]\n\n")
	groupedOverview(&b)
	b.WriteString("spurline help <command> shows a command's options and an example.\n")
	return b.String()
}

func help(e env, rest []string) int {
	if len(rest) == 0 {
		fmt.Fprint(e.stdout, overview())
		return OK
	}
	if rest[0] == "--markdown" {
		fmt.Fprint(e.stdout, markdownTable())
		if len(rest) > 1 && rest[1] == "--long" {
			fmt.Fprint(e.stdout, markdownReference())
		}
		return OK
	}
	if rest[0] == "--all" || rest[0] == "all" {
		// every command's summary, usage and example in one page, group by group
		for _, g := range groups {
			fmt.Fprintf(e.stdout, "# %s\n\n", g.name)
			for _, n := range g.commands {
				c, ok := commands[n]
				if !ok {
					continue
				}
				fmt.Fprintf(e.stdout, "%s: %s\n  usage: %s\n", n, c.summary, c.usage)
				if ex, ok := examples[n]; ok {
					fmt.Fprintf(e.stdout, "  example: %s\n", ex)
				}
				fmt.Fprintln(e.stdout)
			}
		}
		return OK
	}
	c, ok := commands[rest[0]]
	if !ok {
		fmt.Fprintf(e.stderr, "spurline help: no command %q\n", rest[0])
		return Usage
	}
	fmt.Fprintf(e.stdout, "%s\n\nusage: %s\n", c.summary, c.usage)
	if ex, ok := examples[rest[0]]; ok {
		fmt.Fprintf(e.stdout, "example: %s\n", ex)
	}
	if topic, ok := seeAlso[rest[0]]; ok {
		fmt.Fprintf(e.stdout, "see: spurline explain %s\n", topic)
	}
	if opts := optionsOf(rest[0]); len(opts) > 0 {
		fmt.Fprintln(e.stdout, "\noptions:")
		for _, f := range opts {
			line := "  --" + f.Name
			if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "[]" {
				line += " " + f.DefValue
			}
			fmt.Fprintf(e.stdout, "%-24s %s\n", line, f.Usage)
		}
	}
	return OK
}

// markdownTable is the commands by group as a Markdown table, the one the README shows.
func markdownTable() string {
	var b strings.Builder
	b.WriteString("| group | commands |\n|---|---|\n")
	for _, g := range groups {
		var cells []string
		for _, n := range g.commands {
			if _, ok := commands[n]; ok {
				cells = append(cells, "`"+n+"`")
			}
		}
		fmt.Fprintf(&b, "| %s | %s |\n", g.name, strings.Join(cells, " "))
	}
	return b.String()
}

// markdownReference is every command's summary, usage, example and options in Markdown,
// group by group, for a manual.
func markdownReference() string {
	var b strings.Builder
	for _, g := range groups {
		fmt.Fprintf(&b, "\n## %s\n", g.name)
		for _, n := range g.commands {
			c, ok := commands[n]
			if !ok {
				continue
			}
			fmt.Fprintf(&b, "\n### %s\n\n%s.\n\n```\n%s\n```\n", n, strings.ToUpper(c.summary[:1])+c.summary[1:], c.usage)
			if ex, ok := examples[n]; ok {
				fmt.Fprintf(&b, "\nFor example:\n\n```\n%s\n```\n", ex)
			}
			if opts := optionsOf(n); len(opts) > 0 {
				b.WriteString("\n| option | default | meaning |\n|---|---|---|\n")
				for _, f := range opts {
					def := f.DefValue
					if def == "" || def == "false" {
						def = "-"
					}
					fmt.Fprintf(&b, "| `--%s` | %s | %s |\n", f.Name, strings.ReplaceAll(def, "|", "/"), strings.ReplaceAll(f.Usage, "|", "/"))
				}
			}
			if topic, ok := seeAlso[n]; ok {
				fmt.Fprintf(&b, "\nSee `spurline explain %s`.\n", topic)
			}
		}
	}
	return b.String()
}

// defined keeps the last flag set each command made, so help can list a command's
// options without each command listing them twice.
var defined = struct {
	sync.Mutex
	sets map[string]*flag.FlagSet
}{sets: map[string]*flag.FlagSet{}}

// flags makes a flag set whose errors come back as usage errors rather than printing.
func flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	defined.Lock()
	defined.sets[name] = fs
	defined.Unlock()
	return fs
}

// optionsOf runs a command for its help alone, which defines its options and stops, and
// returns them in order of name.
func optionsOf(name string) []*flag.Flag {
	c, ok := commands[name]
	if !ok {
		return nil
	}
	_ = c.run(env{stdin: strings.NewReader(""), stdout: io.Discard, stderr: io.Discard}, []string{"-h"})
	defined.Lock()
	fs := defined.sets[name]
	defined.Unlock()
	var out []*flag.Flag
	if fs != nil {
		fs.VisitAll(func(f *flag.Flag) { out = append(out, f) })
	}
	return out
}

// manyFiles reads options and returns the files named among them, in order. Options may
// come after the files too, as people type them.
func manyFiles(fs *flag.FlagSet, args []string) ([]string, error) {
	var files []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, usagef("%v", err)
		}
		args = fs.Args()
		if len(args) == 0 {
			return files, nil
		}
		files = append(files, args[0])
		args = args[1:]
	}
}

// noFiles reads options for a command that takes no file.
func noFiles(fs *flag.FlagSet, args []string) error {
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("the %s command takes no file, but was given %s", fs.Name(), strings.Join(files, " "))
	}
	return nil
}
