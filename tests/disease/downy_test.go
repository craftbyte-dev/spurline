package disease_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/disease"
)

func TestIncubationDays(t *testing.T) {
	near(t, disease.IncubationDays(10), 18, 1e-9)
	if d := disease.IncubationDays(20); d < 5 || d > 6 {
		t.Fatalf("got %v", d)
	}
	if !math.IsInf(disease.IncubationDays(6), 1) {
		t.Fatal("no progress in the cold")
	}
	if disease.IncubationDays(25) >= disease.IncubationDays(15) {
		t.Fatal("warmth shortens it")
	}
}

// wet builds days from the first of May with the given rain on each, all at 12 to 24 C.
func wet(t *testing.T, rain []float64, lo, hi float64) []climate.Day {
	t.Helper()
	var b strings.Builder
	b.WriteString("date,min,max,rain\n")
	for i, r := range rain {
		fmt.Fprintf(&b, "2024-05-%02d,%g,%g,%g\n", i+1, lo, hi, r)
	}
	rec, err := climate.Read(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return rec.Days
}

func may(d int) time.Time { return time.Date(2024, 5, d, 0, 0, 0, 0, time.UTC) }

func TestDownyFindsTheTenTenTwentyFour(t *testing.T) {
	rain := make([]float64, 20)
	rain[3] = 14
	rain[10], rain[11] = 6, 7 // two days that make ten between them
	rain[15] = 4              // too little
	inf := disease.Downy(wet(t, rain, 12, 24), may(1))
	if len(inf) != 2 {
		t.Fatalf("got %+v", inf)
	}
	if !inf[0].Date.Equal(may(4)) || inf[0].Rain != 14 || inf[0].Mean != 18 {
		t.Fatalf("got %+v", inf[0])
	}
	// at a mean of 18 C an infection takes about six and a half days
	if !inf[0].Showing || !inf[0].Spots.Equal(may(10)) {
		t.Fatalf("spots %v", inf[0].Spots)
	}
	if !inf[1].Date.Equal(may(12)) || inf[1].Rain != 13 {
		t.Fatalf("got %+v", inf[1])
	}
}

func TestDownyNeedsShootsWarmthAndRain(t *testing.T) {
	rain := make([]float64, 10)
	rain[2] = 20
	if got := disease.Downy(wet(t, rain, 12, 24), may(5)); len(got) != 0 {
		t.Fatal("before the shoots are 10 cm there is nothing to infect")
	}
	if got := disease.Downy(wet(t, rain, 2, 12), may(1)); len(got) != 0 {
		t.Fatal("too cold")
	}
	run := []float64{12, 12, 12, 0, 0}
	got := disease.Downy(wet(t, run, 12, 24), may(1))
	if len(got) != 1 {
		t.Fatalf("a run of wet days is one infection: %+v", got)
	}
	late := disease.Downy(wet(t, []float64{0, 0, 15, 0}, 12, 24), may(1))
	if len(late) != 1 || late[0].Showing || !late[0].Spots.IsZero() {
		t.Fatalf("the record ends before spots show: %+v", late)
	}
}
