package cli

import (
	"fmt"

	"github.com/craftbyte-dev/spurline/lint"
)

func init() {
	register("lint", command{
		summary: "look over vineyard records for what a grower would question",
		usage:   "spurline lint [--strict] [--rules] <vineyard.json>...",
		run:     lintCommand,
	})
	examples["lint"] = `spurline lint examples/carrow-hill.json examples/tarrawin.json`
}

func lintCommand(e env, args []string) error {
	fs := flags("lint")
	strict := fs.Bool("strict", false, "count notes as findings too")
	rules := fs.Bool("rules", false, "list the rules and stop")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *rules {
		t := newTable(e.stdout, "rule", "looks for")
		for _, r := range lint.Rules {
			t.row(r.Name, r.About)
		}
		t.flush()
		return nil
	}
	if len(files) == 0 {
		return usagef("name the vineyard records to look over")
	}
	found := false
	for _, path := range files {
		v, _, err := readVineyard([]string{path})
		if err != nil {
			return err
		}
		fs := lint.Run(v)
		if len(fs) == 0 {
			fmt.Fprintf(e.stdout, "%s: clean\n", path)
			continue
		}
		counts := map[lint.Severity]int{}
		for _, f := range fs {
			fmt.Fprintf(e.stdout, "%s: %s\n", path, f)
			counts[f.Severity]++
		}
		fmt.Fprintf(e.stdout, "%s: %s, %s, %s\n", path, plural(counts[lint.Error], "error"), plural(counts[lint.Warning], "warning"),
			plural(counts[lint.Note], "note"))
		if w := lint.Worst(fs); w >= lint.Warning || *strict {
			found = true
		}
	}
	if found {
		return errFindings
	}
	return nil
}
