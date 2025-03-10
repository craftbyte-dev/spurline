package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/spurline/canopy"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("canopy", command{
		summary: "weigh a vine's canopy against its crop",
		usage: "spurline canopy --shoots N --leaves N (--leaf cm2 | --vein cm) [--laterals %] --height D --width D [--gaps %]\n" +
			"       --crop kg --rows D --vines D [--json]",
		run: canopyCommand,
	})
	examples["canopy"] = `spurline canopy --shoots 18 --leaves 14 --vein 9cm --laterals 30% --height 1.1m --width 0.45m --gaps 25% --crop 3.2kg --rows 2.4m --vines 1.2m`
	register("quadrat", command{
		summary: "count a canopy's gaps, leaf layers and shaded fruit by point quadrat",
		usage:   "spurline quadrat [--insertions \"LL G LCL ...\"] [--json] [file | -]",
		run:     quadratCommand,
	})
	examples["quadrat"] = `spurline quadrat --insertions "G L LL CL G LC L LL G LCL LL L"`
}

func canopyCommand(e env, args []string) error {
	fs := flags("canopy")
	shoots := fs.Float64("shoots", 0, "shoots on each vine")
	leaves := fs.Float64("leaves", 0, "primary leaves on each shoot")
	leaf := fs.String("leaf", "", "a mean leaf's area, as 130cm2")
	vein := fs.String("vein", "", "a mean leaf's main vein, to estimate its area")
	laterals := fs.String("laterals", "0%", "lateral leaf area as a share of the primary")
	height := fs.String("height", "", "the foliage wall's height")
	width := fs.String("width", "", "the foliage wall's width")
	gaps := fs.String("gaps", "30%", "the share of the wall's face that is gaps")
	crop := fs.String("crop", "", "the crop on each vine")
	rows := fs.String("rows", "", "the distance between rows")
	vines := fs.String("vines", "", "the distance between vines")
	asJSON := fs.Bool("json", false, "write the balance as JSON")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	c := canopy.Canopy{Shoots: *shoots, Leaves: *leaves}
	switch {
	case *leaf != "" && *vein != "":
		return usagef("give a leaf's --leaf area or its --vein, not both")
	case *leaf != "":
		a, err := units.Positive(*leaf, units.Area)
		if err != nil {
			return usagef("--leaf: %v", err)
		}
		c.LeafArea = a * 1e4
	case *vein != "":
		v, err := units.Positive(*vein, units.Length)
		if err != nil {
			return usagef("--vein: %v", err)
		}
		c.LeafArea = canopy.LeafAreaFromLength(v * 100)
	default:
		return usagef("give a mean leaf's --leaf area or its --vein length")
	}
	if c.Laterals, err = percent("laterals", *laterals); err != nil {
		return err
	}
	if c.Gaps, err = percent("gaps", *gaps); err != nil {
		return err
	}
	var rs, vs, kg float64
	for _, l := range []struct {
		name, text string
		to         *float64
	}{{"height", *height, &c.Height}, {"width", *width, &c.Width}, {"rows", *rows, &rs}, {"vines", *vines, &vs}} {
		if l.text == "" {
			return usagef("give the --%s", l.name)
		}
		if *l.to, err = units.Positive(l.text, units.Length); err != nil {
			return usagef("--%s: %v", l.name, err)
		}
	}
	if *crop == "" {
		return usagef("give the --crop on each vine")
	}
	if kg, err = units.Positive(*crop, units.Mass); err != nil {
		return usagef("--crop: %v", err)
	}
	b, err := c.Weigh(kg, rs, vs)
	if err != nil {
		return err
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{
			"leaf_m2": round(b.Leaf, 2), "leaf_m2_per_kg": round(b.LeafPerKg, 2), "surface_m2_ha": round(b.Surface, 0),
			"surface_m2_per_kg": round(b.SurfacePerKg, 2), "shoots_per_m": round(b.ShootsPerMetre, 1),
			"shade": round(b.Shade, 2), "findings": append([]string{}, b.Findings...),
		}); err != nil {
			return err
		}
	} else {
		t := newTable(e.stdout, "the canopy", "", "target")
		t.row("leaf area", number(b.Leaf, 1)+" m2 a vine", "")
		t.row("leaf to fruit", number(b.LeafPerKg, 2)+" m2 a kg", fmt.Sprintf("%g to %g", canopy.MinLeafKg, canopy.MaxLeafKg))
		t.row("canopy surface", surfaceText(sys, b.Surface), "")
		t.row("surface to fruit", number(b.SurfacePerKg, 2)+" m2 a kg", fmt.Sprintf("%g to %g", canopy.MinSurfKg, canopy.MaxSurfKg))
		t.row("shoots", shootsText(sys, b.ShootsPerMetre), fmt.Sprintf("%g to %g a metre", canopy.MinShoots, canopy.MaxShoots))
		t.row("height to alley", number(b.Shade, 2), "1 or less")
		t.flush()
		writeFindings(e, b.Findings, "The canopy is in balance with its crop.")
	}
	if len(b.Findings) > 0 {
		return errFindings
	}
	return nil
}

