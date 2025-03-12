package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestRowsOneBearing(t *testing.T) {
	r := run("rows", "--latitude", "45.2", "--height", "1.1m", "--rows", "2.4m", "--width", "0.45m", "--bearing", "20", "--date", "2025-07-15")
	code(t, r, cli.OK)
	contains(t, r, "Rows on a bearing of 20 degrees (NNE), 15 July", "WNW face  2.30 kWh/m2", "ESE face  3.02 kWh/m2",
		"top       7.15 kWh/m2", "44% of the faces' light comes after noon")
	r = run("rows", "--latitude", "45.2", "--height", "1.1m", "--rows", "2.4m")
	code(t, r, cli.OK)
	contains(t, r, "the growing season's mean day", "W face", "E face", "50% of the faces' light")
}

func TestRowsCompare(t *testing.T) {
	r := run("rows", "--latitude", "45.2", "--height", "1.1m", "--rows", "2.4m", "--width", "0.45m", "--compare")
	code(t, r, cli.OK)
	contains(t, r, "Row bearings compared at latitude 45.2", "  0 N    4.53 kWh/m2  100%     50%", " 90 E    3.27 kWh/m2  8%",
		"most light on a bearing of 0 degrees")
	r = run("rows", "--latitude", "-34.9", "--height", "1.1m", "--rows", "2.4m", "--compare", "--json")
	code(t, r, cli.OK)
	var docs []map[string]float64
	if err := json.Unmarshal([]byte(r.out), &docs); err != nil || len(docs) != 12 {
		t.Fatalf("got %v %v", docs, err)
	}
	if docs[0]["balance"] < 0.95 || docs[6]["balance"] > 0.5 {
		t.Fatalf("north south rows balance, east west rows do not: %v", docs)
	}
}

func TestRowsJSON(t *testing.T) {
	r := run("rows", "--json", "--latitude", "45", "--height", "1m", "--rows", "2m", "--bearing", "90")
	code(t, r, cli.OK)
	var doc map[string]float64
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["S_face_kwh"] <= doc["N_face_kwh"] {
		t.Fatalf("got %v", doc)
	}
}

func TestRowsMistakes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"rows"}, cli.Usage, "--latitude"},
		{[]string{"rows", "--latitude", "45"}, cli.Usage, "--height"},
		{[]string{"rows", "--latitude", "45", "--height", "x", "--rows", "2m"}, cli.Usage, "--height"},
		{[]string{"rows", "--latitude", "45", "--height", "1m", "--rows", "x"}, cli.Usage, "--rows"},
		{[]string{"rows", "--latitude", "45", "--height", "1m", "--rows", "2m", "--width", "x"}, cli.Usage, "--width"},
		{[]string{"rows", "--latitude", "45", "--height", "1m", "--rows", "0.4m"}, cli.Usage, "no alley"},
		{[]string{"rows", "--latitude", "45", "--height", "1m", "--rows", "2m", "--date", "July"}, cli.Usage, "--date"},
		{[]string{"rows", "--latitude", "80", "--height", "1m", "--rows", "2m"}, cli.Failed, "latitude"},
		{[]string{"rows", "--latitude", "80", "--height", "1m", "--rows", "2m", "--compare"}, cli.Failed, "latitude"},
		{[]string{"rows", "--latitude", "45", "--height", "1m", "--rows", "2m", "f"}, cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
