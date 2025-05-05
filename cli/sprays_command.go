package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/spurline/vineyard"
)

func init() {
	register("sprays", command{
		summary: "list a block's sprays, and when it may be entered and picked",
		usage:   "spurline sprays [--block id] [--on date] <vineyard.json>",
		run:     spraysCommand,
	})
	examples["sprays"] = `spurline sprays --block B2 --on 2024-09-20 examples/carrow-hill.json`
}

func spraysCommand(e env, args []string) error {
	fs := flags("sprays")
	id := fs.String("block", "", "one block; every block if not given")
	on := fs.String("on", "", "the day to judge entry and picking on; the last spray's day if not given")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	var when time.Time
	if *on != "" {
		if when, err = time.Parse("2006-01-02", *on); err != nil {
			return usagef("--on: %q is not a date", *on)
		}
	}
	v, _, err := readVineyard(files)
	if err != nil {
		return err
	}
	blocks := v.Sorted()
	if *id != "" {
		b, ok := v.Block(*id)
		if !ok {
			return fmt.Errorf("no block %q in %s", *id, v.Name)
		}
		blocks = []vineyard.Block{b}
	}
	for i, b := range blocks {
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "%s %s, %s\n", b.ID, b.Name, b.Variety)
		if len(b.Sprays) == 0 {
			fmt.Fprintln(e.stdout, "  no sprays recorded")
			continue
		}
		t := newTable(e.stdout, "date", "product", "group", "against", "rate", "gap")
		var prev time.Time
		for _, s := range b.Sprays {
			p, _ := v.Product(s.Product)
			gap := "-"
			if !prev.IsZero() {
				gap = fmt.Sprintf("%d days", int(s.Date.Sub(prev).Hours()/24))
			}
			prev = s.Date.Time
			rate := number(s.Rate, 2)
			if p.Unit != "" {
				rate += " " + p.Unit + "/ha"
			}
			t.row(s.Date.Format("2 Jan 2006"), p.Name, dash(p.FRAC), dash(p.Target), rate, gap)
		}
		t.flush()
		day := when
		if day.IsZero() {
			last, _ := b.LastSpray(time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC))
			day = last.Date.Time
		}
		last, ok := b.LastSpray(day)
		if !ok {
			fmt.Fprintf(e.stdout, "No spray yet by %s.\n", day.Format("2 January 2006"))
			continue
		}
		entry := v.EntryHold(last)
		pick := v.EarliestPick(b, day)
		fmt.Fprintf(e.stdout, "As of %s: last sprayed %s with %s; enter from %s; pick from %s.\n", day.Format("2 January"),
			last.Date.Format("2 January"), last.Product, entry.Format("2 January 15:04"), pick.Format("2 January"))
		if holds := v.PickHolds(b, day); len(holds) > 0 {
			var names []string
			for _, h := range holds {
				names = append(names, fmt.Sprintf("%s until %s", h.Product.Name, h.Until.Format("2 Jan")))
			}
			fmt.Fprintf(e.stdout, "Holding the pick: %s.\n", strings.Join(names, ", "))
		}
	}
	return nil
}
