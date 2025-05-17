package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/craftbyte-dev/spurline/vineyard"
)

// readVineyard reads one vineyard record named on the command line.
func readVineyard(files []string) (vineyard.Vineyard, string, error) {
	if len(files) != 1 {
		return vineyard.Vineyard{}, "", usagef("name one vineyard record")
	}
	f, err := os.Open(files[0])
	if err != nil {
		return vineyard.Vineyard{}, "", err
	}
	defer f.Close()
	v, err := vineyard.Parse(f)
	if err != nil {
		return vineyard.Vineyard{}, "", fmt.Errorf("%s: %w", files[0], err)
	}
	return v, files[0], nil
}

// latestYear is the latest year any block was picked in, or zero.
func latestYear(v vineyard.Vineyard) int {
	y := 0
	for _, b := range v.Blocks {
		for _, h := range b.Harvests {
			y = max(y, h.Date.Year())
		}
	}
	return y
}

// weatherBeside is the path of the weather file a record names, beside the record.
func weatherBeside(v vineyard.Vineyard, recordPath string) string {
	if v.Weather == "" {
		return ""
	}
	if filepath.IsAbs(v.Weather) {
		return v.Weather
	}
	return filepath.Join(filepath.Dir(recordPath), v.Weather)
}
