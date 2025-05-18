package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/spurline/rootstock"
	"github.com/craftbyte-dev/spurline/trellis"
	"github.com/craftbyte-dev/spurline/units"
	"github.com/craftbyte-dev/spurline/variety"
	"github.com/craftbyte-dev/spurline/vineyard"
)

func init() {
	register("new", command{
		summary: "start a vineyard record with its blocks laid out",
		usage: "spurline new --name N --latitude deg [--blocks N] --variety v [--rootstock r] [--trellis t] --area A\n" +
			"       --rows D --vines D [--planted Y] [--out file]",
		run: newCommand,
	})
	examples["new"] = `spurline new --name "Kestrel Bank" --latitude 44.8 --blocks 3 --variety Riesling --area 1.5ha --rows 2.5m --vines 1.2m --out kestrel.json`
	register("schema", command{
		summary: "write the JSON Schema of a vineyard record",
		usage:   "spurline schema [--out file]",
		run:     schemaCommand,
	})
	examples["schema"] = `spurline schema --out vineyard.schema.json`
}

func newCommand(e env, args []string) error {
	fs := flags("new")
	name := fs.String("name", "", "the vineyard's name")
	lat := fs.Float64("latitude", math.NaN(), "the vineyard's latitude, degrees, south negative")
	n := fs.Int("blocks", 1, "blocks to start with, all alike")
	vName := fs.String("variety", "", "the variety planted")
	rName := fs.String("rootstock", "101-14 Mgt", "the rootstock")
	tName := fs.String("trellis", "VSP", "the training system")
	area := fs.String("area", "", "each block's planted area")
	rows := fs.String("rows", "", "the distance between rows")
	vines := fs.String("vines", "", "the distance between vines")
	planted := fs.Int("planted", 2025, "the year the blocks were planted")
	out := fs.String("out", "", "write the record to this file rather than the screen")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if strings.TrimSpace(*name) == "" || math.IsNaN(*lat) {
		return usagef("give the vineyard's --name and --latitude")
	}
	if *n < 1 || *n > 200 {
		return usagef("--blocks of %d is outside 1 to 200", *n)
	}
	vr, err := variety.Named(*vName)
	if err != nil {
		return usagef("--variety: %v", err)
	}
	rs, err := rootstock.Named(*rName)
	if err != nil {
		return usagef("--rootstock: %v", err)
	}
	ts, err := trellis.Named(*tName)
	if err != nil {
		return usagef("--trellis: %v", err)
	}
	var a, rsp, vsp float64
	for _, l := range []struct {
		flag, text string
		kind       units.Kind
		to         *float64
	}{{"area", *area, units.Area, &a}, {"rows", *rows, units.Length, &rsp}, {"vines", *vines, units.Length, &vsp}} {
		if l.text == "" {
			return usagef("give the --%s", l.flag)
		}
		if *l.to, err = units.Positive(l.text, l.kind); err != nil {
			return usagef("--%s: %v", l.flag, err)
		}
	}
	ha := a / 1e4
	// nine tenths of the area's full count, for headlands and the row ends
	count := int(math.Round(ha * 1e4 / (rsp * vsp) * 0.9))
	rowCount := max(1, int(math.Round(math.Sqrt(ha*1e4)/rsp)))
	v := vineyard.Vineyard{Name: *name, Latitude: *lat}
	for i := 1; i <= *n; i++ {
		v.Blocks = append(v.Blocks, vineyard.Block{
			ID: fmt.Sprintf("B%d", i), Variety: vr.Name, Rootstock: rs.Name, Trellis: ts.Name, Planted: *planted,
			Rows: rowCount, Vines: max(count, rowCount), Area: round(ha, 3), RowSpace: round(rsp, 3), VineSpace: round(vsp, 3),
		})
	}
	if err := v.Check(); err != nil {
		return err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	if *out != "" {
		if err := writeFile(*out, buf.String()); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Wrote %s with %s to %s.\n", *name, plural(*n, "block"), *out)
		return nil
	}
	_, err = e.stdout.Write(buf.Bytes())
	return err
}

func schemaCommand(e env, args []string) error {
	fs := flags("schema")
	out := fs.String("out", "", "write the schema to this file rather than the screen")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	b, err := json.MarshalIndent(vineyard.Schema(), "", "  ")
	if err != nil {
		return err
	}
	if *out != "" {
		if err := writeFile(*out, string(b)+"\n"); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "Wrote the schema to %s.\n", *out)
		return nil
	}
	fmt.Fprintln(e.stdout, string(b))
	return nil
}
