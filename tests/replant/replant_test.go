package replant_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/replant"
)

func TestReadACount(t *testing.T) {
	text := "# block 3 after the winter of 2024\nrow,missing,vines\n4,3,12;80;81\n2,0,\n7,,5;9\n"
	rows, err := replant.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Row != 2 || rows[1].Missing != 3 || rows[2].Missing != 2 || rows[1].At[2] != 81 {
		t.Fatalf("got %+v", rows)
	}
	only, err := replant.Read(strings.NewReader("row,missing\n1,4\n"))
	if err != nil || only[0].Missing != 4 || only[0].At != nil {
		t.Fatalf("got %+v %v", only, err)
	}
}

func TestReadRefuses(t *testing.T) {
	cases := []struct{ text, want string }{
		{"", "no header"},
		{"missing\n1\n", "no row column"},
		{"row,dead\n1,2\n", "no missing or vines column"},
		{"row,missing\n", "no rows"},
		{"row,missing\nx,1\n", "not a row number"},
		{"row,missing\n1,1\n1,2\n", "counted twice"},
		{"row,vines\n1,4;x\n", "not a position"},
		{"row,vines\n1,4;4\n", "written twice"},
		{"row,missing\n1,-2\n", "not a count"},
		{"row,missing,vines\n1,3,4;5\n", "3 missing, but 2 positions written"},
		{"row,missing\n\"1,2\n", "extraneous"},
	}
	for _, c := range cases {
		if _, err := replant.Read(strings.NewReader(c.text)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v", c.text, err)
		}
	}
}

func TestMake(t *testing.T) {
	rows := []replant.Row{{Row: 1, Missing: 4}, {Row: 2, Missing: 30}, {Row: 3, Missing: 0}, {Row: 4, Missing: 9, At: []int{1, 2}}}
	p, err := replant.Make(rows, replant.Options{PerRow: 100, PullAt: 0.25, Spares: 0.05, CropPerVine: 2, Years: 3})
	if err != nil {
		t.Fatal(err)
	}
	if p.Missing != 43 || p.Counted != 400 || len(p.Pull) != 1 || p.Pull[0] != 2 || p.Interplant != 13 {
		t.Fatalf("got %+v", p)
	}
	if math.Abs(p.Share-43.0/400) > 1e-12 {
		t.Fatal("share")
	}
	// thirteen gaps and a whole row of a hundred, five percent spare, rounded up
	if p.Order != 113+6 {
		t.Fatalf("order %d", p.Order)
	}
	if math.Abs(p.LostCrop-113*2*3/2.0) > 1e-9 {
		t.Fatalf("lost %v", p.LostCrop)
	}
}

func TestMakeRefuses(t *testing.T) {
	good := replant.Options{PerRow: 10, PullAt: 0.3, Spares: 0.05, CropPerVine: 2, Years: 3}
	cases := []struct {
		rows []replant.Row
		o    replant.Options
		want string
	}{
		{nil, replant.Options{PerRow: 0, PullAt: 0.3}, "rows of 0"},
		{nil, replant.Options{PerRow: 10, PullAt: 2}, "pulling"},
		{nil, replant.Options{PerRow: 10, PullAt: 0.3, Spares: 1}, "spares"},
		{[]replant.Row{{Row: 1, Missing: 11}}, good, "missing 11 of its 10"},
		{[]replant.Row{{Row: 1, Missing: 1, At: []int{12}}}, good, "no vine 12"},
	}
	for _, c := range cases {
		if _, err := replant.Make(c.rows, c.o); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.o, err)
		}
	}
}
