package cli

import (
	"flag"
	"fmt"
	"math"

	"github.com/craftbyte-dev/spurline/block"
	"github.com/craftbyte-dev/spurline/svg"
	"github.com/craftbyte-dev/spurline/units"
)

func init() {
	register("layout", command{
		summary: "lay out a block's rows, vines and posts",
		usage: "spurline layout --rows D --vines D (--length L --width W | --corners \"x,y x,y ...\" [--bearing deg])\n" +
			"       [--headland D] [--margin D] [--end-gap D] [--post-every N] [--each] [--json]",
		run: layoutCommand,
	})
	examples["layout"] = `spurline layout --rows 2.4m --vines 1.2m --corners "0,0 180,0 195,140 20,160" --bearing 10`
}

// layoutFlags are the options every command that lays out a block shares.
type layoutFlags struct {
	rows, vines, length, width, corners *string
	headland, margin, endGap            *string
	bearing                             *float64
	postEvery                           *int
}

func addLayoutFlags(fs *flag.FlagSet) layoutFlags {
	return layoutFlags{
		rows:      fs.String("rows", "", "the distance between rows, as 2.4m or 8ft"),
		vines:     fs.String("vines", "", "the distance between vines in a row"),
		length:    fs.String("length", "", "a rectangular block's length along the rows"),
		width:     fs.String("width", "", "a rectangular block's width across the rows"),
		corners:   fs.String("corners", "", "the block's corners in metres east and north, as \"x,y x,y ...\""),
		bearing:   fs.Float64("bearing", 0, "the rows' bearing for a block given by corners, degrees from north"),
		headland:  fs.String("headland", "6m", "turning room at each end of the rows"),
		margin:    fs.String("margin", "", "from the side edges to the outside rows; a row's spacing if not given"),
		endGap:    fs.String("end-gap", "", "from an end post to the first vine; a vine's spacing if not given"),
		postEvery: fs.Int("post-every", 5, "vines between line posts"),
	}
}

// lay reads the layout options and lays the block out.
func (f layoutFlags) lay() (block.Layout, error) {
	if *f.rows == "" || *f.vines == "" {
		return block.Layout{}, usagef("give the spacing with --rows and --vines")
	}
	length := func(name, text string) (float64, error) {
		v, err := units.Parse(text, units.Length)
		if err != nil {
			return 0, usagef("--%s: %v", name, err)
		}
		return v, nil
	}
	var s block.Spacing
	var err error
	if s.Row, err = length("rows", *f.rows); err != nil {
		return block.Layout{}, err
	}
	if s.Vine, err = length("vines", *f.vines); err != nil {
		return block.Layout{}, err
	}
	o := block.DefaultOptions(s)
	o.PostEvery = *f.postEvery
	if o.Headland, err = length("headland", *f.headland); err != nil {
		return block.Layout{}, err
	}
	if *f.margin != "" {
		if o.Margin, err = length("margin", *f.margin); err != nil {
			return block.Layout{}, err
		}
	}
	if *f.endGap != "" {
		if o.EndGap, err = length("end-gap", *f.endGap); err != nil {
			return block.Layout{}, err
		}
	}
	rect := *f.length != "" || *f.width != ""
	switch {
	case rect && *f.corners != "":
		return block.Layout{}, usagef("give the block by --length and --width or by --corners, not both")
	case *f.corners != "":
		p, err := block.ParsePolygon(*f.corners)
		if err != nil {
			return block.Layout{}, usagef("--corners: %v", err)
		}
		return block.Lay(p, *f.bearing, s, o)
	case rect:
		if *f.length == "" || *f.width == "" {
			return block.Layout{}, usagef("a rectangular block needs both --length and --width")
		}
		l, err := length("length", *f.length)
		if err != nil {
			return block.Layout{}, err
		}
		w, err := length("width", *f.width)
		if err != nil {
			return block.Layout{}, err
		}
		return block.Rectangle(l, w, s, o)
	}
	return block.Layout{}, usagef("give the block by --length and --width or by --corners")
}

