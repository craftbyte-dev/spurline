package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/spurline/vineyard"
)

func init() {
	register("history", command{
		summary: "list everything the record holds of a block, in date order",
		usage:   "spurline history --block id [--only kind] [--from date] [--until date] <vineyard.json>",
		run:     historyCommand,
	})
	examples["history"] = `spurline history --block B2 --from 2024-01-01 examples/carrow-hill.json`
}

func historyCommand(e env, args []string) error {
	fs := flags("history")
	id := fs.String("block", "", "the block")
	only := fs.String("only", "", "only events of one kind: planted, spray, estimate or harvest")
	from := fs.String("from", "", "the first day")
	until := fs.String("until", "", "the last day")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *id == "" {
		return usagef("name the --block")
	}
	switch *only {
	case "", "planted", "spray", "estimate", "harvest":
	default:
		return usagef("--only is planted, spray, estimate or harvest, not %q", *only)
	}
	f, err := dateOption("from", *from, time.Time{})
	if err != nil {
		return err
	}
	u, err := dateOption("until", *until, time.Time{})
	if err != nil {
		return err
	}
	v, _, err := readVineyard(files)
	if err != nil {
		return err
	}
	b, err := blockOf(v, *id)
	if err != nil {
		return err
	}
	var events []vineyard.Event
	for _, ev := range v.History(b, f, u) {
		if *only == "" || ev.Kind == *only {
			events = append(events, ev)
		}
	}
	fmt.Fprintf(e.stdout, "%s %s, %s\n\n", b.ID, b.Name, v.Name)
	if len(events) == 0 {
		fmt.Fprintln(e.stdout, "Nothing is recorded in that span.")
		return nil
	}
	t := newTable(e.stdout, "date", "what", "")
	for _, ev := range events {
		when := ev.Date.Format("2 Jan 2006")
		if ev.Kind == "planted" {
			when = ev.Date.Format("2006")
		}
		t.row(when, ev.Kind, ev.Text)
	}
	t.flush()
	return nil
}
