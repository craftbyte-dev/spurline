package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/spurline/crop"
)

func init() {
	register("sample", command{
		summary: "pick the vines to count for a crop estimate",
		usage: "spurline sample (--count N | --cv % --within %) (--block ROWSxVINES | layout options) [--skip-ends N] [--seed N] [--sheet]\n" +
			"       spurline sample --cv % --within %",
		run: sampleCommand,
	})
	examples["sample"] = `spurline sample --cv 25% --within 10% --block 41x199 --seed 2025`
}

func sampleCommand(e env, args []string) error {
	fs := flags("sample")
	count := fs.Int("count", 0, "the vines to pick")
	cv := fs.String("cv", "", "how much bunch counts vary from vine to vine, to size the sample")
	within := fs.String("within", "10%", "the margin the estimate should come within")
	grid := fs.String("block", "", "a block of even rows, as 41x199 for 41 rows of 199 vines")
	skip := fs.Int("skip-ends", 3, "vines at each row end to leave out")
	seed := fs.Uint64("seed", 1, "the seed for the random pick; the same seed picks the same vines")
	sheet := fs.Bool("sheet", false, "write a counting sheet to fill in for the estimate command")
	lf := addLayoutFlags(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	n := *count
	if *cv != "" {
		if n != 0 {
			return usagef("give a --count or a --cv to size the sample from, not both")
		}
		c, err := percent("cv", *cv)
		if err != nil {
			return err
		}
		m, err := percent("within", *within)
		if err != nil {
			return err
		}
		if n, err = crop.SampleSize(c, m); err != nil {
			return err
		}
		if *grid == "" && *lf.rows == "" {
			fmt.Fprintf(e.stdout, "Count %d vines for the estimate to come within %s%% nineteen times in twenty.\n", n, number(m*100, 0))
			return nil
		}
	}
	if n <= 0 {
		return usagef("give the --count of vines to pick, or a --cv to size the sample from")
	}
	var perRow []int
	switch {
	case *grid != "" && *lf.rows != "":
		return usagef("give the block as --block or by the layout options, not both")
	case *grid != "":
		a, b, ok := strings.Cut(strings.ToLower(*grid), "x")
		rows, err1 := strconv.Atoi(strings.TrimSpace(a))
		vines, err2 := strconv.Atoi(strings.TrimSpace(b))
		if !ok || err1 != nil || err2 != nil || rows < 1 || vines < 1 {
			return usagef("--block: %q is not rows by vines, such as 41x199", *grid)
		}
		perRow = make([]int, rows)
		for i := range perRow {
			perRow[i] = vines
		}
	default:
		l, err := lf.lay()
		if err != nil {
			return err
		}
		for _, r := range l.Rows {
			perRow = append(perRow, r.Vines)
		}
	}
	picks, err := crop.Pick(perRow, n, *skip, *seed)
	if err != nil {
		return err
	}
	if *sheet {
		fmt.Fprintf(e.stdout, "# %d vines picked with seed %d; fill in the bunches and give this file to spurline estimate\n", n, *seed)
		fmt.Fprintln(e.stdout, "vine,bunches")
		for _, p := range picks {
			fmt.Fprintf(e.stdout, "%d-%d,\n", p.Row, p.Position)
		}
		return nil
	}
	fmt.Fprintf(e.stdout, "%d vines across %d rows, clear of %d at each end, seed %d:\n\n", n, len(perRow), *skip, *seed)
	t := newTable(e.stdout, "row", "vines")
	for i := 0; i < len(picks); {
		j := i
		var at []string
		for j < len(picks) && picks[j].Row == picks[i].Row {
			at = append(at, strconv.Itoa(picks[j].Position))
			j++
		}
		t.row(strconv.Itoa(picks[i].Row), strings.Join(at, ", "))
		i = j
	}
	t.flush()
	return nil
}
