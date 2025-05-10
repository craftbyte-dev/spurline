package vineyard_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/spurline/vineyard"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func date(s string) vineyard.Date {
	t, _ := time.Parse("2006-01-02", s)
	return vineyard.Date{Time: t}
}

func TestSeasonsOfTheExampleBlock(t *testing.T) {
	v := load(t)
	b, _ := v.Block("B2")
	ss := b.Seasons()
	if len(ss) != 3 || ss[0].Year != 2022 {
		t.Fatalf("got %d seasons", len(ss))
	}
	s := ss[2]
	if s.Year != 2024 || s.Picks != 2 || s.Estimate != 17.2 {
		t.Fatalf("got %+v", s)
	}
	near(t, s.Picked, 16.3, 1e-9)
	near(t, s.Yield, 16.3/2.05, 1e-9)
	// 9.1 t at 23.7 and 7.2 t at 24.1
	near(t, s.Brix, (9.1*23.7+7.2*24.1)/16.3, 1e-9)
	near(t, s.Accuracy(), 16.3/17.2, 1e-9)
	near(t, b.Correction(), (13.4/14.8+18.8/17.1+16.3/17.2)/3, 1e-9)
}

func TestSeasonsOverYears(t *testing.T) {
	b := vineyard.Block{Area: 2, Harvests: []vineyard.Harvest{
		{Date: date("2023-10-01"), Tonnes: 14, Brix: 22},
		{Date: date("2022-09-28"), Tonnes: 10},
		{Date: date("2024-10-03"), Tonnes: 18, Brix: 23},
	}, Estimates: []vineyard.Estimate{
		{Date: date("2023-07-01"), Tonnes: 12},
		{Date: date("2023-08-01"), Tonnes: 16},
		{Date: date("2023-10-15"), Tonnes: 99}, // after picking began, so not counted
		{Date: date("2024-08-01"), Tonnes: 20},
		{Date: date("2021-08-01"), Tonnes: 5}, // no harvest that year
	}}
	ss := b.Seasons()
	if len(ss) != 3 || ss[0].Year != 2022 || ss[2].Year != 2024 {
		t.Fatalf("got %+v", ss)
	}
	if !math.IsNaN(ss[0].Brix) || !math.IsNaN(ss[0].Accuracy()) {
		t.Fatal("2022 had neither a reading nor an estimate")
	}
	if ss[1].Estimate != 16 {
		t.Fatalf("the last estimate before the pick: %v", ss[1].Estimate)
	}
	near(t, b.Correction(), (14.0/16+18.0/20)/2, 1e-12)
	if (vineyard.Block{Area: 1}).Correction() != 1 {
		t.Fatal("no seasons, no correction")
	}
}
