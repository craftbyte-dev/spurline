package cli

// How values are written: in the units asked for, never as -0, in tables lined up by
// column.

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/spurline/units"
)

// unitsFlag adds the --units option.
func unitsFlag(fs *flag.FlagSet) *string {
	return fs.String("units", "", "write results in metric or us units")
}

// system reads the --units option, or the given default when it is empty.
func system(override string, fallback units.System) (units.System, error) {
	if override == "" {
		return fallback, nil
	}
	s, err := units.SystemNamed(override)
	if err != nil {
		return units.System{}, usagef("--units: %v", err)
	}
	return s, nil
}

// number writes a plain number to the given decimals, never as -0.
func number(v float64, decimals int) string { return units.Number(v, decimals) }

// round rounds a value for JSON output.
func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	r := math.Round(v*p) / p
	if r == 0 {
		return 0
	}
	return r
}

// table lines up rows of cells under a header. Lines are trimmed of the padding an empty
// last cell leaves, so output pastes cleanly into a document.
type table struct {
	w   *tabwriter.Writer
	buf bytes.Buffer
	out io.Writer
}

func newTable(out io.Writer, header ...string) *table {
	t := &table{out: out}
	t.w = tabwriter.NewWriter(&t.buf, 0, 0, 2, ' ', 0)
	t.row(header...)
	return t
}

func (t *table) row(cells ...string) {
	fmt.Fprintln(t.w, "  "+strings.Join(cells, "\t"))
}

func (t *table) flush() {
	t.w.Flush()
	for _, line := range strings.SplitAfter(t.buf.String(), "\n") {
		if line == "" {
			continue
		}
		fmt.Fprint(t.out, strings.TrimRight(strings.TrimSuffix(line, "\n"), " ")+"\n")
	}
	t.buf.Reset()
}

// writeJSON writes a document indented, as every --json option does.
func writeJSON(e env, doc any) error {
	enc := json.NewEncoder(e.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

// writeFile writes a drawing or report a command was asked to save.
func writeFile(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("could not write %s: %w", path, err)
	}
	return nil
}

// difference reads a difference of temperatures, such as 0.5C or 1F, in C: a degree
// Fahrenheit is five ninths of one Celsius, with no offset.
func difference(name, text string) (float64, error) {
	t := strings.ToUpper(strings.TrimSpace(text))
	scale := 1.0
	switch {
	case strings.HasSuffix(t, "F"):
		scale, t = 5.0/9, strings.TrimSuffix(t, "F")
	case strings.HasSuffix(t, "C"), strings.HasSuffix(t, "K"):
		t = t[:len(t)-1]
	default:
		return 0, usagef("--%s: %q needs a unit, C or F", name, text)
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
	if err != nil {
		return 0, usagef("--%s: %q is not a number of degrees", name, text)
	}
	return v * scale, nil
}

// plural writes a count with its noun, adding an s for any count but one.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// rating writes a 1 to 5 rating as a word.
func rating(r int) string {
	switch {
	case r <= 1:
		return "poor"
	case r == 2:
		return "fair"
	case r == 3:
		return "good"
	case r == 4:
		return "very good"
	}
	return "excellent"
}

// susceptibility writes a 1 to 5 disease rating as a word.
func susceptibility(r int) string {
	return [...]string{"", "slight", "low", "moderate", "high", "very high"}[max(1, min(5, r))]
}
