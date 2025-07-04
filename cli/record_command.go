package cli

import (
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/spurline/lint"
	"github.com/craftbyte-dev/spurline/vineyard"
)

func init() {
	register("record", command{
		summary: "add a spray to a block in a vineyard record, and save it",
		usage: "spurline record spray --block id --date YYYY-MM-DD --product name --rate amount [--water L/ha] [--note text]\n" +
			"       [--out file] <vineyard.json>",
		run: recordCommand,
	})
	examples["record"] = `spurline record spray --block B2 --date 2024-09-24 --product Sulfur --rate 4 --out recorded.json examples/carrow-hill.json`
}

// recordFlags are the options of every kind of record.
type recordFlags struct {
	id, date, product, note, out *string
	rate, water                  *float64
}

func addRecordFlags(fs *flag.FlagSet) recordFlags {
	return recordFlags{
		id:      fs.String("block", "", "the block"),
		date:    fs.String("date", "", "the day it was done"),
		product: fs.String("product", "", "a spray's product, from the record's products"),
		rate:    fs.Float64("rate", 0, "a spray's rate a hectare, in its label's unit"),
		water:   fs.Float64("water", 0, "a spray's water, L/ha"),
		note:    fs.String("note", "", "a note"),
		out:     fs.String("out", "", "save to this file rather than over the record"),
	}
}

func recordCommand(e env, args []string) error {
	fs := flags("record")
	rf := addRecordFlags(fs)
	kind, rest := "", args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		kind, rest = args[0], args[1:]
	}
	files, err := manyFiles(fs, rest)
	if err != nil {
		return err
	}
	if kind == "" {
		return usagef("say what to record: spray")
	}
	id, date, product, note, out, rate, water := rf.id, rf.date, rf.product, rf.note, rf.out, rf.rate, rf.water
	if *id == "" || *date == "" {
		return usagef("give the --block and the --date")
	}
	day, err := dateOption("date", *date, time.Time{})
	if err != nil {
		return err
	}
	v, path, err := readVineyard(files)
	if err != nil {
		return err
	}
	switch kind {
	case "spray":
		if *product == "" || *rate <= 0 {
			return usagef("a spray needs its --product and a --rate above zero")
		}
		s := vineyard.Spray{Date: vineyard.Date{Time: day}, Product: *product, Rate: *rate, Water: *water, Note: *note}
		if err := v.AddSpray(*id, s); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Recorded %s at %g on block %s on %s.\n", *product, *rate, *id, day.Format("2 January 2006"))
	default:
		return usagef("cannot record %q; record a spray", kind)
	}
	return save(e, v, path, *out)
}

// save writes a record back, and says what lint finds in it now.
func save(e env, v vineyard.Vineyard, path, out string) error {
	b, err := v.Encode()
	if err != nil {
		return err
	}
	if out == "" {
		out = path
	}
	if err := writeFile(out, string(b)); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "Saved %s.\n", out)
	for _, f := range lint.Run(v) {
		if f.Severity >= lint.Warning {
			fmt.Fprintf(e.stdout, "! %s\n", f)
		}
	}
	return nil
}
