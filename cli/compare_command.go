package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/spurline/climate"
)

func init() {
	register("compare", command{
		summary: "set two seasons' weather side by side",
		usage:   "spurline compare --latitude deg [--method average|sine] <earlier.csv> <later.csv>",
		run:     compareCommand,
	})
	examples["compare"] = `spurline compare --latitude 45.2 examples/carrow-hill-2023.csv examples/carrow-hill-2024.csv`
}

func compareCommand(e env, args []string) error {
	fs := flags("compare")
	lat := fs.Float64("latitude", math.NaN(), "the vineyard's latitude, degrees, south negative")
	method := fs.String("method", "average", "count degree days by the average or the sine method")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if math.IsNaN(*lat) {
		return usagef("give the vineyard's --latitude")
	}
	m, err := climate.MethodNamed(*method)
	if err != nil {
		return usagef("--method: %v", err)
	}
	if len(files) != 2 {
		return usagef("name two weather files, the earlier season first")
	}
	a, _, err := readWeather(files[:1])
	if err != nil {
		return err
	}
	b, _, err := readWeather(files[1:])
	if err != nil {
		return err
	}
	h := climate.HemisphereOf(*lat)
	ya, yb := seasonYear(a, h), seasonYear(b, h)
	c, err := climate.Compare(a, b, ya, yb, *lat, m)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "The %d season against the %d, degree days by the %s method\n\n", yb, ya, m)
	t := newTable(e.stdout, "", fmt.Sprint(ya), fmt.Sprint(yb), "change")
	for _, ch := range c.Changes {
		sign := ""
		if ch.Delta() > 0 {
			sign = "+"
		}
		t.row(ch.Name, cell(ch.Before, ch.Decimals), cell(ch.After, ch.Decimals), sign+cell(ch.Delta(), ch.Decimals))
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\nWinkler %s in %d, %s in %d.\n", c.Before.Region.Name, ya, c.After.Region.Name, yb)
	switch {
	case c.Lag < 0:
		fmt.Fprintf(e.stdout, "%d ran %s ahead of %d to the middle of its heat.\n", yb, plural(-c.Lag, "day"), ya)
	case c.Lag > 0:
		fmt.Fprintf(e.stdout, "%d ran %s behind %d to the middle of its heat.\n", yb, plural(c.Lag, "day"), ya)
	default:
		fmt.Fprintf(e.stdout, "%d kept pace with %d.\n", yb, ya)
	}
	fmt.Fprintln(e.stdout)
	mt := newTable(e.stdout, "month", fmt.Sprint(ya), fmt.Sprint(yb))
	for _, mc := range c.Months {
		mt.row(mc.Month.String()[:3], number(mc.Before, 0), number(mc.After, 0))
	}
	mt.flush()
	return nil
}
