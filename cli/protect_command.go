package cli

import (
	"fmt"

	"github.com/craftbyte-dev/spurline/frost"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("protect", command{
		summary: "plan a frost night's protection: sprinklers, wind machines, or nothing needed",
		usage:   "spurline protect --stage s --low T [--inversion T] [--wind V] (--area A | --block id --record file) [--hours H]",
		run:     protectCommand,
	})
	examples["protect"] = `spurline protect --stage budburst --low -4C --inversion 3C --wind 1m/s --area 2.05ha --hours 7`
}

func protectCommand(e env, args []string) error {
	fs := flags("protect")
	stageName := fs.String("stage", "", "the buds' stage")
	low := fs.String("low", "", "the night's forecast least temperature")
	inversion := fs.String("inversion", "0C", "the inversion: how much warmer the air at 10 m is than at the buds")
	wind := fs.String("wind", "0m/s", "the night's wind")
	areaText := fs.String("area", "", "the area to protect")
	id := fs.String("block", "", "a block of the record, for its area")
	recordPath := fs.String("record", "", "the vineyard record the block is in")
	hours := fs.Float64("hours", 8, "hours of protection through the night")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	if *stageName == "" || *low == "" {
		return usagef("give the buds' --stage and the night's --low")
	}
	st, err := frost.StageNamed(*stageName)
	if err != nil {
		return usagef("--stage: %v", err)
	}
	l, err := units.Parse(*low, units.Temperature)
	if err != nil {
		return usagef("--low: %v", err)
	}
	inv, err := difference("inversion", *inversion)
	if err != nil {
		return err
	}
	w, err := units.Parse(*wind, units.Speed)
	if err != nil {
		return usagef("--wind: %v", err)
	}
	var area float64
	what := ""
	switch {
	case *areaText != "" && *id != "":
		return usagef("give the --area, or a --block of a record, not both")
	case *areaText != "":
		if area, err = units.Positive(*areaText, units.Area); err != nil {
			return usagef("--area: %v", err)
		}
		what = sys.Write(area, units.Area, 2)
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
		area, what = b.Area*1e4, fmt.Sprintf("block %s, %s", b.ID, sys.Write(b.Area*1e4, units.Area, 2))
	default:
		return usagef("give the --area to protect, or a --block of a record")
	}
	fmt.Fprintf(e.stdout, "A night falling to %s with buds at %s, over %s:\n\n", sys.Write(l, units.Temperature, 1), st.Name, what)
	for _, a := range frost.Advice(st, l, inv, w) {
		fmt.Fprintf(e.stdout, "  %s\n", a)
	}
	if l >= st.Ten {
		return nil
	}
	fmt.Fprintln(e.stdout)
	if r, err := frost.SprinklerRate(l, w); err == nil {
		s, err := frost.Sprinkle(area, r, *hours)
		if err != nil {
			return err
		}
		flow, water := units.Format(s.Flow, units.Flow, "l/min", 0), units.Format(s.Water*1000, units.Volume, "m3", 0)
		if sys.Name == "us" {
			flow, water = units.Format(s.Flow, units.Flow, "gpm", 0), units.Format(s.Water*1000, units.Volume, "gal", 0)
		}
		fmt.Fprintf(e.stdout, "Sprinklers: %s, %s over %s hours.\n", flow, water, number(*hours, 0))
	}
	m, err := frost.WindMachines(area, inv, w, *hours)
	if err != nil {
		return err
	}
	if m.Works {
		fmt.Fprintf(e.stdout, "Wind machines: %s, winning %s, burning %s of diesel.\n", plural(m.Count, "machine"),
			sys.Degrees(m.Gain, 1), sys.Write(m.Fuel, units.Volume, 0))
	} else {
		fmt.Fprintf(e.stdout, "Wind machines will not help: %s.\n", m.Why)
	}
	return errFindings
}
