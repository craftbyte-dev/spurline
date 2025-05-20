package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/spurline/explain"
)

func init() {
	register("explain", command{
		summary: "explain the science behind a figure",
		usage:   "spurline explain [topic]",
		run:     explainCommand,
	})
	examples["explain"] = `spurline explain ripeness`
}

func explainCommand(e env, args []string) error {
	fs := flags("explain")
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		t := newTable(e.stdout, "topic", "about")
		for _, tp := range explain.All() {
			t.row(tp.Name, tp.Summary)
		}
		t.flush()
		return nil
	}
	tp, err := explain.Named(strings.Join(words, " "))
	if err != nil {
		return usagef("%v", err)
	}
	fmt.Fprintf(e.stdout, "%s: %s\n\n%s\n", tp.Name, tp.Summary, tp.Text)
	var used []string
	for _, n := range names() {
		if seeAlso[n] == tp.Name {
			used = append(used, n)
		}
	}
	if len(used) > 0 {
		fmt.Fprintf(e.stdout, "\nUsed by: %s.\n", strings.Join(used, ", "))
	}
	return nil
}
