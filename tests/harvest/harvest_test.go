package harvest_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/harvest"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

var bins = harvest.Bins{Size: 400, Turnaround: 1, PerTruck: 12}

func TestACrewsPace(t *testing.T) {
	pace, err := harvest.Crew{Pickers: 20, Rate: 100, Hours: 7}.Pace()
	if err != nil {
		t.Fatal(err)
	}
	near(t, pace, 14, 1e-12)
	p, err := harvest.PickBy(16.3, pace, 0, bins)
	if err != nil {
		t.Fatal(err)
	}
	near(t, p.Days, 16.3/14, 1e-12)
	// 14 t a day in 400 kg bins is 35 a day, back the next day
	if p.Bins != 35 || p.Limited {
		t.Fatalf("got %+v", p)
	}
	// 16.3 t fills 41 bins, four loads of twelve
	if p.Loads != 4 {
		t.Fatalf("loads %d", p.Loads)
	}
	near(t, p.LoadsADay, 35.0/12, 1e-12)
}

func TestTheWineryHoldsThePace(t *testing.T) {
	pace, _ := harvest.Machine{Rate: 8, Hours: 10}.Pace()
	p, err := harvest.PickBy(160, pace, 40, harvest.Bins{Size: 1000, Turnaround: 2, PerTruck: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !p.Limited || p.PerDay != 40 {
		t.Fatalf("got %+v", p)
	}
	near(t, p.Days, 4, 1e-12)
	// forty bins a day, gone two days each
	if p.Bins != 80 {
		t.Fatalf("bins %d", p.Bins)
	}
	// a one day pick never needs more than a day's bins
	short, _ := harvest.PickBy(5, 40, 0, harvest.Bins{Size: 1000, Turnaround: 3, PerTruck: 10})
	if short.Bins != 40 {
		t.Fatalf("bins %d", short.Bins)
	}
}

func TestPickersFor(t *testing.T) {
	n, err := harvest.PickersFor(30, 2, 100, 7)
	if err != nil {
		t.Fatal(err)
	}
	if n != 22 {
		t.Fatalf("got %d", n)
	}
	if _, err := harvest.PickersFor(30, 0, 100, 7); err == nil {
		t.Fatal("no days")
	}
}

func TestRefusals(t *testing.T) {
	for _, c := range []struct {
		tonnes, pace, intake float64
		b                    harvest.Bins
		want                 string
	}{
		{0, 10, 0, bins, "crop"}, {10, 0, 0, bins, "picks nothing"}, {10, 10, -1, bins, "intake"},
		{10, 10, 0, harvest.Bins{Size: 0, Turnaround: 1, PerTruck: 1}, "bins of"},
	} {
		if _, err := harvest.PickBy(c.tonnes, c.pace, c.intake, c.b); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
	if _, err := (harvest.Crew{Pickers: 0, Rate: 100, Hours: 7}).Pace(); err == nil {
		t.Fatal("no pickers")
	}
	if _, err := (harvest.Machine{Rate: 90, Hours: 8}).Pace(); err == nil {
		t.Fatal("too fast")
	}
}
