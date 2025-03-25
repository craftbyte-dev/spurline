package ripeness_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/ripeness"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

const log = `# block 2 pinot noir
date,brix,ta,ph,berries100
2024-08-26,15.2,14.1,2.95,98
2024-09-02,17.6,11.0,3.05,108
2024-09-09,19.8,8.9,3.15,114
2024-09-16,21.4,7.6,3.24,116
2024-09-23,22.5,6.9,3.30,115
2024-09-30,23.3,6.5,3.36,111
2024-10-07,24.0,6.2,3.41,106
`

func TestReadALog(t *testing.T) {
	lg, err := ripeness.Read(strings.NewReader(log))
	if err != nil {
		t.Fatal(err)
	}
	if len(lg.Samples) != 7 {
		t.Fatalf("got %d", len(lg.Samples))
	}
	s := lg.Samples[3]
	near(t, s.Brix, 21.4, 0)
	near(t, s.Berry, 1.16, 1e-12)
	near(t, s.SugarPerBerry(), 1.16*21.4*10, 1e-9)
	near(t, s.Ratio(), 21.4/7.6, 1e-12)
	near(t, s.Index(), 3.24*3.24*21.4, 1e-9)
	if lg.Last().Date.Format("2006-01-02") != "2024-10-07" {
		t.Fatal("last")
	}
}

func TestReadSugarOnAnyScaleAndPartialColumns(t *testing.T) {
	lg, err := ripeness.Read(strings.NewReader("date,sugar,berry\n2024-09-01,1.092,1.2\n2024-09-08,98 Oe,\n"))
	if err != nil {
		t.Fatal(err)
	}
	near(t, lg.Samples[0].Brix, 21.97, 0.05)
	near(t, lg.Samples[0].Berry, 1.2, 0)
	if !math.IsNaN(lg.Samples[1].Berry) || !math.IsNaN(lg.Samples[0].Acid) || !math.IsNaN(lg.Samples[0].PH) {
		t.Fatal("figures not taken are NaN")
	}
}

func TestPlateau(t *testing.T) {
	lg, _ := ripeness.Read(strings.NewReader(log))
	p, ok := lg.Plateau(0.02)
	if !ok {
		t.Fatal("sugar per berry levels off at the end of September")
	}
	// sugar a berry: 149, 190, 226, 248, 259, 259, 254 mg; from 16 September on it rises
	// under five percent, under two from the 23rd
	if p.Date.Format("2006-01-02") != "2024-09-23" {
		t.Fatalf("got %v", p.Date)
	}
	early, _ := ripeness.Read(strings.NewReader(strings.Join(strings.Split(log, "\n")[:6], "\n")))
	if _, ok := early.Plateau(0.02); ok {
		t.Fatal("still loading")
	}
	none, _ := ripeness.Read(strings.NewReader("date,brix\n2024-09-01,20\n2024-09-08,21\n2024-09-15,21.5\n"))
	if _, ok := none.Plateau(0.02); ok {
		t.Fatal("no berry weights, no plateau")
	}
}

func TestReadRefuses(t *testing.T) {
	cases := []struct{ text, want string }{
		{"", "empty"},
		{"brix\n20\n", "no date column"},
		{"date,ta\n2024-09-01,7\n", "no brix or sugar"},
		{"date,brix\n", "no samples"},
		{"date,brix\n1 Sept,20\n", "not a date"},
		{"date,brix\n2024-09-01,x\n", "not a number"},
		{"date,brix\n2024-09-01,\n", "a Brix of NaN"},
		{"date,brix\n2024-09-01,55\n", "a Brix of 55"},
		{"date,sugar\n2024-09-01,sweet\n", "line 2"},
		{"date,brix,ta\n2024-09-01,20,0\n", "acidity"},
		{"date,brix,ph\n2024-09-01,20,5\n", "pH"},
		{"date,brix,berry\n2024-09-01,20,20\n", "berry of 20"},
		{"date,brix,berries100\n2024-09-01,20,x\n", "not a number"},
		{"date,brix,ta\n2024-09-01,20,x\n", "not a number"},
		{"date,brix,ph\n2024-09-01,20,x\n", "not a number"},
		{"date,brix,berry\n2024-09-01,20,x\n", "not a number"},
		{"date,brix\n2024-09-08,20\n2024-09-01,21\n", "does not follow"},
		{"date,brix\n\"2024-09-08,20\n", "ripeness log"},
	}
	for _, c := range cases {
		_, err := ripeness.Read(strings.NewReader(c.text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v, want %q", c.text, err, c.want)
		}
	}
}
