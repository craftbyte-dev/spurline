package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/spurline/spray"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("calibrate", command{
		summary: "calibrate a sprayer: its rate, and the speed or nozzles for a target",
		usage: "spurline calibrate --nozzles N (--nozzle size --pressure P | --flow F) (--speed V | --timed \"100m in 60s\")\n" +
			"       --rows D [--rows-per-pass N] [--target L/ha] [--tank V --dose amount --area A]",
		run: calibrateCommand,
	})
	examples["calibrate"] = `spurline calibrate --nozzles 8 --nozzle lilac --pressure 8bar --timed "100m in 58s" --rows 2.4m --target 350`
}

// timedRun reads a timed run written as "100m in 60s".
func timedRun(text string) (float64, error) {
	dist, secs, ok := strings.Cut(strings.ToLower(text), " in ")
	if !ok {
		return 0, usagef("--timed: write the run as \"100m in 60s\"")
	}
	m, err := units.Positive(strings.TrimSpace(dist), units.Length)
	if err != nil {
		return 0, usagef("--timed: %v", err)
	}
	s, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(secs), "s"), 64)
	if err != nil {
		return 0, usagef("--timed: %q is not a number of seconds", secs)
	}
	v, err := spray.TimedSpeed(m, s)
	if err != nil {
		return 0, usagef("--timed: %v", err)
	}
	return v, nil
}

func calibrateCommand(e env, args []string) error {
	fs := flags("calibrate")
	count := fs.Int("nozzles", 0, "the open nozzles")
	size := fs.String("nozzle", "", "the ISO nozzle, by code or colour")
	pressure := fs.String("pressure", "", "the pressure the nozzles run at")
	flow := fs.String("flow", "", "each nozzle's measured flow, in place of a size and pressure")
	speed := fs.String("speed", "", "the forward speed")
	timed := fs.String("timed", "", "a timed run, as \"100m in 60s\"")
	rows := fs.String("rows", "", "the distance between rows")
	perPass := fs.Float64("rows-per-pass", 1, "rows covered in each pass")
	target := fs.Float64("target", 0, "a rate to aim at, L/ha")
	tank := fs.String("tank", "", "the tank's volume, to work out a tankful")
	dose := fs.Float64("dose", 0, "a product's dose a hectare, in its label's unit")
	area := fs.String("area", "", "the block's area, for the tankfuls it takes")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	s := spray.Sprayer{Nozzles: *count}
	var nz spray.Nozzle
	switch {
	case *flow != "" && (*size != "" || *pressure != ""):
		return usagef("give a measured --flow, or a --nozzle and --pressure, not both")
	case *flow != "":
		f, err := units.Positive(*flow, units.Flow)
		if err != nil {
			return usagef("--flow: %v", err)
		}
		s.Flow = f
	case *size != "" && *pressure != "":
		if nz, err = spray.NozzleNamed(*size); err != nil {
			return usagef("--nozzle: %v", err)
		}
		kpa, err := units.Positive(*pressure, units.Pressure)
		if err != nil {
			return usagef("--pressure: %v", err)
		}
		s.Pressure = kpa / 100
		s.Flow = nz.FlowAt(s.Pressure)
	default:
		return usagef("give each nozzle's --flow, or its --nozzle size and --pressure")
	}
	switch {
	case *speed != "" && *timed != "":
		return usagef("give a --speed or a --timed run, not both")
	case *speed != "":
		v, err := units.Positive(*speed, units.Speed)
		if err != nil {
			return usagef("--speed: %v", err)
		}
		s.Speed = v * 3.6
	case *timed != "":
		if s.Speed, err = timedRun(*timed); err != nil {
			return err
		}
	default:
		return usagef("give the forward --speed or a --timed run")
	}
	if *rows == "" {
		return usagef("give the distance between --rows")
	}
	r, err := units.Positive(*rows, units.Length)
	if err != nil {
		return usagef("--rows: %v", err)
	}
	s.Swath = r * *perPass
	if err := s.Check(); err != nil {
		return err
	}
	rate := s.Rate()
	fmt.Fprintf(e.stdout, "%d nozzles of %s L/min at %s over %s:\n", s.Nozzles, number(s.Flow, 2),
		sys.Write(s.Speed/3.6, units.Speed, 1), sys.Write(s.Swath, units.Length, 2))
	fmt.Fprintf(e.stdout, "  rate   %s\n", rateText(sys, rate))
	if *target > 0 {
		fmt.Fprintf(e.stdout, "\nFor %s:\n", rateText(sys, *target))
		fmt.Fprintf(e.stdout, "  drive at %s with the same nozzles\n", sys.Write(s.SpeedFor(*target)/3.6, units.Speed, 1))
		want := s.FlowFor(*target)
		if nz.Code != "" {
			fmt.Fprintf(e.stdout, "  or run the %s nozzles at %s\n", nz.Colour, sys.Write(spray.PressureFor(nz, want)*100, units.Pressure, 1))
		}
		if pick, bar, err := spray.Choose(want, 3, 15); err == nil {
			fmt.Fprintf(e.stdout, "  or fit %s (%s) nozzles at %s\n", pick.Colour, pick.Code, sys.Write(bar*100, units.Pressure, 1))
		} else {
			fmt.Fprintf(e.stdout, "  %v\n", err)
		}
	}
	if *tank != "" {
		v, err := units.Positive(*tank, units.Volume)
		if err != nil {
			return usagef("--tank: %v", err)
		}
		blockArea := 1e4
		if *area != "" {
			if blockArea, err = units.Positive(*area, units.Area); err != nil {
				return usagef("--area: %v", err)
			}
		}
		use := rate
		if *target > 0 {
			use = *target
		}
		tk, err := spray.Fill(v, use, *dose, blockArea)
		if err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "\nA tank of %s covers %s", sys.Write(v, units.Volume, 0), sys.Write(tk.Area, units.Area, 2))
		if *dose > 0 {
			fmt.Fprintf(e.stdout, " and takes %s of the product", number(tk.Product, 2))
		}
		fmt.Fprintln(e.stdout, ".")
		if *area != "" {
			fmt.Fprintf(e.stdout, "The block takes %s tankfuls.\n", number(tk.Tanks, 1))
		}
	}
	return nil
}

// rateText writes a spray rate in L/ha, or gallons an acre in US units.
func rateText(sys units.System, perHa float64) string {
	if sys.Name == "us" {
		return number(perHa/units.USGallon*units.Acre/units.Hectare, 1) + " gal/acre"
	}
	return number(perHa, 0) + " L/ha"
}