func layoutCommand(e env, args []string) error {
	fs := flags("layout")
	lf := addLayoutFlags(fs)
	each := fs.Bool("each", false, "list every row")
	drawing := fs.String("svg", "", "draw the block's plan into this file")
	asJSON := fs.Bool("json", false, "write the layout as JSON")
	us := unitsFlag(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*us, units.Metric)
	if err != nil {
		return err
	}
	l, err := lf.lay()
	if err != nil {
		return err
	}
	if *drawing != "" {
		if err := writeFile(*drawing, planDrawing("Block plan", l, sys)); err != nil {
			return err
		}
	}
	shortest, longest := math.Inf(1), 0.0
	for _, r := range l.Rows {
		shortest, longest = math.Min(shortest, r.Length), math.Max(longest, r.Length)
	}
	if *asJSON {
		rows := make([]map[string]any, 0, len(l.Rows))
		for _, r := range l.Rows {
			rows = append(rows, map[string]any{"length_m": round(r.Length, 2), "vines": r.Vines, "line_posts": r.LinePosts})
		}
		return writeJSON(e, map[string]any{
			"rows": len(l.Rows), "vines": l.Vines, "end_posts": l.EndPosts, "line_posts": l.LinePosts,
			"row_m": round(l.RowMetres, 1), "gross_m2": round(l.Gross, 1), "planted_m2": round(l.Planted, 1),
			"density_ha": round(l.Density(), 0), "each": rows,
		})
	}
	t := newTable(e.stdout, "the block", "")
	t.row("spacing", sys.Write(l.Spacing.Row, units.Length, 2)+" by "+sys.Write(l.Spacing.Vine, units.Length, 2))
	if longest-shortest < 0.05 {
		t.row("rows", fmt.Sprintf("%d, each %s long", len(l.Rows), sys.Write(longest, units.Length, 1)))
	} else {
		t.row("rows", fmt.Sprintf("%d, %s to %s long", len(l.Rows), sys.Write(shortest, units.Length, 1), sys.Write(longest, units.Length, 1)))
	}
	t.row("row length in all", sys.Write(l.RowMetres, units.Length, 0))
	t.row("vines", fmt.Sprint(l.Vines))
	t.row("density", densityText(sys, l.Density()))
	t.row("end posts", fmt.Sprint(l.EndPosts))
	t.row("line posts", fmt.Sprint(l.LinePosts))
	t.row("block", sys.Write(l.Gross, units.Area, 2))
	t.row("planted", fmt.Sprintf("%s, %s%% of the block", sys.Write(l.Planted, units.Area, 2), number(l.Share()*100, 0)))
	t.flush()
	if *each {
		fmt.Fprintln(e.stdout)
		rt := newTable(e.stdout, "row", "length", "vines", "line posts")
		for i, r := range l.Rows {
			rt.row(fmt.Sprint(i+1), sys.Write(r.Length, units.Length, 1), fmt.Sprint(r.Vines), fmt.Sprint(r.LinePosts))
		}
		rt.flush()
	}
	return nil
}

// planDrawing draws a layout from above.
func planDrawing(title string, l block.Layout, sys units.System) string {
	var boundary [][2]float64
	for _, p := range l.Boundary {
		boundary = append(boundary, [2]float64{p.X, p.Y})
	}
	rows := make([]svg.PlanRow, 0, len(l.Rows))
	for _, r := range l.Rows {
		rows = append(rows, svg.PlanRow{X1: r.A.X, Y1: r.A.Y, X2: r.B.X, Y2: r.B.Y})
	}
	notes := []string{
		fmt.Sprintf("%d rows on a bearing of %s degrees", len(l.Rows), number(l.Bearing, 0)),
		fmt.Sprintf("%d vines, %s", l.Vines, densityText(sys, l.Density())),
	}
	return svg.Plan(title, boundary, rows, notes)
}

// densityText writes vines a hectare, or an acre in US units.
func densityText(sys units.System, perHa float64) string {
	if sys.Name == "us" {
		return number(perHa*units.Acre/units.Hectare, 0) + " vines an acre"
	}
	return number(perHa, 0) + " vines a hectare"
}
