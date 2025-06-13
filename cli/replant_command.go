package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/craftbyte-dev/spurline/replant"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("replant", command{
		summary: "plan the replanting of missing vines from a row count",
		usage:   "spurline replant (--per-row N [--crop kg] | --block id --record vineyard.json) [--pull-at %] [--spares %] [--years N] <count.csv>",
		run:     replantCommand,
	})
	examples["replant"] = `spurline replant --block B3 --record examples/carrow-hill.json examples/carrow-b3-count.csv`
}

func replantCommand(e env, args []string) error {
	fs := flags("replant")
	perRow := fs.Int("per-row", 0, "vine positions in each row")
	crop := fs.String("crop", "3kg", "what a grown vine carries")
	id := fs.String("block", "", "a block of the record, for its rows and its crop")
	recordPath := fs.String("record", "", "the vineyard record the block is in")
	pullAt := fs.String("pull-at", "25%", "pull and replant a row missing more than this")
	spares := fs.String("spares", "5%", "extra vines to order")
	years := fs.Float64("years", 3, "years before a replant carries a full crop")
	us := unitsFlag(fs)
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	o := replant.Options{PerRow: *perRow, Years: *years}
	if o.PullAt, err = percent("pull-at", *pullAt); err != nil {
		return err
	}
	if o.Spares, err = percent("spares", *spares); err != nil {
		return err
	}
	what := "the rows counted"
	switch {
	case *id != "" && *perRow > 0:
		return usagef("give the vines --per-row, or a --block of a record, not both")
	case *id != "":
		if *recordPath == "" {
			return usagef("a --block needs the --record it is in")
		}
		v, _, err := readVineyard([]string{*recordPath})
		if err != nil {
			return err
		}
		b, err := blockOf(v, *id)
		if err != nil {
			return err
		}
		o.PerRow = (b.Vines + b.Rows - 1) / b.Rows
		o.CropPerVine = 3
		if ss := b.Seasons(); len(ss) > 0 {
			o.CropPerVine = ss[len(ss)-1].Picked * 1000 / float64(b.Vines)
		}
		what = fmt.Sprintf("block %s, %d rows of about %d vines", b.ID, b.Rows, o.PerRow)
	case *perRow > 0:
		if o.CropPerVine, err = units.Parse(*crop, units.Mass); err != nil {
			return usagef("--crop: %v", err)
		}
	default:
		return usagef("give the vines --per-row, or a --block of a record")
	}
	if len(files) != 1 {
		return usagef("name one file of counts")
	}
	f, err := os.Open(files[0])
	if err != nil {
		return err
	}
	rows, err := replant.Read(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", files[0], err)
	}
	p, err := replant.Make(rows, o)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "Replanting %s:\n\n", what)
	t := newTable(e.stdout, "the plan", "")
	t.row("missing", fmt.Sprintf("%d of %d counted, %s%%", p.Missing, p.Counted, number(p.Share*100, 1)))
	t.row("to interplant", fmt.Sprint(p.Interplant))
	if len(p.Pull) > 0 {
		var ids []string
		for _, r := range p.Pull {
			ids = append(ids, fmt.Sprint(r))
		}
		t.row("rows to pull", fmt.Sprintf("%s, past %s%% missing", strings.Join(ids, ", "), number(o.PullAt*100, 0)))
	}
	t.row("vines to order", fmt.Sprintf("%d, with %s%% spare", p.Order, number(o.Spares*100, 0)))
	t.row("crop forgone", fmt.Sprintf("%s while they grow, over %s years", sys.Tonnage(p.LostCrop, 1), number(o.Years, 0)))
	t.flush()
	return nil
}
