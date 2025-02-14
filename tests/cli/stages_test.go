package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestStagesForTheExampleSeason(t *testing.T) {
	r := run("stages", "--variety", "Pinot noir,Chardonnay", "--latitude", "45.2", carrow)
	code(t, r, cli.OK)
	contains(t, r, "the 2024 season", "Pinot noir  12 Apr    14 Jun     23 Aug    10 Oct  118 days",
		"Chardonnay  12 Apr", "Heat since 1 Mar: 3807 C days to 31 Dec 2024")
	if strings.Contains(r.out, "!") || strings.Contains(r.out, "*") {
		t.Fatal("nothing late or projected here")
	}
}

func TestStagesMarksVarietiesTooLateForTheSite(t *testing.T) {
	r := run("stages", "--variety", "Cabernet Sauvignon", "--latitude", "45.2", carrow)
	code(t, r, cli.OK)
	contains(t, r, "18 Nov !", "! ripe only after the season ends on 31 Oct", "(Cabernet Sauvignon)")
}

func TestStagesProjectsFromAPartSeason(t *testing.T) {
	// a steady warming spring and summer to the middle of July
	text := "date,min,max\n"
	for _, mon := range []struct {
		m    string
		n    int
		l, h float64
	}{{"01", 31, 0, 8}, {"02", 29, 1, 10}, {"03", 31, 4, 14}, {"04", 30, 7, 19}, {"05", 31, 10, 23},
		{"06", 30, 13, 27}, {"07", 15, 15, 30}} {
		for d := 1; d <= mon.n; d++ {
			text += "2024-" + mon.m + "-" + two(d) + "," + ftoa(mon.l) + "," + ftoa(mon.h) + "\n"
		}
	}
	path := writeFile(t, "part.csv", text)
	r := run("stages", "--variety", "Merlot", "--latitude", "44", path)
	code(t, r, cli.OK)
	contains(t, r, " *", "* projected at the last fortnight's 22.5 C days a day")
}

func TestStagesJSON(t *testing.T) {
	r := run("stages", "--json", "--variety", "Syrah", "--latitude", "45.2", "--year", "2024", carrow)
	code(t, r, cli.OK)
	var docs []struct {
		Variety string
		Stages  map[string]struct {
			Date      string
			Projected bool
		}
	}
	if err := json.Unmarshal([]byte(r.out), &docs); err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 || docs[0].Variety != "Syrah" || docs[0].Stages["veraison"].Date != "2024-08-28" {
		t.Fatalf("got %+v", docs)
	}
}

func TestStagesMistakes(t *testing.T) {
	late := writeFile(t, "late.csv", "date,min,max\n2024-05-01,5,18\n")
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"stages", "--latitude", "45", carrow}, cli.Usage, "name a --variety"},
		{[]string{"stages", "--variety", " , ", "--latitude", "45", carrow}, cli.Usage, "name a --variety"},
		{[]string{"stages", "--variety", "Concord", "--latitude", "45", carrow}, cli.Usage, "no variety"},
		{[]string{"stages", "--variety", "Syrah", carrow}, cli.Usage, "--latitude"},
		{[]string{"stages", "--variety", "Syrah", "--latitude", "45"}, cli.Usage, "name one weather file"},
		{[]string{"stages", "--variety", "Syrah", "--latitude", "45", late}, cli.Failed, "must start by 2024-03-01"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
