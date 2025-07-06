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
		summary: "add a spray, an estimate or a harvest to a block in a vineyard record, and save it",
		usage: "spurline record spray --block id --date YYYY-MM-DD --product name --rate amount [--water L/ha] [--note text] [--out file] <vineyard.json>\n" +
			"       spurline record estimate --block id --date YYYY-MM-DD --tonnes M [--out file] <vineyard.json>\n" +
			"       spurline record harvest --block id --date YYYY-MM-DD --tonnes M [--brix B] [--acid g/L] [--ph pH] [--buyer name] [--out file] <vineyard.json>",
		run: recordCommand,
	})
	examples["record"] = `spurline record spray --block B2 --date 2024-09-24 --product Sulfur --rate 4 --out recorded.json examples/carrow-hill.json`
}

// recordFlags are the options of every kind of record.
type recordFlags struct {
	id, date, product, note, out, buyer *string
	rate, water, tonnes, brix, acid, ph *float64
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
		tonnes:  fs.Float64("tonnes", 0, "an estimate's or a pick's tonnes"),
		brix:    fs.Float64("brix", 0, "a pick's Brix"),
		acid:    fs.Float64("acid", 0, "a pick's acid, g/L"),
		ph:      fs.Float64("ph", 0, "a pick's pH"),
		buyer:   fs.String("buyer", "", "who a pick went to"),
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
		return usagef("say what to record: spray, estimate or harvest")
	}
	id, date := rf.id, rf.date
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
	when := vineyard.Date{Time: day}
	on := day.Format("2 January 2006")
	switch kind {
	case "spray":
		if *rf.product == "" || *rf.rate <= 0 {
			return usagef("a spray needs its --product and a --rate above zero")
		}
		s := vineyard.Spray{Date: when, Product: *rf.product, Rate: *rf.rate, Water: *rf.water, Note: *rf.note}
		if err := v.AddSpray(*id, s); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Recorded %s at %g on block %s on %s.\n", *rf.product, *rf.rate, *id, on)
	case "estimate":
		if *rf.tonnes <= 0 {
			return usagef("an estimate needs its --tonnes")
		}
		if err := v.AddEstimate(*id, vineyard.Estimate{Date: when, Tonnes: *rf.tonnes}); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Recorded an estimate of %g t on block %s on %s.\n", *rf.tonnes, *id, on)
	case "harvest":
		if *rf.tonnes <= 0 {
			return usagef("a harvest needs its --tonnes")
		}
		h := vineyard.Harvest{Date: when, Tonnes: *rf.tonnes, Brix: *rf.brix, Acid: *rf.acid, PH: *rf.ph, Buyer: *rf.buyer}
		if err := v.AddHarvest(*id, h); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Recorded a pick of %g t on block %s on %s.\n", *rf.tonnes, *id, on)
	default:
		return usagef("cannot record %q; record a spray, an estimate or a harvest", kind)
	}
	return save(e, v, path, *rf.out)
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