// writeFindings writes a list of findings, or a line saying there are none.
func writeFindings(e env, findings []string, clean string) {
	fmt.Fprintln(e.stdout)
	if len(findings) == 0 {
		fmt.Fprintln(e.stdout, clean)
		return
	}
	for _, f := range findings {
		fmt.Fprintf(e.stdout, "! %s\n", f)
	}
}

func surfaceText(sys units.System, m2PerHa float64) string {
	if sys.Name == "us" {
		return number(m2PerHa/units.Foot/units.Foot*units.Acre/units.Hectare, 0) + " sq ft an acre"
	}
	return number(m2PerHa, 0) + " m2 a hectare"
}

func shootsText(sys units.System, perMetre float64) string {
	if sys.Name == "us" {
		return number(perMetre*units.Foot, 1) + " a foot"
	}
	return number(perMetre, 1) + " a metre"
}

func quadratCommand(e env, args []string) error {
	fs := flags("quadrat")
	text := fs.String("insertions", "", "the insertions, as \"LL G LCL ...\"")
	asJSON := fs.Bool("json", false, "write the figures as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	src := *text
	switch {
	case src != "" && len(files) > 0:
		return usagef("give the insertions with --insertions or in a file, not both")
	case len(files) > 1:
		return usagef("name one file of insertions")
	case len(files) == 1:
		var b []byte
		if files[0] == "-" {
			b, err = io.ReadAll(e.stdin)
		} else {
			b, err = os.ReadFile(files[0])
		}
		if err != nil {
			return err
		}
		// a file may carry notes after a hash on any line
		var keep []string
		for _, line := range strings.Split(string(b), "\n") {
			line, _, _ = strings.Cut(line, "#")
			keep = append(keep, line)
		}
		src = strings.Join(keep, "\n")
	case src == "":
		return usagef("give the insertions with --insertions, in a file, or on standard input as -")
	}
	ins, err := canopy.ParseQuadrat(src)
	if err != nil {
		return err
	}
	q, err := canopy.Count(ins)
	if err != nil {
		return err
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{
			"insertions": q.Insertions, "gaps": round(q.Gaps, 3), "leaf_layers": round(q.LeafLayers, 2),
			"interior_leaves": round(q.InteriorLeaves, 3), "interior_clusters": round(q.InteriorClusters, 3),
			"clusters": q.Clusters, "findings": append([]string{}, q.Findings...),
		}); err != nil {
			return err
		}
	} else {
		t := newTable(e.stdout, strconv.Itoa(q.Insertions)+" insertions", "", "target")
		t.row("gaps", number(q.Gaps*100, 0)+"%", "20 to 40%")
		t.row("leaf layer number", number(q.LeafLayers, 2), "1 to 2")
		t.row("interior leaves", number(q.InteriorLeaves*100, 0)+"%", "under 10%")
		t.row("interior clusters", number(q.InteriorClusters*100, 0)+"%", fmt.Sprintf("under 40%%, of %d", q.Clusters))
		t.flush()
		writeFindings(e, q.Findings, "A well exposed canopy.")
	}
	if len(q.Findings) > 0 {
		return errFindings
	}
	return nil
}
