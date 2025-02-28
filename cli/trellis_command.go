package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/spurline/trellis"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("trellis", command{
		summary: "list trellis systems, or work out a system's wire tensions and end assemblies",
		usage: "spurline trellis [--system name] [--wire mm] [--material m] [--span D] [--tension F] [--strung T]\n" +
			"       [--crop kg] [--vines D] [--canopy kg] [--cold T] [--hot T] [--end anchor|strut|brace] [--tie-height D] [--reach D] [--soil s]",
		run: trellisCommand,
	})
	examples["trellis"] = `spurline trellis --system VSP --crop 2.4kg --vines 1.2m --span 6m --soil loam`
}

// woodPerMetre is the weight of the fruiting wood a wire carries, kg a metre: a permanent
// cordon weighs more than a cane laid down each winter.
var woodPerMetre = map[string]float64{"cordon": 0.8, "cane": 0.3}

// dripPerMetre is a drip line full of water, kg a metre.
const dripPerMetre = 0.3

func trellisCommand(e env, args []string) error {
	fs := flags("trellis")
	name := fs.String("system", "", "the training system")
	dia := fs.String("wire", "2.5mm", "the wire's diameter")
	mat := fs.String("material", "high tensile", "the wire: high tensile, mild, stainless or zinc-al")
	span := fs.String("span", "6m", "the distance between line posts")
	tension := fs.String("tension", "1.1kN", "the tension each wire is strung to")
	strung := fs.String("strung", "15C", "the temperature the wires were strung at")
	crop := fs.String("crop", "2kg", "the crop on each vine")
	vines := fs.String("vines", "1.2m", "the distance between vines")
	canopy := fs.String("canopy", "1.5kg", "the canopy's fresh weight on each metre of row")
	cold := fs.String("cold", "-10C", "the coldest day the wires see")
	hot := fs.String("hot", "38C", "the hottest day the wires see")
	end := fs.String("end", "anchor", "the end assembly: anchor, strut or brace")
	tieH := fs.String("tie-height", "", "where the tie, strut or rail meets the end post; the post's top if not given")
	reach := fs.String("reach", "1.5m", "how far the anchor, strut foot or first line post stands from the end post")
	soil := fs.String("soil", "firm", "the soil an anchor is screwed into")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	if *name == "" {
		t := newTable(e.stdout, "system", "wires", "post", "canopy", "narrowest row", "note")
		for _, s := range trellis.All() {
			t.row(s.Name, fmt.Sprint(s.Strands()), sys.Write(s.Post, units.Length, 1), sys.Write(s.Canopy, units.Length, 1),
				sys.Write(s.MinRow, units.Length, 1), s.Notes)
		}
		t.flush()
		return nil
	}
	ts, err := trellis.Named(*name)
	if err != nil {
		return usagef("--system: %v", err)
	}
	if len(ts.Wires) == 0 {
		fmt.Fprintf(e.stdout, "%s vines stand free and take no wires.\n", ts.Name)
		return nil
	}
	read := func(flag, text string, kind units.Kind) (float64, error) {
		v, err := units.Parse(text, kind)
		if err != nil {
			return 0, usagef("--%s: %v", flag, err)
		}
		return v, nil
	}
	var st trellis.Strand
	if st.Material, err = trellis.MaterialNamed(*mat); err != nil {
		return usagef("--material: %v", err)
	}
	d, err := read("wire", *dia, units.Length)
	if err != nil {
		return err
	}
	st.Diameter = d * 1000
	if st.Span, err = read("span", *span, units.Length); err != nil {
		return err
	}
	if st.Tension, err = read("tension", *tension, units.Force); err != nil {
		return err
	}
	if st.At, err = read("strung", *strung, units.Temperature); err != nil {
		return err
	}
	cropKg, err := read("crop", *crop, units.Mass)
	if err != nil {
		return err
	}
	spacing, err := read("vines", *vines, units.Length)
	if err != nil {
		return err
	}
	if spacing <= 0 {
		return usagef("--vines must be more than zero")
	}
	canopyKg, err := read("canopy", *canopy, units.Mass)
	if err != nil {
		return err
	}
	coldC, err := read("cold", *cold, units.Temperature)
	if err != nil {
		return err
	}
	hotC, err := read("hot", *hot, units.Temperature)
	if err != nil {
		return err
	}
	if err := st.Check(); err != nil {
		return err
	}
	canopyStrands := 0
	for _, w := range ts.Wires {
		if w.Role == "catch" || w.Role == "foliage" {
			canopyStrands += w.Count
		}
	}
	findings := false
	fmt.Fprintf(e.stdout, "%s on %s %s wire, line posts %s apart, strung to %s at %s\n\n", ts.Name,
		number(st.Diameter, 2)+" mm", st.Material.Name, sys.Write(st.Span, units.Length, 1),
		sys.Write(st.Tension, units.Force, 0), sys.Write(st.At, units.Temperature, 0))
	t := newTable(e.stdout, "wire", "height", "carries", "tension", "sag", "in the cold", "safety")
	var pulls []trellis.Pull
	for _, w := range ts.Wires {
		var kg float64
		switch w.Role {
		case "cordon", "cane":
			kg = cropKg/spacing/float64(w.Count) + woodPerMetre[w.Role]
		case "drip":
			kg = dripPerMetre
		default:
			kg = canopyKg / float64(canopyStrands)
		}
		work, err := st.Under(kg*trellis.Gravity, st.At)
		if err != nil {
			return err
		}
		chill, err := st.Under(kg*trellis.Gravity, coldC)
		if err != nil {
			return err
		}
		worst := math.Min(work.Factor, chill.Factor)
		mark := ""
		if worst < trellis.SafeFactor {
			mark = " !"
			findings = true
		}
		label := w.Name
		if w.Count > 1 {
			label = fmt.Sprintf("%s x%d", w.Name, w.Count)
		}
		t.row(label, sys.Write(w.Height, units.Length, 2), perMetre(sys, kg), sys.Write(work.Tension, units.Force, 0),
			sys.ShortLength(work.Sag, 0), sys.Write(chill.Tension, units.Force, 0), number(worst, 1)+mark)
		for i := 0; i < w.Count; i++ {
			pulls = append(pulls, trellis.Pull{Height: w.Height, Tension: math.Max(work.Tension, chill.Tension)})
		}
	}
	t.flush()
	bare, _ := st.Under(0, hotC)
	fmt.Fprintf(e.stdout, "\nOn a %s day a bare wire slackens to %s; retension in winter if it falls far.\n",
		sys.Write(hotC, units.Temperature, 0), sys.Write(bare.Tension, units.Force, 0))
	if findings {
		fmt.Fprintf(e.stdout, "! keep each wire's breaking load %s times its working tension.\n", number(trellis.SafeFactor, 1))
	}
	h := ts.Post
	if *tieH != "" {
		if h, err = read("tie-height", *tieH, units.Length); err != nil {
			return err
		}
	}
	r, err := read("reach", *reach, units.Length)
	if err != nil {
		return err
	}
	a := trellis.Assembly{Kind: strings.ToLower(*end), Height: h, Reach: r}
	load, err := a.Bear(pulls)
	if err != nil {
		return usagef("%v", err)
	}
	fmt.Fprintf(e.stdout, "\nEnd assembly, %s:\n", a.Kind)
	fmt.Fprintf(e.stdout, "  wires pull     %s, acting %s up the post\n", sys.Write(load.Horizontal, units.Force, 0), sys.Write(load.Effective, units.Length, 2))
	member := map[string]string{"anchor": "tie", "strut": "strut", "brace": "brace wire"}[a.Kind]
	fmt.Fprintf(e.stdout, "  %-14s %s\n", member, sys.Write(load.Member, units.Force, 0))
	if a.Kind == "anchor" {
		f, err := trellis.SoilNamed(*soil)
		if err != nil {
			return usagef("--soil: %v", err)
		}
		fmt.Fprintf(e.stdout, "  post driven    %s into the ground\n", sys.Write(load.Down, units.Force, 0))
		anchor, ok := trellis.ChooseAnchor(load.Member, f)
		if ok {
			fmt.Fprintf(e.stdout, "  anchor         %s holds it in %s ground\n", anchor.Name, *soil)
		} else {
			fmt.Fprintf(e.stdout, "  anchor         ! no single anchor holds it in %s ground: set two, or a deadman\n", *soil)
			findings = true
		}
	}
	if findings {
		return errFindings
	}
	return nil
}

// perMetre writes a weight on each metre of wire, or each foot in US units.
func perMetre(sys units.System, kg float64) string {
	if sys.Name == "us" {
		return number(kg/units.Pound*units.Foot, 2) + " lb/ft"
	}
	return number(kg, 2) + " kg/m"
}
