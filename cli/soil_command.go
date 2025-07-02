package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/spurline/rootstock"
	"github.com/craftbyte-dev/spurline/soil"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("soil", command{
		summary: "class a soil by texture, work out the water it holds and the stocks it suits",
		usage:   "spurline soil --sand % --silt % --clay % [--organic %] [--gravel %] [--roots D] [--lime %] [--salinity dS/m] [--json]",
		run:     soilCommand,
	})
	examples["soil"] = `spurline soil --sand 22 --silt 56 --clay 22 --organic 2.8 --gravel 10 --roots 1.2m --lime 9`
}

func soilCommand(e env, args []string) error {
	fs := flags("soil")
	sand := fs.Float64("sand", math.NaN(), "sand, percent of the fine earth")
	silt := fs.Float64("silt", math.NaN(), "silt, percent of the fine earth")
	clay := fs.Float64("clay", math.NaN(), "clay, percent of the fine earth")
	organic := fs.Float64("organic", 2, "organic matter, percent by weight")
	gravel := fs.Float64("gravel", 0, "stones by volume, percent of the whole soil")
	roots := fs.String("roots", "1m", "the depth the roots draw from")
	lime := fs.Float64("lime", -1, "active lime, percent, to choose rootstocks")
	salinity := fs.Float64("salinity", 0, "salinity, dS/m, to choose rootstocks")
	asJSON := fs.Bool("json", false, "write the figures as JSON")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	given := 0
	for _, v := range []float64{*sand, *silt, *clay} {
		if !math.IsNaN(v) {
			given++
		}
	}
	switch given {
	case 3:
	case 2:
		// the third is what the other two leave
		switch {
		case math.IsNaN(*sand):
			*sand = 100 - *silt - *clay
		case math.IsNaN(*silt):
			*silt = 100 - *sand - *clay
		default:
			*clay = 100 - *sand - *silt
		}
	default:
		return usagef("give at least two of --sand, --silt and --clay")
	}
	depthM, err := units.Positive(*roots, units.Length)
	if err != nil {
		return usagef("--roots: %v", err)
	}
	a := soil.Analysis{Sand: *sand, Silt: *silt, Clay: *clay, Organic: *organic, Gravel: *gravel}
	w, err := a.Hold()
	if err != nil {
		return err
	}
	store := w.Available * depthM
	var choices []rootstock.Choice
	if *lime >= 0 || *salinity > 0 {
		site := rootstock.Site{Phylloxera: true, Lime: math.Max(0, *lime), Salinity: *salinity, Wet: a.Clay >= 35,
			Dry: w.Available < 110}
		if choices, _, err = rootstock.Recommend(site); err != nil {
			return usagef("%v", err)
		}
	}
	if *asJSON {
		doc := map[string]any{"texture": a.Texture(), "field_capacity": round(w.FieldCapacity, 3),
			"wilting": round(w.Wilting, 3), "available_mm_m": round(w.Available, 0), "store_mm": round(store, 0)}
		var names []string
		for i := 0; i < len(choices) && i < 3; i++ {
			names = append(names, choices[i].Stock.Name)
		}
		if names != nil {
			doc["rootstocks"] = names
		}
		return writeJSON(e, doc)
	}
	t := newTable(e.stdout, "the soil", "")
	t.row("texture", fmt.Sprintf("%s (%s sand, %s silt, %s clay)", a.Texture(), number(a.Sand, 0)+"%", number(a.Silt, 0)+"%", number(a.Clay, 0)+"%"))
	t.row("field capacity", number(w.FieldCapacity*100, 1)+"% by volume")
	t.row("wilting point", number(w.Wilting*100, 1)+"% by volume")
	if sys.Name == "us" {
		t.row("available water", number(w.Available/1000*12, 2)+" in a foot")
	} else {
		t.row("available water", number(w.Available, 0)+" mm a metre")
	}
	t.row("in the root zone", sys.Depth(store, 1, 2)+" over "+sys.Write(depthM, units.Length, 1))
	t.flush()
	if len(choices) > 0 {
		var names []string
		for i := 0; i < len(choices) && i < 3; i++ {
			names = append(names, choices[i].Stock.Name)
		}
		fmt.Fprintf(e.stdout, "\nRootstocks that suit it: %s. See spurline rootstocks for the reasons.\n", strings.Join(names, ", "))
	} else if *lime >= 0 || *salinity > 0 {
		fmt.Fprintln(e.stdout, "\nNo rootstock in the catalogue suits it.")
	}
	return nil
}
